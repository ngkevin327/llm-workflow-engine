package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

// CheckpointRecord is persisted checkpoint metadata and payload bytes.
type CheckpointRecord struct {
	RunID      string
	WorkflowID string
	Version    int64
	Payload    []byte
}

// SaveCheckpointBytes persists serialized checkpoint bytes to postgres.
func SaveCheckpointBytes(ctx context.Context, pool *pgxpool.Pool, rec CheckpointRecord) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO workflow_checkpoints (run_id, workflow_id, version, payload, updated_at)
		 VALUES ($1::uuid, $2::uuid, $3, $4, now())
		 ON CONFLICT (run_id) DO UPDATE SET version = $3, payload = $4, updated_at = now()`,
		rec.RunID, rec.WorkflowID, rec.Version, rec.Payload,
	)
	if err != nil {
		return fmt.Errorf("upsert checkpoint: %w", err)
	}
	return nil
}

// LoadCheckpointBytes reads serialized checkpoint bytes from postgres.
func LoadCheckpointBytes(ctx context.Context, pool *pgxpool.Pool, runID string) ([]byte, error) {
	var payload []byte
	err := pool.QueryRow(ctx,
		`SELECT payload FROM workflow_checkpoints WHERE run_id = $1::uuid`, runID,
	).Scan(&payload)
	if err != nil {
		return nil, fmt.Errorf("load checkpoint: %w", err)
	}
	return payload, nil
}
