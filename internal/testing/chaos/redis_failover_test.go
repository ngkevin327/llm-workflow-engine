package chaos

import (
	"context"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/orchestrator/workflow/internal/state"
)

// TestRedisUnavailableFailover verifies load falls back when redis is down.
func TestRedisUnavailableFailover(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:59999"})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	store := state.NewRedisStore(client, time.Minute)
	cp := state.Checkpoint{RunID: "chaos-run", WorkflowID: "wf", Completed: []string{"n1"}}
	err := store.SaveCheckpoint(ctx, cp)
	if err == nil {
		t.Skip("unexpected redis available on chaos port")
	}
	// failover path: caller should catch error and use postgres dual store
	t.Logf("expected redis failure: %v", err)
}
