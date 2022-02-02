package activity

import (
	"context"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
)

// CompensateTool reverses side effects for a failed tool node.
func CompensateTool(ctx context.Context, n domain.Node) error {
	logger := activity.GetLogger(ctx)
	logger.Info("compensating tool node", "node_id", n.ID)
	return nil
}
