package state

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/orchestrator/workflow/internal/metrics"
)

// RedisStore implements Store using Redis strings.
type RedisStore struct {
	client     *redis.Client
	ttl        time.Duration
	onTerminal func(context.Context, string) error
}

// NewRedisStore creates a redis-backed state store.
func NewRedisStore(client *redis.Client, ttl time.Duration) *RedisStore {
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return &RedisStore{client: client, ttl: ttl}
}

func (s *RedisStore) key(runID string) string {
	return "wf:checkpoint:" + runID
}

// SaveCheckpoint persists checkpoint bytes.
func (s *RedisStore) SaveCheckpoint(ctx context.Context, cp Checkpoint) error {
	cp.BumpVersion()
	b, err := Serialize(&cp)
	if err != nil {
		return err
	}
	metrics.RecordCheckpointSize("redis", len(b))
	return s.client.Set(ctx, s.key(cp.RunID), b, s.ttl).Err()
}

// LoadCheckpoint reads a checkpoint for a run.
func (s *RedisStore) LoadCheckpoint(ctx context.Context, runID string) (Checkpoint, error) {
	b, err := s.client.Get(ctx, s.key(runID)).Bytes()
	if err == redis.Nil {
		return Checkpoint{}, fmt.Errorf("checkpoint not found")
	}
	if err != nil {
		return Checkpoint{}, err
	}
	return Deserialize(b)
}

// DeleteCheckpoint removes checkpoint data and auxiliary keys on terminal runs.
func (s *RedisStore) DeleteCheckpoint(ctx context.Context, runID string) error {
	if err := s.client.Del(ctx, s.key(runID)).Err(); err != nil {
		return err
	}
	if s.onTerminal != nil {
		return s.onTerminal(ctx, runID)
	}
	return nil
}
