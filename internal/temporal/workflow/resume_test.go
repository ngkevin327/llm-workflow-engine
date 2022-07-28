package workflow

import (
	"testing"

	"github.com/orchestrator/workflow/internal/state"
)

func TestResumeStartIndex_afterPartialBranchFailure(t *testing.T) {
	order := []string{"root", "branch-a-1", "branch-b-1", "join"}
	// branch-b completed before branch-a due to parallel timing
	cp := state.Checkpoint{Completed: []string{"root", "branch-b-1"}}
	idx := resumeStartIndex(order, cp)
	if idx != 1 {
		t.Fatalf("expected resume at branch-a-1 (index 1), got %d", idx)
	}
}

func TestNormalizeCompletedAgainstOrder_reordersBranchCompletions(t *testing.T) {
	order := []string{"a", "b", "c"}
	completed := []string{"c", "a", "b"}
	got := normalizeCompletedAgainstOrder(order, completed)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestResumeStartIndex_allComplete(t *testing.T) {
	order := []string{"a", "b"}
	cp := state.Checkpoint{Completed: []string{"a", "b"}}
	if resumeStartIndex(order, cp) != len(order) {
		t.Fatal("expected end of order")
	}
}
