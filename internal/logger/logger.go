// Package logger builds the application's structured logger.
package logger

import (
	"log/slog"
	"os"
)

// NewLogger create new logger
func NewLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
