package storage

import (
	"context"

	"github.com/google/uuid"
	"github.com/orchestrator/workflow/internal/domain"
)

// WorkflowStore persists workflow definitions.
type WorkflowStore interface {
	Save(ctx context.Context, g domain.Graph) (uuid.UUID, error)
	Get(ctx context.Context, id uuid.UUID) (domain.Graph, error)
}

// RunEventStore records workflow run lifecycle events.
type RunEventStore interface {
	Append(ctx context.Context, runID uuid.UUID, eventType string, payload []byte) error
}
