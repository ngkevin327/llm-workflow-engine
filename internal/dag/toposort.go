package dag

import (
	"sort"

	"github.com/orchestrator/workflow/internal/domain"
)

// TopologicalSort returns node ids in stable execution order.
// Queue ordering is lexicographic so wide fan-in graphs do not shuffle dependents.
func TopologicalSort(g domain.Graph) ([]string, error) {
	if err := Validate(g); err != nil {
		return nil, err
	}
	adj := g.Adjacency()
	inDegree := make(map[string]int, len(g.Nodes))
	for _, n := range g.Nodes {
		inDegree[n.ID] = 0
	}
	for _, e := range g.Edges {
		inDegree[e.To]++
	}
	queue := make([]string, 0)
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	sort.Strings(queue)
	order := make([]string, 0, len(g.Nodes))
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)
		for _, next := range adj[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
		sort.Strings(queue)
	}
	if len(order) != len(g.Nodes) {
		return nil, ErrCycleDetected()
	}
	return order, nil
}
