package dag

import (
	"fmt"
	"strings"

	"github.com/orchestrator/workflow/internal/domain"
)

func BuildGraph(name string, nodes []domain.Node, edges []domain.Edge) (domain.Graph, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Graph{}, fmt.Errorf("build graph: %w", ValidationError{Field: "name", Message: "required"})
	}
	g := domain.NewGraph(name, nodes, edges)
	g.Version = domain.SchemaVersionV1
	if err := Validate(g); err != nil {
		return domain.Graph{}, fmt.Errorf("build graph %q: %w", name, err)
	}
	return g, nil
}

func MustBuildGraph(name string, nodes []domain.Node, edges []domain.Edge) domain.Graph {
	g, err := BuildGraph(name, nodes, edges)
	if err != nil {
		panic(err)
	}
	return g
}

// BuildGraphFromV1 builds from a versioned definition payload.
func BuildGraphFromV1(def domain.WorkflowDefinitionV1) (domain.Graph, error) {
	return BuildGraph(def.Name, def.Nodes, def.Edges)
}
