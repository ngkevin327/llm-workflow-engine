package postgres

import (
	"context"
	"testing"

	"github.com/orchestrator/workflow/internal/domain"
)

func TestWorkflowRepository_Save(t *testing.T) {
	dsn := SkipIfNoPostgres(t)
	repo := NewWorkflowRepository(dsn)
	g := domain.NewGraph("test", []domain.Node{
		{ID: "a", Name: "start", Type: domain.NodeTypeLLM},
	}, nil)
	rec, err := repo.Save(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Name != "test" {
		t.Fatalf("name=%s", rec.Name)
	}
}
