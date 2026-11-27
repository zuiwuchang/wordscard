package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"xorm.io/xorm"

	"github.com/zuiwuchang/wordscard/internal/config"
	"github.com/zuiwuchang/wordscard/internal/logger"
	"github.com/zuiwuchang/wordscard/internal/repository"
	"github.com/zuiwuchang/wordscard/internal/router/handler"
	"github.com/zuiwuchang/wordscard/internal/service"
	internalSess "github.com/zuiwuchang/wordscard/internal/session"
)

func New(
	cfg *config.Config,
	db *xorm.Engine,
	store sessions.Store,
	sessMgr *internalSess.AuthSessionManager,
	authSvc *service.AuthService,
) *gin.Engine {
	if cfg.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	gin.DefaultWriter = logger.SlogWriter{Level: slog.LevelInfo, Tag: "gin"}
	gin.DefaultErrorWriter = logger.SlogWriter{Level: slog.LevelError, Tag: "gin"}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(accessLogger())
	r.Use(sessions.Sessions(cfg.Session.CookieName, store))

	healthH := handler.NewHealthHandler(db)
	authH := handler.NewAuthHandler(authSvc, sessMgr)

	deckRepo := repository.NewXormDeckRepository(db)
	cardRepo := repository.NewXormCardRepository(db)
	userDeckRepo := repository.NewXormUserDeckRepository(db)
	deckCardSvc := service.NewDeckCardService(deckRepo, cardRepo, userDeckRepo)
	deckCardH := handler.NewDeckCardHandler(deckCardSvc)

	r.GET("/healthz", healthH.Check)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authH.Register)
			authGroup.POST("/login", authH.Login)
			authGroup.POST("/logout", authH.Logout)
		}

		protected := v1.Group("")
		protected.Use(sessMgr.Middleware())
		{
			protected.GET("/me", authH.Me)

			decks := protected.Group("/decks")
			{
				decks.GET("/mine", deckCardH.ListMyDecks)
				decks.GET("/public", deckCardH.ListPublicDecks)
				decks.GET("/favorites", deckCardH.ListFavoriteDecks)
				decks.GET("/goals", deckCardH.ListGoalDecks)

				decks.POST("", deckCardH.CreateDeck)
				decks.PATCH("/:deck_id", deckCardH.UpdateDeck)
				decks.DELETE("/:deck_id", deckCardH.DeleteDeck)
				decks.PUT("/:deck_id/favorite", deckCardH.SetFavorite)
				decks.PUT("/:deck_id/goal", deckCardH.SetGoal)

				decks.GET("/:deck_id/cards", deckCardH.ListCards)
				decks.POST("/:deck_id/cards", deckCardH.CreateCard)
				decks.PATCH("/:deck_id/cards/:card_id", deckCardH.UpdateCard)
				decks.DELETE("/:deck_id/cards/:card_id", deckCardH.DeleteCard)
			}
		}
	}
	return r
}

// accessLogger 結構化記錄 HTTP 請求日誌
func accessLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		attrs := []any{
			"status", status,
			"method", c.Request.Method,
			"path", path,
			"ip", c.ClientIP(),
			"latency_ms", latency.Milliseconds(),
		}
		if query != "" {
			attrs = append(attrs, "query", query)
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "errors", c.Errors.String())
		}

		if status >= 500 {
			slog.Error("http request", attrs...)
		} else if status >= 400 {
			slog.Warn("http request", attrs...)
		} else {
			slog.Info("http request", attrs...)
		}
	}
}
