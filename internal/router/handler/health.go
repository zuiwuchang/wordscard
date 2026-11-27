package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xorm.io/xorm"
)

type HealthHandler struct {
	db *xorm.Engine
}

func NewHealthHandler(db *xorm.Engine) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"db":     err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
