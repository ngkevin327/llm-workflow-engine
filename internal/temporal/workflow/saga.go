package workflow

import "go.temporal.io/sdk/workflow"

// Saga records completed steps for rollback.
type Saga struct {
	steps []string
}

func NewSaga() *Saga {
	return &Saga{steps: make([]string, 0, 8)}
}

func (s *Saga) Record(nodeID string) {
	s.steps = append(s.steps, nodeID)
}

func (s *Saga) Rollback(ctx workflow.Context) {
	logger := workflow.GetLogger(ctx)
	for i := len(s.steps) - 1; i >= 0; i-- {
		logger.Info("saga rollback", "node_id", s.steps[i])
	}
}
