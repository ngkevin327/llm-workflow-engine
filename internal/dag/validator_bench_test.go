package dag

import (
	"fmt"
	"testing"

	"github.com/orchestrator/workflow/internal/domain"
)

func benchGraph(n int) domain.Graph {
	nodes := make([]domain.Node, n)
	edges := make([]domain.Edge, 0, n-1)
	for i := 0; i < n; i++ {
		nodes[i] = domain.Node{
			ID:   fmt.Sprintf("n%d", i),
			Name: fmt.Sprintf("n%d", i),
			Type: domain.NodeTypeTool,
			Config: map[string]string{"url": "http://example.com"},
		}
		if i > 0 {
			edges = append(edges, domain.Edge{From: fmt.Sprintf("n%d", i-1), To: fmt.Sprintf("n%d", i)})
		}
	}
	return domain.Graph{Name: "bench", Nodes: nodes, Edges: edges}
}

func BenchmarkValidate_linear50(b *testing.B) {
	g := benchGraph(50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Validate(g); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidate_linear200(b *testing.B) {
	g := benchGraph(200)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Validate(g); err != nil {
			b.Fatal(err)
		}
	}
}
