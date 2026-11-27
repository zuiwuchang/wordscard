package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"xorm.io/xorm"
	xlog "xorm.io/xorm/log"

	"github.com/zuiwuchang/wordscard/internal/config"
	"github.com/zuiwuchang/wordscard/internal/model"
)

func Init(cfg config.DatabaseConfig) (*xorm.Engine, error) {
	engine, err := xorm.NewEngine(cfg.Driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("create xorm engine: %w", err)
	}

	engine.SetMaxOpenConns(cfg.MaxOpenConns)
	engine.SetMaxIdleConns(cfg.MaxIdleConns)
	engine.SetConnMaxLifetime(cfg.ConnMaxLifetime())
	engine.ShowSQL(cfg.ShowSQL)
	engine.SetLogger(&xormSlogAdapter{showSQL: cfg.ShowSQL})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := engine.PingContext(ctx); err != nil {
		_ = engine.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if cfg.AutoSync {
		if err := syncSchema(ctx, engine); err != nil {
			_ = engine.Close()
			return nil, fmt.Errorf("sync database schema: %w", err)
		}
		slog.Info("database connected and schema synced", "driver", cfg.Driver)
	} else {
		slog.Info("database connected (auto_sync disabled)", "driver", cfg.Driver)
	}

	slog.Info("database connected", "driver", cfg.Driver)
	return engine, nil
}
func syncSchema(ctx context.Context, engine *xorm.Engine) error {
	if err := engine.Context(ctx).Sync2(
		new(model.User),
		new(model.Deck),
		new(model.Card),
		new(model.UserDeck),
	); err != nil {
		return fmt.Errorf("xorm sync2: %w", err)
	}
	return nil
}

// xormSlogAdapter 實現 xorm/log.Logger 接口，統一由 slog 接管 SQL 日誌
type xormSlogAdapter struct {
	showSQL bool
	level   xlog.LogLevel
}

func (l *xormSlogAdapter) Debug(v ...any) { slog.Debug(fmt.Sprint(v...), "orm", "xorm") }
func (l *xormSlogAdapter) Debugf(format string, v ...any) {
	slog.Debug(fmt.Sprintf(format, v...), "orm", "xorm")
}
func (l *xormSlogAdapter) Error(v ...any) { slog.Error(fmt.Sprint(v...), "orm", "xorm") }
func (l *xormSlogAdapter) Errorf(format string, v ...any) {
	slog.Error(fmt.Sprintf(format, v...), "orm", "xorm")
}
func (l *xormSlogAdapter) Info(v ...any) { slog.Info(fmt.Sprint(v...), "orm", "xorm") }
func (l *xormSlogAdapter) Infof(format string, v ...any) {
	slog.Info(fmt.Sprintf(format, v...), "orm", "xorm")
}
func (l *xormSlogAdapter) Warn(v ...any) { slog.Warn(fmt.Sprint(v...), "orm", "xorm") }
func (l *xormSlogAdapter) Warnf(format string, v ...any) {
	slog.Warn(fmt.Sprintf(format, v...), "orm", "xorm")
}
func (l *xormSlogAdapter) Level() xlog.LogLevel       { return l.level }
func (l *xormSlogAdapter) SetLevel(lvl xlog.LogLevel) { l.level = lvl }
func (l *xormSlogAdapter) ShowSQL(show ...bool) {
	if len(show) > 0 {
		l.showSQL = show[0]
	}
}
func (l *xormSlogAdapter) IsShowSQL() bool { return l.showSQL }
