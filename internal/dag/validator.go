package dag

import (
	"fmt"

	"github.com/orchestrator/workflow/internal/domain"
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func roots(inDegree map[string]int) []string {
	out := make([]string, 0)
	for id, deg := range inDegree {
		if deg == 0 {
			out = append(out, id)
		}
	}
	return out
}

// Validate runs structural and graph validation.
func Validate(g domain.Graph) error {
	return ValidateDetailed(g)
}

func validateAcyclic(g domain.Graph) error {
	if len(g.Nodes) == 1 {
		return nil
	}
	ids := make(map[string]struct{}, len(g.Nodes))
	for _, n := range g.Nodes {
		ids[n.ID] = struct{}{}
	}
	inDegree := make(map[string]int, len(g.Nodes))
	adj := make(map[string][]string, len(g.Nodes))
	for id := range ids {
		inDegree[id] = 0
		adj[id] = nil
	}
	for _, e := range g.Edges {
		adj[e.From] = append(adj[e.From], e.To)
		inDegree[e.To]++
	}
	queue := roots(inDegree)
	visited := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		visited++
		for _, next := range adj[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if visited != len(g.Nodes) {
		return ErrCycleDetected()
	}
	return nil
}
