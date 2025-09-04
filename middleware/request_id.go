package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type RequestIDMiddleware struct {
	logger *zap.Logger
}

func NewRequestIDMiddleware(logger *zap.Logger) *RequestIDMiddleware {
	return &RequestIDMiddleware{
		logger: logger,
	}
}

func (m *RequestIDMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.Request.Header.Get("X-Request-ID")
		if rid == "" {
			rid = uuid.NewString()
			c.Writer.Header().Set("X-Request-ID", rid)
		}
		c.Set("request_id", rid)
		c.Next()
	}
}

func Module() fx.Option {
	return fx.Options(
		fx.Provide(NewRequestIDMiddleware),
		fx.Provide(NewLogMiddleware),
	)
}
