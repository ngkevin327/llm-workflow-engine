package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// RunEvent is a single workflow run audit event.
type RunEvent struct {
	RunID      string
	WorkflowID string
	EventType  string
	Payload    []byte
}

// InsertRunEventsBatch inserts multiple run events in one round trip.
func InsertRunEventsBatch(ctx context.Context, pool *pgxpool.Pool, events []RunEvent) error {
	if len(events) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, ev := range events {
		batch.Queue(
			`INSERT INTO workflow_run_events (run_id, workflow_id, event_type, payload) VALUES ($1,$2,$3,$4)`,
			ev.RunID, ev.WorkflowID, ev.EventType, ev.Payload,
		)
	}
	br := pool.SendBatch(ctx, batch)
	defer br.Close()
	for i := 0; i < len(events); i++ {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("batch insert event %d: %w", i, err)
		}
	}
	return nil
}
