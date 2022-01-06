package activity

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/activity"
)

// IdempotencyKey derives a stable key from workflow run and node id.
func IdempotencyKey(ctx context.Context, nodeID string) string {
	info := activity.GetInfo(ctx)
	return fmt.Sprintf("%s:%s:%s", info.WorkflowExecution.RunID, info.ActivityID, nodeID)
}
