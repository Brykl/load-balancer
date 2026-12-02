// Package logger builds the application's structured logger.
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// Config holds settings for creating a logger.
type Config struct {
	Format string
	Mode   string
	Path   string
}

// NewLogger creates a configured slog.Logger.
func NewLogger(cfg Config) (*slog.Logger, func() error, error) {
	var opts *slog.HandlerOptions
	switch cfg.Mode {
	case "dev":
		opts = &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}
	case "debug":
		opts = &slog.HandlerOptions{Level: slog.LevelDebug}
	case "normal":
		opts = &slog.HandlerOptions{Level: slog.LevelInfo}
	default:
		return nil, nil, fmt.Errorf("unsupported logger mode: %q", cfg.Mode)
	}

	var w io.Writer = os.Stdout
	closeFn := func() error { return nil }

	if cfg.Path != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.Path), 0o750); err != nil {
			return nil, nil, fmt.Errorf("create log dir: %w", err)
		}

		logFile, err := os.OpenFile(cfg.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, nil, fmt.Errorf("open log file: %w", err)
		}

		w = io.MultiWriter(os.Stdout, logFile)
		closeFn = logFile.Close
	}

	var handler slog.Handler
	switch cfg.Format {
	case "text":
		handler = slog.NewTextHandler(w, opts)
	case "json":
		handler = slog.NewJSONHandler(w, opts)
	default:
		_ = closeFn()
		return nil, nil, fmt.Errorf("unsupported logger format: %q", cfg.Format)
	}

	return slog.New(handler), closeFn, nil
}
