// Package logger builds the application's structured logger.
package logger

import (
	"fmt"
	"log/slog"
	"os"
)

// Config holds settings for creating a logger.
type Config struct {
	Format string
	Mode   string
}

// NewLogger creates a configured slog.Logger.
func NewLogger(cfg Config) (*slog.Logger, error) {
	var opts *slog.HandlerOptions
	switch cfg.Mode {
	case "dev":
		opts = &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}
	case "debug":
		opts = &slog.HandlerOptions{Level: slog.LevelDebug}
	case "normal":
		opts = &slog.HandlerOptions{Level: slog.LevelInfo}
	default:
		return nil, fmt.Errorf("unsupported logger mode: %q", cfg.Mode)
	}

	var handler slog.Handler
	switch cfg.Format {
	case "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	default:
		return nil, fmt.Errorf("unsupported logger format: %q", cfg.Format)
	}

	return slog.New(handler), nil
}
