package planner

import "github.com/orchestrator/workflow/internal/domain"

// Stage is a set of nodes that may run in parallel.
type Stage struct {
	Index   int
	NodeIDs []string
}

// MaterializeStages groups nodes into execution stages from a DAG.
func MaterializeStages(g domain.Graph, order []string) []Stage {
	if len(order) == 0 {
		return nil
	}
	depth := make(map[string]int, len(order))
	for _, id := range order {
		if d, ok := depth[id]; !ok || d == 0 {
			depth[id] = 0
		}
	}
	for _, e := range g.Edges {
		if depth[e.To] < depth[e.From]+1 {
			depth[e.To] = depth[e.From] + 1
		}
	}
	maxD := 0
	for _, d := range depth {
		if d > maxD {
			maxD = d
		}
	}
	stages := make([]Stage, maxD+1)
	for i := range stages {
		stages[i].Index = i
	}
	for _, id := range order {
		d := depth[id]
		stages[d].NodeIDs = append(stages[d].NodeIDs, id)
	}
	return stages
}
