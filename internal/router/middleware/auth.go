package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	internalSess "github.com/zuiwuchang/wordscard/internal/session"
)

const (
	ctxKeyUserID = "auth_user_id"
	ctxKeyRole   = "auth_role"
)

func SessionAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := sessions.Default(c)
		rawID := sess.Get(internalSess.FieldUserID)

		userID, ok := toInt64(rawID)
		if !ok || userID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		role, _ := sess.Get(internalSess.FieldRole).(string)
		c.Set(ctxKeyUserID, userID)
		c.Set(ctxKeyRole, role)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) (int64, bool) {
	val, exists := c.Get(ctxKeyUserID)
	if !exists {
		return 0, false
	}
	uid, ok := val.(int64)
	return uid, ok
}

func CurrentUserRole(c *gin.Context) (string, bool) {
	val, exists := c.Get(ctxKeyRole)
	if !exists {
		return "", false
	}
	role, ok := val.(string)
	return role, ok
}

// gob 序列化從 Redis 還原整數時可能為 int64、int 或 int32
func toInt64(v any) (int64, bool) {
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
