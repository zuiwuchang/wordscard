package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"os"
	"os/signal"
	"syscall"

	"log/slog"
	"net/http"

	"github.com/zuiwuchang/wordscard/internal/config"
	"github.com/zuiwuchang/wordscard/internal/database"
	"github.com/zuiwuchang/wordscard/internal/logger"
	"github.com/zuiwuchang/wordscard/internal/repository"
	"github.com/zuiwuchang/wordscard/internal/router"
	"github.com/zuiwuchang/wordscard/internal/service"
	_ver "github.com/zuiwuchang/wordscard/version"

	internalSess "github.com/zuiwuchang/wordscard/internal/session"
)

func main() {
	help := flag.Bool(`help`, false, `display help`)
	version := flag.Bool(`version`, false, `display version`)
	configPath := flag.String("c", "config.jsonnet", "path to config file")
	flag.Parse()
	if *help {
		flag.PrintDefaults()
		return
	} else if *version {
		fmt.Println(_ver.Platform, _ver.Version)
		fmt.Println(_ver.Date)
		fmt.Println(_ver.Commit)
		return
	}

	// 1. 載入配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	// 2. 初始化日誌
	logFile, err := logger.Init(cfg.Log)
	if err != nil {
		slog.Error("failed to init logger", "err", err)
		os.Exit(1)
	}
	if logFile != nil {
		defer logFile.Close()
	}

	// 3. 初始化資料庫
	db, err := database.Init(cfg.Database)
	if err != nil {
		slog.Error("failed to init database", "err", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database", "err", err)
		}
	}()

	rdb := internalSess.NewRedisClient(cfg.Redis)
	defer func() {
		if err := rdb.Close(); err != nil {
			slog.Error("failed to close redis client", "err", err)
		}
	}()

	store, sessOpts, err := internalSess.NewRedisStore(cfg.Redis, cfg.Session)
	if err != nil {
		slog.Error("failed to init session store", "err", err)
		os.Exit(1)
	}

	sessMgr := internalSess.NewAuthSessionManager(rdb, cfg.Session, sessOpts)
	userRepo := repository.NewXormUserRepository(db)
	authSvc := service.NewAuthService(userRepo)

	engine := router.New(cfg, db, store, sessMgr, authSvc)

	srv := &http.Server{
		Addr:         cfg.App.Addr,
		Handler:      engine,
		ReadTimeout:  cfg.App.ReadTimeout(),
		WriteTimeout: cfg.App.WriteTimeout(),
	}

	go func() {
		slog.Info("server starting", "addr", cfg.App.Addr, "env", cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server listen error", "err", err)
			os.Exit(1)
		}
	}()

	// 5. 監聽退出信號並執行優雅停機
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout())
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "err", err)
	}
	slog.Info("server exited")
}
