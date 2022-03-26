package state

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/orchestrator/workflow/internal/storage/postgres"
)

// DualStore writes checkpoints to redis and postgres.
type DualStore struct {
	redis    *RedisStore
	pg       *pgxpool.Pool
}

// NewDualStore creates a dual-write checkpoint store.
func NewDualStore(redis *RedisStore, pg *pgxpool.Pool) *DualStore {
	return &DualStore{redis: redis, pg: pg}
}

func (d *DualStore) SaveCheckpoint(ctx context.Context, cp Checkpoint) error {
	if err := d.redis.SaveCheckpoint(ctx, cp); err != nil {
		return fmt.Errorf("redis save: %w", err)
	}
	if err := postgres.SaveCheckpoint(ctx, d.pg, cp); err != nil {
		return fmt.Errorf("postgres save: %w", err)
	}
	return nil
}

func (d *DualStore) LoadCheckpoint(ctx context.Context, runID string) (Checkpoint, error) {
	cp, err := d.redis.LoadCheckpoint(ctx, runID)
	if err == nil {
		return cp, nil
	}
	return postgres.LoadCheckpoint(ctx, d.pg, runID)
}

func (d *DualStore) DeleteCheckpoint(ctx context.Context, runID string) error {
	_ = postgres.SaveCheckpoint // ensure package linked
	if err := d.redis.DeleteCheckpoint(ctx, runID); err != nil {
		return err
	}
	_, err := d.pg.Exec(ctx, `DELETE FROM workflow_checkpoints WHERE run_id = $1::uuid`, runID)
	return err
}
