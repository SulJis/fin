package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/suljis/fin/pkg/logging"
)

type Server struct {
	server *http.Server
	logger logging.Logger
}

func (s *Server) listenAndServe() {
	s.logger.Info("Starting server", "port", s.server.Addr)
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error("Failed to listen and serve", "error", err)
	}
}

func (s *Server) shutdown(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	<-ctx.Done()
	s.logger.Info("Shutting down server", "port", s.server.Addr)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.server.Shutdown(shutdownCtx); err != nil {
		s.logger.Error("Failed to shutdown server", "error", err)
		return
	}
	s.logger.Info("Server stopped", "port", s.server.Addr)
}

type Settings struct {
	Port           int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	MaxHeaderBytes int
}

func NewServer(
	settings Settings,
	dependencies *Dependencies,
	logger logging.Logger,
	accessLogger logging.Logger,
) *Server {
	handler := NewHandler(dependencies, accessLogger)
	return &Server{
		server: &http.Server{
			Handler:        handler,
			Addr:           fmt.Sprintf(":%d", settings.Port),
			ReadTimeout:    settings.ReadTimeout,
			WriteTimeout:   settings.WriteTimeout,
			MaxHeaderBytes: settings.MaxHeaderBytes,
		},
		logger: logger,
	}
}

func NewHandler(dependencies *Dependencies, accessLogger logging.Logger) http.Handler {
	mux := http.NewServeMux()
	registerRoutes(mux, dependencies)
	var handler http.Handler = mux
	for index := len(dependencies.middlewares) - 1; index >= 0; index-- {
		handler = dependencies.middlewares[index](handler)
	}
	handler = LoggingHandler(handler, accessLogger)
	handler = RequestIDHandler(handler)
	return handler
}
