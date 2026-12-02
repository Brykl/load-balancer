// Package main implements the controller of load balancer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Brykl/load-balancer/internal/adapter/healthcheck"
	"github.com/Brykl/load-balancer/internal/adapter/proxy"
	"github.com/Brykl/load-balancer/internal/adapter/storage/file"
	"github.com/Brykl/load-balancer/internal/config"
	"github.com/Brykl/load-balancer/internal/logger"
	"github.com/Brykl/load-balancer/internal/transport"
	proxyUsecase "github.com/Brykl/load-balancer/internal/usecase/proxy"
	"github.com/Brykl/load-balancer/internal/usecase/service"
)

// @title           Load Balancer Control Plane API
// @version         1.0
// @description     API for managing services and backends.
// @BasePath        /
func main() {
	cfgPath := flag.String("config", "./configs/config.yml", "path to config file")
	statePath := flag.String("state", "./data/state.json", "path to JSON state file")
	flag.Parse()

	cfg, err := config.ReadConfig(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config init: %v\n", err)
		os.Exit(1)
	}

	log, closeLog, err := logger.NewLogger(logger.Config{
		Format: cfg.Logger.Format,
		Mode:   cfg.Logger.Mode,
		Path:   cfg.Logger.Output,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger init: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := closeLog(); err != nil {
			fmt.Fprintf(os.Stderr, "logger close: %v\n", err)
		}
	}()

	if err := run(cfg, log, *statePath); err != nil {
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("application stopped gracefully")
}

func run(cfg *config.Config, log *slog.Logger, statePath string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	healthAdapter := healthcheck.NewChecker(5 * time.Second)
	svcRepo, err := file.NewRepo(statePath)
	if err != nil {
		return fmt.Errorf("initialize storage at %q: %w", statePath, err)
	}

	svcUsecase := service.NewUsecase(healthAdapter, svcRepo)
	handler := transport.NewRouter(log, svcUsecase)

	controlSrv := transport.NewServer(transport.Config{
		Name: "control-plane",
		Host: cfg.Transport.Host,
		Port: cfg.Transport.Port,
		HTTPParams: transport.HTTPParams{
			ReadHeaderTimeout: cfg.Transport.Timeouts.ReadHeader,
			IdleTimeout:       cfg.Transport.Timeouts.Idle,
			WriteTimeout:      cfg.Transport.Timeouts.Write,
			ReadTimeout:       cfg.Transport.Timeouts.Read,
		},
	}, handler, log)

	svcProxy := proxyUsecase.New(svcRepo)
	proxy := proxy.New(svcProxy, log)
	dataSrv := transport.NewServer(transport.Config{
		Name: "data-plane",
		Host: cfg.Proxy.Host,
		Port: cfg.Proxy.Port,
		HTTPParams: transport.HTTPParams{
			ReadHeaderTimeout: cfg.Proxy.Timeouts.ReadHeader,
			IdleTimeout:       cfg.Proxy.Timeouts.Idle,
			WriteTimeout:      cfg.Proxy.Timeouts.Write,
			ReadTimeout:       cfg.Proxy.Timeouts.Read,
		},
	}, proxy, log)

	errCh := make(chan error, 2)
	go func() { errCh <- controlSrv.Run() }()
	go func() { errCh <- dataSrv.Run() }()

	var runErr error
	select {
	case runErr = <-errCh:
		log.Error("server exited unexpectedly", "err", runErr)
	case <-ctx.Done():
	}
	stop()

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	return errors.Join(
		runErr,
		dataSrv.Shutdown(shutdownCtx),
		controlSrv.Shutdown(shutdownCtx),
	)
}
