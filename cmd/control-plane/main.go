// Package main implements the controller of load balancer.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Brykl/load-balancer/internal/config"
	"github.com/Brykl/load-balancer/internal/logger"
	"github.com/Brykl/load-balancer/internal/transport"
)

func main() {
	cfgPath := flag.String("config", "./configs/config.yml", "path to config file")
	flag.Parse()

	cfg, err := config.ReadConfig(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config init: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.NewLogger(logger.Config{
		Format: cfg.Logger.Format,
		Mode:   cfg.Logger.Mode,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger init: %v\n", err)
		os.Exit(1)
	}

	log.Info("server starting", "url:", fmt.Sprintf("http://%s:%d", cfg.Transport.Host, cfg.Transport.Port))
	if err := run(cfg, log); err != nil {
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("application stopped gracefully")
}

func run(cfg *config.Config, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := transport.NewRouter(log)

	srv := transport.NewServer(transport.Config{
		Host: cfg.Transport.Host,
		Port: cfg.Transport.Port,
		HTTPParams: transport.HTTPParams{
			ReadHeaderTimeout: cfg.Transport.Timeouts.ReadHeader,
			IdleTimeout:       cfg.Transport.Timeouts.Idle,
			WriteTimeout:      cfg.Transport.Timeouts.Write,
			ReadTimeout:       cfg.Transport.Timeouts.Read,
		},
	}, handler)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run() }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	stop()

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
