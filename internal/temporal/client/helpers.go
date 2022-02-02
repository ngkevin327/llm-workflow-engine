package client

import (
	"fmt"
	"os"

	"go.temporal.io/sdk/client"

	"github.com/orchestrator/workflow/internal/config"
)

var loaded config.TemporalConfig

func loadTemporalConfig() config.TemporalConfig {
	if loaded.Host != "" {
		return loaded
	}
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		loaded = config.DefaultTemporal()
		return loaded
	}
	loaded = cfg.Temporal
	return loaded
}

// DefaultOptions reads Temporal connection settings from config and environment.
func DefaultOptions() client.Options {
	tc := loadTemporalConfig()
	return client.Options{HostPort: tc.Host, Namespace: tc.Namespace}
}

// DialFromEnv connects using worker-compatible defaults.
func DialFromEnv() (client.Client, error) {
	c, err := client.Dial(DefaultOptions())
	if err != nil {
		return nil, fmt.Errorf("temporal dial: %w", err)
	}
	return c, nil
}

// TaskQueue returns worker task queue name.
func TaskQueue() string {
	return loadTemporalConfig().TaskQueue
}
