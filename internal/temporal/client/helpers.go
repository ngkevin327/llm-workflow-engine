package client

import (
	"fmt"
	"os"

	"go.temporal.io/sdk/client"
)

// DefaultOptions reads Temporal connection settings from environment.
func DefaultOptions() client.Options {
	host := os.Getenv("TEMPORAL_HOST")
	if host == "" {
		host = "localhost:7233"
	}
	ns := os.Getenv("TEMPORAL_NAMESPACE")
	if ns == "" {
		ns = "default"
	}
	return client.Options{HostPort: host, Namespace: ns}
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
	q := os.Getenv("TEMPORAL_TASK_QUEUE")
	if q == "" {
		return "workflow-dag"
	}
	return q
}
