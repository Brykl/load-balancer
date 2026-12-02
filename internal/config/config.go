// Package config handles loading and parsing application configuration.
package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

// Config represents the root application configuration.
type Config struct {
	App       App       `yaml:"app"`
	Transport Transport `yaml:"transport"`
	Proxy     Proxy     `yaml:"proxy"`
	Logger    Logger    `yaml:"logger"`
}

// App holds general application settings.
type App struct {
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// Transport holds HTTP server network and timeout settings.
type Transport struct {
	Host     string   `yaml:"host"`
	Port     int      `yaml:"port"`
	Timeouts Timeouts `yaml:"timeouts"`
}

// Proxy holds proxy network and timeout settings.
type Proxy struct {
	Host     string   `yaml:"host"`
	Port     int      `yaml:"port"`
	Timeouts Timeouts `yaml:"timeouts"`
}

// Timeouts defines HTTP server timeouts.
type Timeouts struct {
	ReadHeader time.Duration `yaml:"read_header"`
	Read       time.Duration `yaml:"read"`
	Write      time.Duration `yaml:"write"`
	Idle       time.Duration `yaml:"idle"`
}

// Logger holds logging configuration.
type Logger struct {
	Mode   string `yaml:"mode"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// ReadConfig reads and parses a YAML configuration file from the given path.
func ReadConfig(path string) (*Config, error) {
	dat, err := os.ReadFile(path) //nolint:gosec // config path is provided by the caller
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Load(dat, &cfg, yaml.WithKnownFields()); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	applyDefaults(&cfg)
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.App.ShutdownTimeout == 0 {
		cfg.App.ShutdownTimeout = 10 * time.Second
	}

	if cfg.Transport.Host == "" {
		cfg.Transport.Host = "localhost"
	}
	if cfg.Transport.Port == 0 {
		cfg.Transport.Port = 8091
	}

	if cfg.Transport.Timeouts.ReadHeader == 0 {
		cfg.Transport.Timeouts.ReadHeader = 5 * time.Second
	}
	if cfg.Transport.Timeouts.Read == 0 {
		cfg.Transport.Timeouts.Read = 15 * time.Second
	}
	if cfg.Transport.Timeouts.Write == 0 {
		cfg.Transport.Timeouts.Write = 15 * time.Second
	}
	if cfg.Transport.Timeouts.Idle == 0 {
		cfg.Transport.Timeouts.Idle = 60 * time.Second
	}

	if cfg.Logger.Mode == "" {
		cfg.Logger.Mode = "dev"
	}
	if cfg.Logger.Format == "" {
		cfg.Logger.Format = "text"
	}
	if cfg.Logger.Output == "" {
		cfg.Logger.Output = "./logs/app.txt"
	}
}

func validate(cfg *Config) error {
	if cfg.App.ShutdownTimeout <= 0 {
		return fmt.Errorf("app.shutdown_timeout must be positive")
	}
	if cfg.Transport.Port < 1 || cfg.Transport.Port > 65535 {
		return fmt.Errorf("transport.port must be between 1 and 65535, got %d", cfg.Transport.Port)
	}
	if cfg.Transport.Timeouts.ReadHeader <= 0 ||
		cfg.Transport.Timeouts.Read <= 0 ||
		cfg.Transport.Timeouts.Write <= 0 ||
		cfg.Transport.Timeouts.Idle <= 0 {
		return fmt.Errorf("transport.timeouts values must be positive")
	}

	switch cfg.Logger.Mode {
	case "dev", "normal", "debug":
	default:
		return fmt.Errorf("invalid logger.mode %q", cfg.Logger.Mode)
	}

	switch cfg.Logger.Format {
	case "text", "json":
	default:
		return fmt.Errorf("invalid logger.format %q", cfg.Logger.Format)
	}

	return nil
}
