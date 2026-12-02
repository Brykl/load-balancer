// Package transport implements application-level as manager of http server
package transport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Server is http server instance
type Server struct {
	name       string
	log        *slog.Logger
	httpServer *http.Server
}

// Config for http server
type Config struct {
	Name       string
	Host       string
	Port       int
	HTTPParams HTTPParams
}

// HTTPParams is a set of rules for http request
type HTTPParams struct {
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

// NewServer create new instance of http server
func NewServer(params Config, handler http.Handler, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}

	return &Server{
		name: params.Name,
		log:  log,
		httpServer: &http.Server{
			Addr:              fmt.Sprintf("%s:%d", params.Host, params.Port),
			Handler:           handler,
			ReadHeaderTimeout: params.HTTPParams.ReadHeaderTimeout,
			ReadTimeout:       params.HTTPParams.ReadTimeout,
			WriteTimeout:      params.HTTPParams.WriteTimeout,
			IdleTimeout:       params.HTTPParams.IdleTimeout,
		},
	}
}

// Run start listening and serving http requests
func (s *Server) Run() error {
	s.log.Info("server starting", "server", s.name, "url", "http://"+s.httpServer.Addr)
	err := s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%s listen and serve: %w", s.name, err)
	}
	return nil
}

// Shutdown graceful turn off the http server
func (s *Server) Shutdown(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("%s shutdown: %w", s.name, err)
	}
	s.log.Info("server stopped", "server", s.name)
	return nil
}
