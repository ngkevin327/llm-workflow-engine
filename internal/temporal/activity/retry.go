package activity

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/orchestrator/workflow/internal/domain"
)

// RetryPolicyFor returns Temporal retry policy tuned per node type.
func RetryPolicyFor(t domain.NodeType) *temporal.RetryPolicy {
	switch t {
	case domain.NodeTypeLLM:
		return &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    5,
		}
	case domain.NodeTypeTool:
		base := 500 * time.Millisecond
		return &temporal.RetryPolicy{
			InitialInterval:    jitterDuration(base, 0.25),
			BackoffCoefficient: 2.0,
			MaximumInterval:    jitterDuration(30*time.Second, 0.15),
			MaximumAttempts:    8,
		}
	case domain.NodeTypeDelay:
		return &temporal.RetryPolicy{MaximumAttempts: 1}
	default:
		return &temporal.RetryPolicy{MaximumAttempts: 3}
	}
}

// WithNodeRetry wraps activity options with per-type retry policy.
func WithNodeRetry(ctx workflow.Context, t domain.NodeType) workflow.Context {
	opts := workflow.ActivityOptions{
		StartToCloseTimeout:    StartToCloseFor(t),
		ScheduleToCloseTimeout: ScheduleToCloseFor(t),
		RetryPolicy:            RetryPolicyFor(t),
	}
	return workflow.WithActivityOptions(ctx, opts)
}
