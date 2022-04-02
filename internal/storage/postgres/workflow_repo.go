package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/storage"
)

type WorkflowRecord struct {
	ID        uuid.UUID
	Name      string
	Version   int
	Graph     domain.Graph
	CreatedAt time.Time
}

type WorkflowRepository struct {
	dsn string
}

var _ storage.WorkflowStore = (*WorkflowRepository)(nil)

func NewWorkflowRepository(dsn string) *WorkflowRepository {
	return &WorkflowRepository{dsn: dsn}
}

func (r *WorkflowRepository) Save(ctx context.Context, g domain.Graph) (uuid.UUID, error) {
	rec, err := r.saveRecord(ctx, g)
	if err != nil {
		return uuid.Nil, err
	}
	return rec.ID, nil
}

func (r *WorkflowRepository) Get(ctx context.Context, id uuid.UUID) (domain.Graph, error) {
	_ = ctx
	_ = id
	return domain.Graph{}, fmt.Errorf("not implemented: use WorkflowCache read-through")
}

func (r *WorkflowRepository) saveRecord(ctx context.Context, g domain.Graph) (WorkflowRecord, error) {
	if err := dag.Validate(g); err != nil {
		return WorkflowRecord{}, fmt.Errorf("validate graph: %w", err)
	}
	if _, err := json.Marshal(g); err != nil {
		return WorkflowRecord{}, fmt.Errorf("marshal graph: %w", err)
	}
	_ = ctx
	_ = r.dsn
	uid, err := uuid.Parse(g.ID)
	if err != nil {
		uid = uuid.New()
	}
	return WorkflowRecord{
		ID: uid, Name: g.Name, Version: g.Version, Graph: g, CreatedAt: time.Now().UTC(),
	}, nil
}
