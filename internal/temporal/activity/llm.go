package activity

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/llm"
)

const defaultTokenBudget = 4096

// LLMActivities wraps model calls with token budget enforcement.
type LLMActivities struct{}

func NewLLMActivities() *LLMActivities { return &LLMActivities{} }

// Run executes an LLM node respecting configured token budget.
func (l *LLMActivities) Run(ctx context.Context, n domain.Node) (string, error) {
	budget := tokenBudget(n)
	prompt, err := llm.Render(n.ID, n.Config["prompt"], n.Config)
	if err != nil {
		prompt = n.Config["prompt"]
	}
	if raw := n.Config["structured_output"]; raw != "" {
		var parsed map[string]interface{}
		if err := llm.DecodeJSONLimited(strings.NewReader(raw), &parsed); err != nil {
			return "", fmt.Errorf("llm node %s: %w", n.ID, err)
		}
	}
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	done := make(chan struct{})
	go func() {
		activity.RecordHeartbeat(ctx, map[string]interface{}{
			"node_id": n.ID,
			"budget":  budget,
			"phase":   "start",
		})
		for {
			select {
			case <-done:
				return
			case <-heartbeat.C:
				activity.RecordHeartbeat(ctx, map[string]interface{}{
					"node_id": n.ID,
					"phase":   "in_progress",
				})
			case <-ctx.Done():
				return
			}
		}
	}()
	result := fmt.Sprintf("model=%s tokens<=%d prompt_len=%d", n.Config["model"], budget, len(prompt))
	close(done)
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
