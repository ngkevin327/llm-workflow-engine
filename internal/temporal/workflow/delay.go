package workflow

import (
	"strconv"
	"time"

	"go.temporal.io/sdk/workflow"

	"github.com/orchestrator/workflow/internal/domain"
)

func scheduleDelay(ctx workflow.Context, n domain.Node) error {
	return workflow.NewTimer(ctx, delayDuration(n)).Get(ctx, nil)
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
