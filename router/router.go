package handler

import (
	"fmt"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"subService/config"
	_ "subService/docs"
)

type Router struct {
	engine  *gin.Engine
	cfg     *config.Config
	logger  *zap.Logger
	handler *SubscriptionHandler
}

func NewRouter(logger *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(zapMiddleware(logger))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.URL("/swagger/doc.json"),
	))

	return r
}

func RegisterRoutes(r *gin.Engine, h *SubscriptionHandler) {
	h.Register(r)
}

func RunHTTP(r *gin.Engine, cfg *config.Config) error {
	addr := fmt.Sprintf(":%d", cfg.Port)
	return r.Run(addr)
}

func zapMiddleware(l *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		start := zap.Now()

		c.Next()

		latency := zap.Since(start)
		status := c.Writer.Status()

		l.Info(
			"http_request",
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("client_ip", c.ClientIP()),
		)
	}
}
