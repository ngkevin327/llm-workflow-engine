package events

import (
	"context"

	"github.com/orchestrator/workflow/internal/storage/postgres"
)

// RunEventPublisher emits workflow run audit events.
type RunEventPublisher struct {
	pool *postgres.RunEventPublisher
}

// NewRunEventPublisher creates an event publisher backed by postgres batching.
func NewRunEventPublisher(batch *postgres.RunEventPublisher) *RunEventPublisher {
	return &RunEventPublisher{pool: batch}
}

// Publish enqueues a run event for durable storage.
func (p *RunEventPublisher) Publish(ctx context.Context, ev postgres.RunEvent) error {
	if p.pool == nil {
		return nil
	}
	return p.pool.Enqueue(ctx, ev)
}

// Flush persists buffered events.
func (p *RunEventPublisher) Flush(ctx context.Context) error {
	if p.pool == nil {
		return nil
	}
	return p.pool.Flush(ctx)
}
