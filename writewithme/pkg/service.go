package pkg

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// NewService returns an initialized Service or an error (no panics here).
func NewService() (*service, error) {
	if err := readConfiguration(); err != nil {
		return nil, err
	}

	tc, err := createTemplateCache()
	if err != nil {
		return nil, err
	}

	// set mode from config instead of hardcoding
	mode := gin.DebugMode
	if AppConfig.IsProduction {
		mode = gin.ReleaseMode
	}

	gin.SetMode(mode)
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080", "http://localhost:8081", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	// static and templates setup
	router.Static("/static", "../web/static")
	// In production, you may want to use a prebuilt template set (from tc)
	// and call router.SetHTMLTemplate(...) so Gin uses the parsed templates.
	router.LoadHTMLGlob("../web/templates/*.tmpl")

	db, err := initializeDatabase()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	userRepo := NewUserRepository(db)
	documentRepo := NewDocumentRepository(db)

	svc := &service{
		templateCache:      tc,
		isProduction:       AppConfig.IsProduction,
		router:             router,
		logger:             getLogger(AppConfig.ServiceName),
		basePath:           "/" + AppConfig.ServiceName + "/api/v1",
		db:                 db,
		userRepository:     userRepo,
		documentRepository: documentRepo,
	}

	// register routes
	home := svc.router.Group(svc.basePath)
	svc.routes(home)

	return svc, nil
}

// Start runs the HTTP server and returns when server stops or context cancels.
// It supports graceful shutdown triggered by ctx cancellation.
func (s *service) Start(ctx context.Context) error {
	if s == nil {
		return errors.New("service is nil")
	}

	addr := ":8080"
	if AppConfig.ServerPort != "" {
		addr = fmt.Sprintf(":%s", AppConfig.ServerPort)
	}

	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	// run server in background
	errCh := make(chan error, 1)
	go func() {
		s.logger.Info().Msgf("starting server on %s", addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	// wait for ctx cancellation or server error
	select {
	case <-ctx.Done():
		s.logger.Info().Msg("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-errCh:
		// ListenAndServe returned an error
		return err
	}
}

// Shutdown gracefully shuts the HTTP server.
func (s *service) Shutdown(ctx context.Context) error {
	if s == nil || s.httpServer == nil {
		return nil
	}
	s.logger.Info().Msg("attempting graceful shutdown")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error().Err(err).Msg("graceful shutdown failed, forcing close")
		return err
	}
	s.logger.Info().Msg("server stopped")
	return nil
}
