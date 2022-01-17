package dag

import (
	"testing"

	"github.com/orchestrator/workflow/internal/domain"
)

func TestTopologicalSort_wideFanIn_stable(t *testing.T) {
	// two roots converge on merge — order among roots must be stable (a before b)
	cfg := map[string]string{"url": "http://localhost"}
	g := domain.Graph{
		Name: "fan-in",
		Nodes: []domain.Node{
			{ID: "b", Name: "b", Type: domain.NodeTypeTool, Config: cfg},
			{ID: "a", Name: "a", Type: domain.NodeTypeTool, Config: cfg},
			{ID: "merge", Name: "merge", Type: domain.NodeTypeTool, Config: cfg},
		},
		Edges: []domain.Edge{{From: "a", To: "merge"}, {From: "b", To: "merge"}},
	}
	order, err := TopologicalSort(g)
	if err != nil {
		t.Fatal(err)
	}
	if order[0] != "a" || order[1] != "b" {
		t.Fatalf("unexpected order: %v", order)
	}
	if order[2] != "merge" {
		t.Fatalf("merge last: %v", order)
	}
}
