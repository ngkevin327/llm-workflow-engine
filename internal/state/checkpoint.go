package state

import (
	"bytes"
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
		cp.Format = 2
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

// Deserialize decodes checkpoint bytes, supporting legacy and v2 formats.
func Deserialize(b []byte) (Checkpoint, error) {
	raw := b
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		dec, err := MaybeDecompress(b, true)
		if err == nil {
			raw = dec
		}
	}
	var cp Checkpoint
	if err := json.Unmarshal(raw, &cp); err != nil {
		// legacy format without format field
		var legacy struct {
			Version    int64    `json:"version"`
			RunID      string   `json:"run_id"`
			WorkflowID string   `json:"workflow_id"`
			Completed  []string `json:"completed"`
		}
		if err2 := json.Unmarshal(raw, &legacy); err2 != nil {
			return Checkpoint{}, fmt.Errorf("decode checkpoint: %w", err)
		}
		cp = Checkpoint{
			Version: legacy.Version, RunID: legacy.RunID,
			WorkflowID: legacy.WorkflowID, Completed: legacy.Completed, Format: 1,
		}
		return cp, nil
	}
	if cp.Format == 0 {
		cp.Format = 1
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

func isGzip(b []byte) bool {
	return len(b) >= 2 && bytes.HasPrefix(b, []byte{0x1f, 0x8b})
}
