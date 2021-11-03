package dag

import "fmt"

// ValidationError describes a DAG constraint violation.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Validate checks node references, edge endpoints, and acyclicity.
func Validate(g Graph) error {
	ids := make(map[string]struct{}, len(g.Nodes))
	for _, n := range g.Nodes {
		if n.ID == "" {
			return ValidationError{Field: "nodes", Message: "node id is required"}
		}
		ids[n.ID] = struct{}{}
	}

	inDegree := make(map[string]int, len(g.Nodes))
	adj := make(map[string][]string, len(g.Nodes))
	for id := range ids {
		inDegree[id] = 0
		adj[id] = nil
	}

	for _, e := range g.Edges {
		if _, ok := ids[e.From]; !ok {
			return ValidationError{Field: "edges", Message: fmt.Sprintf("unknown from node %q", e.From)}
		}
		if _, ok := ids[e.To]; !ok {
			return ValidationError{Field: "edges", Message: fmt.Sprintf("unknown to node %q", e.To)}
		}
		adj[e.From] = append(adj[e.From], e.To)
		inDegree[e.To]++
	}

	queue := make([]string, 0, len(g.Nodes))
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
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
		return ValidationError{Field: "graph", Message: "cycle detected or unreachable nodes"}
	}
	return nil
}
