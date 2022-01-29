package activity

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/metrics"
)

// NodeActivities executes individual DAG nodes.
type NodeActivities struct {
	Tool *ToolActivities
	LLM  *LLMActivities
}

// ExecuteNode dispatches to type-specific executors.
func (a *NodeActivities) ExecuteNode(ctx context.Context, n domain.Node) (string, error) {
	logger := activity.GetLogger(ctx)
	key := IdempotencyKey(ctx, n.ID)
	if cached, ok := CachedResult(ctx, n.ID); ok {
		logger.Info("idempotent replay", "id", n.ID, "idempotency_key", key)
		return cached, nil
	}
	logger.Info("execute node", "id", n.ID, "type", n.Type, "idempotency_key", key)
	var (
		out string
		err error
	)
	switch n.Type {
	case domain.NodeTypeTool:
		out, err = a.Tool.Run(ctx, n)
	case domain.NodeTypeLLM:
		out, err = a.LLM.Run(ctx, n)
	case domain.NodeTypeDelay:
		out, err = "delayed", nil
	default:
		err = fmt.Errorf("unsupported node type %s", n.Type)
	}
	if err != nil {
		if IsTerminal(err) {
			metrics.RecordActivityOutcome(string(n.Type), false)
			return "", fmt.Errorf("terminal: %w", err)
		}
		metrics.RecordActivityOutcome(string(n.Type), false)
		return "", err
	}
	RememberAttempt(ctx, n.ID, out)
	metrics.RecordActivityOutcome(string(n.Type), true)
	return out, nil
}
