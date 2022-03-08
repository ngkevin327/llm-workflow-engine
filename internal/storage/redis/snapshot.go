package redis

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"

	"github.com/orchestrator/workflow/internal/state"
)

// SnapshotStore delegates checkpoint persistence to state.RedisStore.
type SnapshotStore struct {
	inner state.Store
}

// NewSnapshotStore wraps a Redis state store for legacy callers.
func NewSnapshotStore(client *redis.Client, ttl time.Duration) *SnapshotStore {
	return &SnapshotStore{inner: state.NewRedisStore(client, ttl)}
}

// Save persists a checkpoint via the state store interface.
func (s *SnapshotStore) Save(ctx context.Context, cp state.Checkpoint) error {
	return s.inner.SaveCheckpoint(ctx, cp)
}

// Load reads a checkpoint for a workflow run.
func (s *SnapshotStore) Load(ctx context.Context, runID string) (state.Checkpoint, error) {
	return s.inner.LoadCheckpoint(ctx, runID)
}
