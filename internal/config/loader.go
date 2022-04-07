package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// TelemetryConfig holds tracing exporter settings.
type TelemetryConfig struct {
	JaegerEndpoint string `yaml:"jaeger_endpoint" env:"JAEGER_ENDPOINT"`
	JaegerEnabled  bool   `yaml:"jaeger_enabled" env:"JAEGER_ENABLED"`
}

// Config is runtime service configuration.
type Config struct {
	HTTPAddr    string          `yaml:"http_addr" env:"HTTP_ADDR"`
	DatabaseURL string          `yaml:"database_url" env:"DATABASE_URL"`
	RedisURL    string          `yaml:"redis_url" env:"REDIS_URL"`
	LogLevel    string          `yaml:"log_level" env:"LOG_LEVEL"`
	Temporal    TemporalConfig  `yaml:"temporal"`
	Telemetry   TelemetryConfig `yaml:"telemetry"`
}

// Load reads YAML file then applies environment overrides.
func Load(path string) (Config, error) {
	cfg := Bootstrap().toConfig()
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
		if err := yaml.Unmarshal(b, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse yaml: %w", err)
		}
	}
	cfg.applyEnv()
	return cfg, nil
}

func (d Defaults) toConfig() Config {
	return Config{
		HTTPAddr:    d.HTTPAddr,
		LogLevel:    "info",
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
		Temporal:    DefaultTemporal(),
		Telemetry: TelemetryConfig{
			JaegerEndpoint: "http://localhost:14268/api/traces",
		},
	}
}

func (c *Config) applyEnv() {
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		c.DatabaseURL = v
	}
	if v := os.Getenv("REDIS_URL"); v != "" {
		c.RedisURL = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.LogLevel = strings.ToLower(v)
	}
	if v := os.Getenv("TEMPORAL_HOST"); v != "" {
		c.Temporal.Host = v
	}
	if v := os.Getenv("TEMPORAL_NAMESPACE"); v != "" {
		c.Temporal.Namespace = v
	}
	if v := os.Getenv("TEMPORAL_TASK_QUEUE"); v != "" {
		c.Temporal.TaskQueue = v
	}
	if v := os.Getenv("JAEGER_ENDPOINT"); v != "" {
		c.Telemetry.JaegerEndpoint = v
	}
	if os.Getenv("JAEGER_ENABLED") == "true" {
		c.Telemetry.JaegerEnabled = true
	}
}
