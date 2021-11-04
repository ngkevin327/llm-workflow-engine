package runner

import (
	"context"
	"fmt"
)

// Runner executes individual DAG nodes.
type Runner struct{}

func New() *Runner { return &Runner{} }

// RunStage executes all node ids in a stage sequentially.
func (r *Runner) RunStage(ctx context.Context, nodeIDs []string) error {
	for _, id := range nodeIDs {
		if err := r.runNode(ctx, id); err != nil {
			return fmt.Errorf("node %s: %w", id, err)
		}
	}
	return nil
}

func (r *Runner) runNode(ctx context.Context, id string) error {
	_ = ctx
	_ = id
	return nil
}
