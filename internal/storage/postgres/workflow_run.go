package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// WorkflowRun tracks execution state with optimistic locking.
type WorkflowRun struct {
	ID         uuid.UUID
	WorkflowID uuid.UUID
	Status     string
	RowVersion int64
	Metadata   map[string]interface{}
}

// CreateWorkflowRun inserts a new run row.
func CreateWorkflowRun(ctx context.Context, pool *pgxpool.Pool, workflowID uuid.UUID) (WorkflowRun, error) {
	id := uuid.New()
	meta, _ := json.Marshal(map[string]interface{}{"source": "api"})
	var run WorkflowRun
	err := pool.QueryRow(ctx,
		`INSERT INTO workflow_runs (id, workflow_id, status, row_version, metadata)
		 VALUES ($1, $2, 'running', 1, $3::jsonb)
		 RETURNING id, workflow_id, status, row_version, metadata`,
		id, workflowID, meta,
	).Scan(&run.ID, &run.WorkflowID, &run.Status, &run.RowVersion, &run.Metadata)
	if err != nil {
		return WorkflowRun{}, fmt.Errorf("create run: %w", err)
	}
	return run, nil
}

// UpdateWorkflowRunStatus updates status when row_version matches (optimistic lock).
func UpdateWorkflowRunStatus(ctx context.Context, pool *pgxpool.Pool, runID uuid.UUID, expectVersion int64, status string) error {
	tag, err := pool.Exec(ctx,
		`UPDATE workflow_runs SET status = $1, row_version = row_version + 1,
		 metadata = metadata || jsonb_build_object('status', $1), updated_at = now()
		 WHERE id = $2 AND row_version = $3`,
		status, runID, expectVersion,
	)
	if err != nil {
		return fmt.Errorf("update run: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("optimistic lock conflict on run %s", runID)
	}
	return nil
}

// GetWorkflowRun loads a run by id.
func GetWorkflowRun(ctx context.Context, pool *pgxpool.Pool, runID uuid.UUID) (WorkflowRun, error) {
	var run WorkflowRun
	var meta []byte
	err := pool.QueryRow(ctx,
		`SELECT id, workflow_id, status, row_version, metadata FROM workflow_runs WHERE id = $1`,
		runID,
	).Scan(&run.ID, &run.WorkflowID, &run.Status, &run.RowVersion, &meta)
	if err == pgx.ErrNoRows {
		return WorkflowRun{}, fmt.Errorf("run not found")
	}
	if err != nil {
		return WorkflowRun{}, err
	}
	_ = json.Unmarshal(meta, &run.Metadata)
	return run, nil
}
