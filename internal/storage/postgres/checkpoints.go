package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/orchestrator/workflow/internal/state"
)

// SaveCheckpoint persists checkpoint bytes to postgres.
func SaveCheckpoint(ctx context.Context, pool *pgxpool.Pool, cp state.Checkpoint) error {
	b, err := state.Serialize(&cp)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx,
		`INSERT INTO workflow_checkpoints (run_id, workflow_id, version, payload, updated_at)
		 VALUES ($1::uuid, $2::uuid, $3, $4, now())
		 ON CONFLICT (run_id) DO UPDATE SET version = $3, payload = $4, updated_at = now()`,
		cp.RunID, cp.WorkflowID, cp.Version, b,
	)
	if err != nil {
		return fmt.Errorf("upsert checkpoint: %w", err)
	}
	return nil
}

// LoadCheckpoint reads checkpoint from postgres.
func LoadCheckpoint(ctx context.Context, pool *pgxpool.Pool, runID string) (state.Checkpoint, error) {
	var payload []byte
	err := pool.QueryRow(ctx,
		`SELECT payload FROM workflow_checkpoints WHERE run_id = $1::uuid`, runID,
	).Scan(&payload)
	if err != nil {
		return state.Checkpoint{}, fmt.Errorf("load checkpoint: %w", err)
	}
	return state.Deserialize(payload)
}
