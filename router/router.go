package router

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"net/http"
	"subService/config"
	docs "subService/docs"
	"subService/handler"
	"subService/middleware"
	"time"
)

type Server struct {
	engine *gin.Engine
	http   *http.Server
	cfg    *config.Config
	logger *zap.Logger
}

func NewServer(
	cfg *config.Config,
	logger *zap.Logger,
	h *handler.SubscriptionHandler,
	reqID *middleware.RequestIDMiddleware,
	logMw *middleware.LogMiddleware,
) *Server {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery(), reqID.Handler(), logMw.Handler())

	docs.SwaggerInfo.BasePath = "/api/v1"

	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.URL("/swagger/doc.json"),
		ginSwagger.DefaultModelsExpandDepth(-1),
	))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	h.Register(r)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		engine: r,
		http:   srv,
		cfg:    cfg,
		logger: logger,
	}
}

func Module() fx.Option {
	return fx.Options(
		fx.Provide(NewServer),
		fx.Invoke(func(lc fx.Lifecycle, s *Server, logger *zap.Logger) {
			lc.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					s.logger.Info("http server starting", zap.String("addr", s.cfg.Addr()))
					go func() {
						if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
							s.logger.Fatal("http server error", zap.Error(err))
						}
					}()
					return nil
				},
				OnStop: func(ctx context.Context) error {
					s.logger.Info("http server stopping")
					stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
					defer cancel()
					if err := s.http.Shutdown(stopCtx); err != nil {
						s.logger.Error("http server shutdown error", zap.Error(err))
					}
					_ = logger.Sync()
					return nil
				},
			})
		}),
	)
}
