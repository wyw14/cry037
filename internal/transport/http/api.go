package http

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry037/internal/application"
	"github.com/wyw14/cry037/internal/domain"
	"github.com/wyw14/cry037/internal/middleware"
	"go.uber.org/zap"
	"net/http"
)

type importRequest struct {
	Key    string             `json:"idempotency_key" validate:"required"`
	Digest string             `json:"digest" validate:"required"`
	Rows   []domain.ImportRow `json:"rows" validate:"required,min=1"`
}

func Router(intake *application.Intake, log *zap.Logger) *gin.Engine {
	g := gin.New()
	g.Use(gin.Recovery(), middleware.SafeHTTP())
	g.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"service": "studio-acceptance"}) })
	g.GET("/readyz", func(c *gin.Context) { c.Status(204) })
	validate := validator.New()
	g.POST("/api/v1/intake/confirm", func(c *gin.Context) {
		var req importRequest
		if c.ShouldBindJSON(&req) != nil || validate.Struct(req) != nil {
			c.JSON(422, gin.H{"code": "INVALID_IMPORT", "message": "预检数据不完整", "request_id": c.GetString("request_id")})
			return
		}
		n, issues, err := intake.Confirm(c, req.Key, req.Digest, req.Rows)
		if err != nil {
			log.Info("batch rejected", zap.Error(err))
			c.JSON(409, gin.H{"code": "BATCH_CONFLICT", "message": err.Error(), "request_id": c.GetString("request_id")})
			return
		}
		if len(issues) > 0 {
			c.JSON(422, gin.H{"code": "PREFLIGHT_FAILED", "message": "存在行级错误", "fields": issues, "request_id": c.GetString("request_id")})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"inserted": n})
	})
	return g
}
