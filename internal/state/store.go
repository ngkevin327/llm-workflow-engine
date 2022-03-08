package state

import "context"

// Store persists workflow execution checkpoints.
type Store interface {
	SaveCheckpoint(ctx context.Context, cp Checkpoint) error
	LoadCheckpoint(ctx context.Context, runID string) (Checkpoint, error)
	DeleteCheckpoint(ctx context.Context, runID string) error
}
