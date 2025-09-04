package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"time"
)

type LogMiddleware struct {
	logger *zap.Logger
}

func NewLogMiddleware(logger *zap.Logger) *LogMiddleware {
	return &LogMiddleware{
		logger: logger,
	}
}

func (m *LogMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path
		ip := c.ClientIP()
		rid, _ := c.Get("request_id")

		l := m.logger.With(
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("client_ip", ip),
		)
		if s, ok := rid.(string); ok {
			l = l.With(zap.String("request_id", s))
		}

		switch {
		case status >= 500:
			l.Error("http_request")
		case latency > time.Second:
			l.Warn("http_request")
		default:
			l.Info("http_request")
		}
	}
}
