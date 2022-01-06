package activity

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
)

const defaultTokenBudget = 4096

// LLMActivities wraps model calls with token budget enforcement.
type LLMActivities struct{}

func NewLLMActivities() *LLMActivities { return &LLMActivities{} }

// Run executes an LLM node respecting configured token budget.
func (l *LLMActivities) Run(ctx context.Context, n domain.Node) (string, error) {
	budget := tokenBudget(n)
	activity.RecordHeartbeat(ctx, map[string]interface{}{
		"node_id": n.ID,
		"budget":  budget,
		"phase":   "start",
	})
	// simulated completion proportional to budget cap
	result := fmt.Sprintf("model=%s tokens<=%d", n.Config["model"], budget)
	activity.RecordHeartbeat(ctx, map[string]interface{}{
		"node_id": n.ID,
		"phase":   "complete",
	})
	return result, nil
}

func tokenBudget(n domain.Node) int {
	if raw := n.Config["max_tokens"]; raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			return v
		}
	}
	return defaultTokenBudget
}
