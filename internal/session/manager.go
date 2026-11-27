package session

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"

	"github.com/zuiwuchang/wordscard/internal/config"
)

const (
	FieldUserID  = "user_id"
	FieldRole    = "role"
	FieldLoginAt = "login_at"
)

func NewRedisClient(cfg config.RedisConfig) *goredis.Client {
	poolSize := cfg.PoolSize
	if poolSize <= 0 {
		poolSize = 10
	}
	return goredis.NewClient(&goredis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     poolSize,
		MaxIdleConns: poolSize,
		Network:      "tcp",
	})
}

func NewRedisStore(cfg config.RedisConfig, sessCfg config.SessionConfig) (sessions.Store, sessions.Options, error) {
	if sessCfg.KeyPair == "" {
		return nil, sessions.Options{}, fmt.Errorf("session key_pair must not be empty")
	}

	poolSize := cfg.PoolSize
	if poolSize <= 0 {
		poolSize = 10
	}

	store, err := redis.NewStore(
		poolSize,
		"tcp",
		cfg.Addr,
		"",
		cfg.Password,
		[]byte(sessCfg.KeyPair),
	)
	if err != nil {
		return nil, sessions.Options{}, fmt.Errorf("create redis session store: %w", err)
	}

	path := sessCfg.Path
	if path == "" {
		path = "/"
	}
	maxAge := sessCfg.MaxAgeSec
	if maxAge <= 0 {
		maxAge = 86400 * 7
	}

	opts := sessions.Options{
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: sessCfg.HttpOnly,
		Secure:   sessCfg.Secure,
		SameSite: parseSameSite(sessCfg.SameSite),
	}
	store.Options(opts)
	return store, opts, nil
}

func parseSameSite(v string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

func ToInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case uint64:
		return int64(n), true
	default:
		return 0, false
	}
}

type AuthSessionManager struct {
	rdb             *goredis.Client
	sessionName     string
	keyPrefix       string
	sessionsOptions sessions.Options
	renewTTL        time.Duration
	maxNextCheck    time.Duration

	mu             sync.Mutex
	checkCache     map[string]cacheItem
	delSessionChan chan string
}

type cacheItem struct {
	nextCheckAt time.Time
	prevCheckAt time.Time
}

func NewAuthSessionManager(rdb *goredis.Client, sessCfg config.SessionConfig, opts sessions.Options) *AuthSessionManager {
	keyPrefix := sessCfg.KeyPrefix
	if keyPrefix == "" {
		keyPrefix = "sessions_"
	}
	renewTTL := sessCfg.RenewTTL()
	maxNextCheckDelay := time.Duration(opts.MaxAge)*time.Second - renewTTL
	if maxNextCheckDelay < time.Minute {
		maxNextCheckDelay = time.Minute
	}

	m := &AuthSessionManager{
		rdb:             rdb,
		sessionName:     sessCfg.CookieName,
		keyPrefix:       keyPrefix,
		sessionsOptions: opts,
		renewTTL:        renewTTL,
		maxNextCheck:    maxNextCheckDelay,
		checkCache:      make(map[string]cacheItem),
		delSessionChan:  make(chan string, 2000),
	}

	go m.startCacheCleanupWorker()
	go m.startBatchDeleteWorker()
	return m
}

func (m *AuthSessionManager) activeSessionKey(userID int64) string {
	return "user_active_session:" + strconv.FormatInt(userID, 10)
}

func (m *AuthSessionManager) sessionRedisKey(sessionID string) string {
	return m.keyPrefix + sessionID
}

// BindLogin 在資料庫帳密驗證成功後建立 Session、寫入單端互踢 key 並排程清理舊 Session
func (m *AuthSessionManager) BindLogin(c *gin.Context, userID int64, role string, now time.Time) (string, error) {
	sess := sessions.Default(c)
	sess.Clear()
	sess.Set(FieldUserID, userID)
	sess.Set(FieldRole, role)
	sess.Set(FieldLoginAt, now.UTC().Unix())

	sessionID := sess.ID()
	if sessionID == "" {
		return "", fmt.Errorf("empty session id")
	}
	if err := sess.Save(); err != nil {
		return "", fmt.Errorf("save session: %w", err)
	}

	ctx := c.Request.Context()
	activeKey := m.activeSessionKey(userID)
	oldSessionID, _ := m.rdb.Get(ctx, activeKey).Result()

	maxAgeDur := time.Duration(m.sessionsOptions.MaxAge) * time.Second
	if err := m.rdb.Set(ctx, activeKey, sessionID, maxAgeDur).Err(); err != nil {
		return "", fmt.Errorf("set active session key: %w", err)
	}

	if oldSessionID != "" && oldSessionID != sessionID {
		select {
		case m.delSessionChan <- m.sessionRedisKey(oldSessionID):
		default:
		}
	}

	return sessionID, nil
}

// ClearSession 清除目前請求的 Session、Cookie、快取與互踢紀錄
func (m *AuthSessionManager) ClearSession(c *gin.Context) error {
	sess := sessions.Default(c)
	sessionID := sess.ID()
	userID, hasUser := ToInt64(sess.Get(FieldUserID))

	sess.Clear()
	opts := m.sessionsOptions
	opts.MaxAge = -1
	sess.Options(opts)
	err := sess.Save()

	if sessionID != "" {
		m.mu.Lock()
		delete(m.checkCache, sessionID)
		m.mu.Unlock()
	}

	if hasUser && userID > 0 && sessionID != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_, _ = deleteIfEqualsScript.Run(ctx, m.rdb, []string{m.activeSessionKey(userID)}, sessionID).Int()
	}

	return err
}

func (m *AuthSessionManager) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := sessions.Default(c)
		sessionID := sess.ID()
		if sessionID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Please log in first"})
			return
		}

		userID, ok := ToInt64(sess.Get(FieldUserID))
		if !ok || userID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Please log in first"})
			return
		}

		role, _ := sess.Get(FieldRole).(string)
		c.Set(FieldUserID, userID)
		c.Set(FieldRole, role)

		ctx := c.Request.Context()
		activeKey := m.activeSessionKey(userID)
		validSessionID, err := m.rdb.Get(ctx, activeKey).Result()
		if err != nil || validSessionID != sessionID {
			sess.Clear()
			opts := m.sessionsOptions
			opts.MaxAge = -1
			sess.Options(opts)
			_ = sess.Save()

			m.mu.Lock()
			delete(m.checkCache, sessionID)
			m.mu.Unlock()

			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Your account has been logged in on another device, and you have been forcibly logged out",
				"code":  "KICKED_OUT",
			})
			return
		}

		c.Next()
		m.maybeRenewTTL(c, sessionID, activeKey)
	}
}

func (m *AuthSessionManager) maybeRenewTTL(c *gin.Context, sessionID, activeKey string) {
	now := time.Now()
	m.mu.Lock()
	item, exists := m.checkCache[sessionID]
	if exists && now.Before(item.nextCheckAt) {
		m.checkCache[sessionID] = cacheItem{
			nextCheckAt: item.nextCheckAt,
			prevCheckAt: now,
		}
		m.mu.Unlock()
		return
	}
	m.mu.Unlock()

	renewCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	redisKey := m.sessionRedisKey(sessionID)
	ttl, err := m.rdb.TTL(renewCtx, redisKey).Result()
	if err != nil || ttl <= 0 {
		return
	}

	var nextCheckDelay time.Duration
	if ttl < m.renewTTL {
		cookieValue, err := c.Cookie(m.sessionName)
		if err != nil || cookieValue == "" {
			return
		}

		maxAgeDur := time.Duration(m.sessionsOptions.MaxAge) * time.Second
		pipe := m.rdb.Pipeline()
		pipe.Expire(renewCtx, redisKey, maxAgeDur)
		pipe.Expire(renewCtx, activeKey, maxAgeDur)
		if _, err := pipe.Exec(renewCtx); err != nil {
			return
		}

		c.SetCookie(
			m.sessionName,
			cookieValue,
			m.sessionsOptions.MaxAge,
			m.sessionsOptions.Path,
			m.sessionsOptions.Domain,
			m.sessionsOptions.Secure,
			m.sessionsOptions.HttpOnly,
		)
		nextCheckDelay = m.maxNextCheck
	} else {
		nextCheckDelay = ttl - m.renewTTL
	}

	if nextCheckDelay < time.Minute {
		nextCheckDelay = time.Minute
	}

	m.mu.Lock()
	m.checkCache[sessionID] = cacheItem{
		nextCheckAt: time.Now().Add(nextCheckDelay),
		prevCheckAt: time.Now(),
	}
	m.mu.Unlock()
}

func (m *AuthSessionManager) startCacheCleanupWorker() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for sid, item := range m.checkCache {
			if !now.Before(item.nextCheckAt) || now.Sub(item.prevCheckAt) > time.Hour*36 {
				delete(m.checkCache, sid)
			}
		}
		m.mu.Unlock()
	}
}

func (m *AuthSessionManager) startBatchDeleteWorker() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	batch := make([]string, 0, 50)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = m.rdb.Del(ctx, batch...).Err()
		batch = batch[:0]
	}

	for {
		select {
		case sid := <-m.delSessionChan:
			batch = append(batch, sid)
			if len(batch) >= 50 {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

var deleteIfEqualsScript = goredis.NewScript(`
	if redis.call("get", KEYS[1]) == ARGV[1] then
		return redis.call("del", KEYS[1])
	else
		return 0
	end
`)
