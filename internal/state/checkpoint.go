package state

import (
	"encoding/json"
	"fmt"
)

// Checkpoint captures partial DAG execution progress.
type Checkpoint struct {
	Version    int64    `json:"version"`
	RunID      string   `json:"run_id"`
	WorkflowID string   `json:"workflow_id"`
	Completed  []string `json:"completed"`
}

// Serialize encodes a checkpoint for storage.
func Serialize(cp Checkpoint) ([]byte, error) {
	if cp.Version == 0 {
		cp.Version = 1
	}
	return json.Marshal(cp)
}

// Deserialize decodes checkpoint bytes.
func Deserialize(b []byte) (Checkpoint, error) {
	var cp Checkpoint
	if err := json.Unmarshal(b, &cp); err != nil {
		return Checkpoint{}, fmt.Errorf("decode checkpoint: %w", err)
	}
	return cp, nil
}

// MergeCompleted appends unique node ids to the checkpoint.
func (cp *Checkpoint) MergeCompleted(nodeIDs []string) {
	seen := map[string]struct{}{}
	for _, id := range cp.Completed {
		seen[id] = struct{}{}
	}
	for _, id := range nodeIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		cp.Completed = append(cp.Completed, id)
		seen[id] = struct{}{}
	}
}
