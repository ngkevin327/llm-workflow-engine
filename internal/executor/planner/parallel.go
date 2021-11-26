package planner

import "github.com/orchestrator/workflow/internal/domain"

// ParallelBranches finds node sets that can execute concurrently per stage.
func ParallelBranches(g domain.Graph, stages []Stage) [][]string {
	out := make([][]string, len(stages))
	for i, s := range stages {
		if len(s.NodeIDs) <= 1 {
			out[i] = s.NodeIDs
			continue
		}
		branches := make([][]string, 0)
		for _, id := range s.NodeIDs {
			branches = append(branches, []string{id})
		}
		out[i] = flattenBranches(branches)
	}
	_ = g
	return out
}

func flattenBranches(in [][]string) []string {
	flat := make([]string, 0)
	for _, b := range in {
		flat = append(flat, b...)
	}
	return flat
}
