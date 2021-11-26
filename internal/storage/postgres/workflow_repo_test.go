package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/orchestrator/workflow/internal/domain"
)

func TestWorkflowRepository_Save(t *testing.T) {
	dsn := SkipIfNoPostgres(t)
	repo := NewWorkflowRepository(dsn)
	g := domain.NewGraph("test", []domain.Node{
		{ID: "a", Name: "start", Type: domain.NodeTypeLLM},
	}, nil)
	id, err := repo.Save(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if id == uuid.Nil {
		t.Fatal("expected id")
	}
}
