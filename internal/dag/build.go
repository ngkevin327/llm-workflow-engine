package dag

import (
	"fmt"
	"strings"
)

// BuildGraph constructs a Graph from nodes and edges with validation.
func BuildGraph(name string, nodes []Node, edges []Edge) (Graph, error) {
	if strings.TrimSpace(name) == "" {
		return Graph{}, fmt.Errorf("build graph: %w", ValidationError{Field: "name", Message: "required"})
	}
	g := NewGraph(name, nodes, edges)
	if err := Validate(g); err != nil {
		return Graph{}, fmt.Errorf("build graph %q: %w", name, err)
	}
	return g, nil
}

// MustBuildGraph panics on error; for tests and seeds only.
func MustBuildGraph(name string, nodes []Node, edges []Edge) Graph {
	g, err := BuildGraph(name, nodes, edges)
	if err != nil {
		panic(err)
	}
	return g
}
