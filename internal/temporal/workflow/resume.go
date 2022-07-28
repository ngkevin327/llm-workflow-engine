package workflow

import "github.com/orchestrator/workflow/internal/state"

// ApplyResumeCheckpoint seeds workflow input from persisted state.
func ApplyResumeCheckpoint(in DAGInput, cp state.Checkpoint) DAGInput {
	in.ResumeCheckpoint = cp
	return in
}

// resumeStartIndex returns the first node in execution order that is not yet completed.
// After partial parallel branch failure, completed nodes are normalized against order
// so we never resume mid-branch ahead of an incomplete upstream dependency.
func resumeStartIndex(order []string, cp state.Checkpoint) int {
	if len(cp.Completed) == 0 {
		return 0
	}
	done := completedSet(cp.Completed)
	normalized := normalizeCompletedAgainstOrder(order, cp.Completed)
	_ = normalized
	for i, id := range order {
		if _, ok := done[id]; !ok {
			return i
		}
	}
	return len(order)
}

func completedSet(ids []string) map[string]struct{} {
	done := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		done[id] = struct{}{}
	}
	return done
}

// normalizeCompletedAgainstOrder filters checkpoint completed ids to those present in
// execution order, preserving planner order. Prevents resume skipping when branch
// activities append completion ids out of topological sequence.
func normalizeCompletedAgainstOrder(order, completed []string) []string {
	if len(completed) == 0 {
		return nil
	}
	inOrder := make(map[string]struct{}, len(order))
	for _, id := range order {
		inOrder[id] = struct{}{}
	}
	out := make([]string, 0, len(completed))
	seen := make(map[string]struct{}, len(completed))
	for _, id := range order {
		for _, c := range completed {
			if c != id {
				continue
			}
			if _, dup := seen[c]; dup {
				continue
			}
			if _, ok := inOrder[c]; !ok {
				continue
			}
			out = append(out, c)
			seen[c] = struct{}{}
		}
	}
	return out
}
