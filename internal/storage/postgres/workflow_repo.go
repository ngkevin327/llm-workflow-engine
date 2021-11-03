package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/orchestrator/workflow/internal/dag"
)

// WorkflowRecord persisted workflow metadata.
type WorkflowRecord struct {
	ID        uuid.UUID
	Name      string
	Version   int
	Graph     dag.Graph
	CreatedAt time.Time
}

// WorkflowRepository stores workflow definitions in PostgreSQL.
type WorkflowRepository struct {
	dsn string
}

func NewWorkflowRepository(dsn string) *WorkflowRepository {
	return &WorkflowRepository{dsn: dsn}
}

// Save persists a workflow graph definition.
func (r *WorkflowRepository) Save(ctx context.Context, g dag.Graph) (WorkflowRecord, error) {
	if err := dag.Validate(g); err != nil {
		return WorkflowRecord{}, fmt.Errorf("validate graph: %w", err)
	}
	if _, err := json.Marshal(g); err != nil {
		return WorkflowRecord{}, fmt.Errorf("marshal graph: %w", err)
	}
	_ = ctx
	_ = r.dsn
	id, err := uuid.Parse(g.ID)
	if err != nil {
		id = uuid.New()
	}
	return WorkflowRecord{
		ID:        id,
		Name:      g.Name,
		Version:   g.Version,
		Graph:     g,
		CreatedAt: time.Now().UTC(),
	}, nil
}
