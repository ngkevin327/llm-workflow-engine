package state

import (
	"encoding/json"
	"fmt"
	"sync"
)

// Checkpoint captures partial DAG execution progress.
type Checkpoint struct {
	Version    int64    `json:"version"`
	Format     int      `json:"format,omitempty"`
	RunID      string   `json:"run_id"`
	WorkflowID string   `json:"workflow_id"`
	Completed  []string `json:"completed"`
	Compressed bool     `json:"-"`
	mu         sync.Mutex `json:"-"`
}

// BumpVersion increments version under mutex for concurrent writers.
func (cp *Checkpoint) BumpVersion() int64 {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	cp.Version++
	return cp.Version
}

// Serialize encodes a checkpoint for storage.
func Serialize(cp *Checkpoint) ([]byte, error) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.Version == 0 {
		cp.Version = 1
	}
	if cp.Format == 0 {
		cp.Format = 1
	}
	raw, err := json.Marshal(cp)
	if err != nil {
		return nil, err
	}
	out, compressed, err := MaybeCompress(raw)
	if err != nil {
		return nil, err
	}
	cp.Compressed = compressed
	return out, nil
}

// Deserialize decodes checkpoint bytes.
func Deserialize(b []byte) (Checkpoint, error) {
	raw, err := MaybeDecompress(b, true)
	if err != nil {
		raw = b
	}
	var cp Checkpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		return Checkpoint{}, fmt.Errorf("decode checkpoint: %w", err)
	}
	return cp, nil
}

// MergeCompleted appends unique node ids to the checkpoint.
func (cp *Checkpoint) MergeCompleted(nodeIDs []string) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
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
