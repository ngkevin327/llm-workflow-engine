package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"

	"github.com/orchestrator/workflow/internal/state"
)

// SnapshotStore persists workflow checkpoints in Redis.
type SnapshotStore struct {
	client *redis.Client
	ttl    time.Duration
}

// NewSnapshotStore creates a redis-backed snapshot store.
func NewSnapshotStore(client *redis.Client, ttl time.Duration) *SnapshotStore {
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return &SnapshotStore{client: client, ttl: ttl}
}

func (s *SnapshotStore) key(runID string) string {
	return "wf:snapshot:" + runID
}

// Save persists a checkpoint payload.
func (s *SnapshotStore) Save(ctx context.Context, cp state.Checkpoint) error {
	b, err := state.Serialize(&cp)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.key(cp.RunID), b, s.ttl).Err()
}

// Load reads a checkpoint for a workflow run.
func (s *SnapshotStore) Load(ctx context.Context, runID string) (state.Checkpoint, error) {
	b, err := s.client.Get(ctx, s.key(runID)).Bytes()
	if err == redis.Nil {
		return state.Checkpoint{}, fmt.Errorf("checkpoint not found")
	}
	if err != nil {
		return state.Checkpoint{}, err
	}
	return state.Deserialize(b)
}
