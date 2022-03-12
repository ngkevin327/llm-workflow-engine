package state

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
)

// CleanupTerminalRunKeys removes checkpoint and auxiliary keys after terminal failure.
func CleanupTerminalRunKeys(ctx context.Context, client *redis.Client, runID string) error {
	keys := []string{
		"wf:checkpoint:" + runID,
		"wf:run:meta:" + runID,
		"wf:run:lock:" + runID,
	}
	pipe := client.Pipeline()
	for _, k := range keys {
		pipe.Del(ctx, k)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("cleanup terminal keys: %w", err)
	}
	return nil
}

// RegisterTerminalCleanup hooks redis store delete with auxiliary key sweep.
func (s *RedisStore) RegisterTerminalCleanup(client *redis.Client) {
	s.onTerminal = func(ctx context.Context, runID string) error {
		return CleanupTerminalRunKeys(ctx, client, runID)
	}
}
