package server

import (
	"fmt"

	"go-otp/config"
	"go-otp/docs"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type HTTPServerConfiguration func(*HTTPServer) error

type HTTPServer struct {
	engine       *gin.Engine
	publicGroup  *gin.RouterGroup
	privateGroup *gin.RouterGroup
}

func NewHTTPServer(cfgs ...HTTPServerConfiguration) (*HTTPServer, error) {
	engine := gin.New()
	docs.SwaggerInfo.BasePath = "/" // Set the base path dynamically
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	engine.Use(
		gin.Logger(),
		gin.Recovery(),
		ErrorHandler(),
	)

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	baseAPI := engine.Group("/api/v1")

	publicRoutes := baseAPI.Group("/")

	privateRoutes := baseAPI.Group("/")
	privateRoutes.Use(BearerAuthMiddleware(config.Env.JWT.Secret))

	httpServer := &HTTPServer{
		engine:       engine,
		publicGroup:  publicRoutes,
		privateGroup: privateRoutes,
	}

	for _, cfg := range cfgs {
		if err := cfg(httpServer); err != nil {
			return nil, err
		}
	}

	return httpServer, nil
}
func (s *HTTPServer) Run() error {
	addr := fmt.Sprintf("%s:%s", config.Env.Server.Host, config.Env.Server.Port)
	slog.Info("Starting HTTP server", "addr", addr)

	srv := &http.Server{
		Addr:         addr,
		Handler:      s.engine,
		ReadTimeout:  time.Duration(config.Env.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(config.Env.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(config.Env.Server.IdleTimeout) * time.Second,
	}

	return srv.ListenAndServe()
}
