package logger

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/zuiwuchang/wordscard/internal/config"
)

// Init 初始化全域 slog 實例，並回傳底層檔案句柄（若有開啟檔案）以便關閉
func Init(cfg config.LogConfig) (*os.File, error) {
	var out io.Writer = os.Stdout
	var logFile *os.File

	if cfg.File != "" {
		f, err := os.OpenFile(cfg.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		out = f
		logFile = f
	}

	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: cfg.Level == "debug",
	}

	var handler slog.Handler
	if strings.ToLower(cfg.Format) == "json" {
		handler = slog.NewJSONHandler(out, opts)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}

	slog.SetDefault(slog.New(handler))
	return logFile, nil
}

func parseLevel(lvl string) slog.Level {
	switch strings.ToLower(lvl) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// SlogWriter 將第三方庫（如 Gin 內部錯誤輸出）的 io.Writer 轉發至 slog
type SlogWriter struct {
	Level slog.Level
	Tag   string
}

func (w SlogWriter) Write(p []byte) (n int, err error) {
	msg := string(bytes.TrimSpace(p))
	if msg != "" {
		slog.Log(nil, w.Level, msg, "source", w.Tag)
	}
	return len(p), nil
}
