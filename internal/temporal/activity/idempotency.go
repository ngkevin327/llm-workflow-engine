package activity

import (
	"context"
	"fmt"
	"sync"

	"go.temporal.io/sdk/activity"
)

var attemptCache sync.Map

type attemptState struct {
	Attempt int
	Result  string
}

// IdempotencyKey derives a stable key from workflow run and node id.
func IdempotencyKey(ctx context.Context, nodeID string) string {
	info := activity.GetInfo(ctx)
	return fmt.Sprintf("%s:%s:%s", info.WorkflowExecution.RunID, info.ActivityID, nodeID)
}

// RememberAttempt records successful completion for this activity attempt.
func RememberAttempt(ctx context.Context, nodeID, result string) {
	key := IdempotencyKey(ctx, nodeID)
	info := activity.GetInfo(ctx)
	attemptCache.Store(key, attemptState{Attempt: int(info.Attempt), Result: result})
}

// CachedResult returns prior result when the same attempt retries after worker restart.
func CachedResult(ctx context.Context, nodeID string) (string, bool) {
	key := IdempotencyKey(ctx, nodeID)
	raw, ok := attemptCache.Load(key)
	if !ok {
		return "", false
	}
	st := raw.(attemptState)
	info := activity.GetInfo(ctx)
	if int(info.Attempt) != st.Attempt {
		return "", false
	}
	return st.Result, true
}
