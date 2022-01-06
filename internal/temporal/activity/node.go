package activity

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
)

// NodeActivities executes individual DAG nodes.
type NodeActivities struct {
	Tool *ToolActivities
	LLM  *LLMActivities
}

func RegisterAll(w interface{ RegisterActivity(interface{}) }) {
	a := &NodeActivities{Tool: NewToolActivities(), LLM: NewLLMActivities()}
	w.RegisterActivity(a.ExecuteNode)
}

// ExecuteNode dispatches to type-specific executors.
func (a *NodeActivities) ExecuteNode(ctx context.Context, n domain.Node) (string, error) {
	logger := activity.GetLogger(ctx)
	key := IdempotencyKey(ctx, n.ID)
	logger.Info("execute node", "id", n.ID, "type", n.Type, "idempotency_key", key)
	switch n.Type {
	case domain.NodeTypeTool:
		return a.Tool.Run(ctx, n)
	case domain.NodeTypeLLM:
		return a.LLM.Run(ctx, n)
	case domain.NodeTypeDelay:
		return "delayed", nil
	default:
		return "", fmt.Errorf("unsupported node type %s", n.Type)
	}
}
