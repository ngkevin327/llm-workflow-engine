package postgres

import (
	"context"
	"fmt"
	"sync"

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

// RunEventPublisher buffers events for batched insert.
type RunEventPublisher struct {
	pool    *pgxpool.Pool
	mu      sync.Mutex
	pending []RunEvent
}

// NewRunEventPublisher creates a buffered publisher.
func NewRunEventPublisher(pool *pgxpool.Pool) *RunEventPublisher {
	return &RunEventPublisher{pool: pool}
}

// Enqueue adds an event to the buffer.
func (p *RunEventPublisher) Enqueue(ctx context.Context, ev RunEvent) error {
	_ = ctx
	p.mu.Lock()
	p.pending = append(p.pending, ev)
	p.mu.Unlock()
	return nil
}

// Flush writes all pending events with retry on transient batch failure.
func (p *RunEventPublisher) Flush(ctx context.Context) error {
	p.mu.Lock()
	events := p.pending
	p.pending = nil
	p.mu.Unlock()
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if err := InsertRunEventsBatch(ctx, p.pool, events); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	// re-queue events so they are not lost
	p.mu.Lock()
	p.pending = append(events, p.pending...)
	p.mu.Unlock()
	return fmt.Errorf("flush events after retries: %w", lastErr)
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
