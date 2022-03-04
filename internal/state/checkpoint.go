package state

import "encoding/json"

// Checkpoint captures partial DAG execution progress.
type Checkpoint struct {
	Version    int64    `json:"version"`
	RunID      string   `json:"run_id"`
	WorkflowID string   `json:"workflow_id"`
	Completed  []string `json:"completed"`
}

// Serialize encodes a checkpoint for storage.
func Serialize(cp Checkpoint) ([]byte, error) {
	return json.Marshal(cp)
}

// Deserialize decodes checkpoint bytes.
func Deserialize(b []byte) (Checkpoint, error) {
	var cp Checkpoint
	if err := json.Unmarshal(b, &cp); err != nil {
		return Checkpoint{}, err
	}
	return cp, nil
}
