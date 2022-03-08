package state

import (
	"context"
	"time"
)

// EvictCompleted removes checkpoint data for finished runs past max age.
func EvictCompleted(ctx context.Context, store Store, runID string, completedAt time.Time, maxAge time.Duration) error {
	if maxAge <= 0 {
		maxAge = time.Hour
	}
	if time.Since(completedAt) < maxAge {
		return nil
	}
	return store.DeleteCheckpoint(ctx, runID)
}

// EvictCompletedRuns applies eviction across multiple run ids.
func EvictCompletedRuns(ctx context.Context, store Store, runs map[string]time.Time, maxAge time.Duration) error {
	for runID, doneAt := range runs {
		if err := EvictCompleted(ctx, store, runID, doneAt, maxAge); err != nil {
			return err
		}
	}
	return nil
}
