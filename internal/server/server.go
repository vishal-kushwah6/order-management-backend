package server

import (
	"context"
	"log"
	"net/http"
	"orderManagement/configs"
	"orderManagement/internal/logger"
	"orderManagement/internal/routes"
	"orderManagement/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type Server struct {
	engine *gin.Engine
	srv    *http.Server
	cfg    *configs.Config
}

func New(cfg *configs.Config, db *sqlx.DB) *Server {
	r := gin.New()
	gin.ForceConsoleColor()
	logger.Init("order")
	// Middlewares
	applogger := logger.Init("order")
	validator.InitValidator()
	r.Use(gin.Recovery())
	// Routes

	routes.RegisterRoutes(r, cfg, db, applogger)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &Server{
		engine: r,
		srv:    srv,
		cfg:    cfg,
	}
}

func (s *Server) Start() error {
	log.Printf("🚀 Server started on %s\n", s.srv.Addr)
	return s.srv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("🛑 Shutting down server...")
	return s.srv.Shutdown(ctx)
}
