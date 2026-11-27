package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/go-jsonnet"
)

type Config struct {
	App      AppConfig      `json:"app"`
	Log      LogConfig      `json:"log"`
	Database DatabaseConfig `json:"database"`
	Redis    RedisConfig    `json:"redis"`
	Session  SessionConfig  `json:"session"`
}
type RedisConfig struct {
	Addr     string `json:"addr"`
	Username string `json:"username"`
	Password string `json:"password"`
	DB       int    `json:"db"`
	PoolSize int    `json:"pool_size"`
}

type SessionConfig struct {
	KeyPair     string `json:"key_pair"`
	CookieName  string `json:"cookie_name"`
	KeyPrefix   string `json:"key_prefix"`
	Path        string `json:"path"`
	MaxAgeSec   int    `json:"max_age_sec"`
	RenewTTLSec int    `json:"renew_ttl_sec"`
	HttpOnly    bool   `json:"http_only"`
	SameSite    string `json:"same_site"`
	Secure      bool   `json:"secure"`
}

func (c SessionConfig) RenewTTL() time.Duration {
	if c.RenewTTLSec > 0 {
		return time.Duration(c.RenewTTLSec) * time.Second
	}
	maxAge := c.MaxAgeSec
	if maxAge <= 0 {
		maxAge = 86400 * 7
	}
	return time.Duration(maxAge/2) * time.Second
}

type AppConfig struct {
	Name               string `json:"name"`
	Env                string `json:"env"`
	Addr               string `json:"addr"`
	ReadTimeoutSec     int    `json:"read_timeout_sec"`
	WriteTimeoutSec    int    `json:"write_timeout_sec"`
	ShutdownTimeoutSec int    `json:"shutdown_timeout_sec"`
}

func (c AppConfig) ReadTimeout() time.Duration { return time.Duration(c.ReadTimeoutSec) * time.Second }
func (c AppConfig) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSec) * time.Second
}
func (c AppConfig) ShutdownTimeout() time.Duration {
	return time.Duration(c.ShutdownTimeoutSec) * time.Second
}

type LogConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
	File   string `json:"file"`
}

type DatabaseConfig struct {
	Driver             string `json:"driver"`
	DSN                string `json:"dsn"`
	MaxOpenConns       int    `json:"max_open_conns"`
	MaxIdleConns       int    `json:"max_idle_conns"`
	ConnMaxLifetimeSec int    `json:"conn_max_lifetime_sec"`
	ShowSQL            bool   `json:"show_sql"`
	AutoSync           bool   `json:"auto_sync"`
}

func (c DatabaseConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(c.ConnMaxLifetimeSec) * time.Second
}

func Load(path string) (*Config, error) {
	vm := jsonnet.MakeVM()
	jsonStr, err := vm.EvaluateFile(path)
	if err != nil {
		return nil, fmt.Errorf("evaluate jsonnet config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal([]byte(jsonStr), &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}
