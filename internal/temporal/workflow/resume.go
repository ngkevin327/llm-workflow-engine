package workflow

import "github.com/orchestrator/workflow/internal/state"

// ApplyResumeCheckpoint seeds workflow input from persisted state.
func ApplyResumeCheckpoint(in DAGInput, cp state.Checkpoint) DAGInput {
	in.ResumeCheckpoint = cp
	return in
}

func resumeStartIndex(order []string, cp state.Checkpoint) int {
	if len(cp.Completed) == 0 {
		return 0
	}
	done := map[string]struct{}{}
	for _, id := range cp.Completed {
		done[id] = struct{}{}
	}
	for i, id := range order {
		if _, ok := done[id]; !ok {
			return i
		}
	}
	return len(order)
}
