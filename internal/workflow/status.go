package workflow

import "fmt"

// RunStatus represents lifecycle state of a workflow run.
type RunStatus string

const (
	StatusPending   RunStatus = "pending"
	StatusRunning   RunStatus = "running"
	StatusSucceeded RunStatus = "succeeded"
	StatusFailed    RunStatus = "failed"
	StatusCancelled RunStatus = "cancelled"
)

var validTransitions = map[RunStatus][]RunStatus{
	StatusPending:   {StatusRunning, StatusCancelled},
	StatusRunning:   {StatusSucceeded, StatusFailed, StatusCancelled},
	StatusSucceeded: {},
	StatusFailed:    {},
	StatusCancelled: {},
}

// CanTransition reports whether from -> to is allowed.
func CanTransition(from, to RunStatus) bool {
	for _, allowed := range validTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// Transition applies a status change or returns error.
func Transition(current, next RunStatus) (RunStatus, error) {
	if !CanTransition(current, next) {
		return current, fmt.Errorf("invalid transition %s -> %s", current, next)
	}
	return next, nil
}
