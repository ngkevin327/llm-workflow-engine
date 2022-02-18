package workflow

import (
	"strconv"
	"time"

	"go.temporal.io/sdk/workflow"

	"github.com/orchestrator/workflow/internal/domain"
)

func scheduleDelay(ctx workflow.Context, n domain.Node) error {
	d := delayDuration(n)
	if d < time.Minute {
		deadline := workflow.Now(ctx).Add(d)
		wait := deadline.Sub(workflow.Now(ctx))
		if wait < 0 {
			wait = 0
		}
		return workflow.NewTimer(ctx, wait).Get(ctx, nil)
	}
	return workflow.NewTimer(ctx, d).Get(ctx, nil)
}

func delayDuration(n domain.Node) time.Duration {
	if raw := n.Config["duration"]; raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			return d
		}
	}
	if sec, err := strconv.Atoi(n.Config["seconds"]); err == nil && sec > 0 {
		return time.Duration(sec) * time.Second
	}
	return time.Minute
}
