// Package transport implements application-level as manager of http server
package transport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Server is http server instance
type Server struct {
	httpServer *http.Server
}

// Config for http server
type Config struct {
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
func NewServer(params Config, handler http.Handler) *Server {
	return &Server{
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
	err := s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}

// Shutdown graceful turn off the http server
func (s *Server) Shutdown(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
