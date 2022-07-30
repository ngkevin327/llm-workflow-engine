package llm

import (
	"encoding/json"
	"fmt"
	"io"
)

const maxJSONDecodeBytes = 1 << 20 // 1 MiB cap for LLM structured outputs

// DecodeJSONLimited unmarshals JSON from r with a hard size cap to avoid OOM on huge payloads.
func DecodeJSONLimited(r io.Reader, v interface{}) error {
	lim := io.LimitReader(r, maxJSONDecodeBytes+1)
	raw, err := io.ReadAll(lim)
	if err != nil {
		return fmt.Errorf("read llm json: %w", err)
	}
	if len(raw) > maxJSONDecodeBytes {
		return fmt.Errorf("llm json exceeds %d bytes", maxJSONDecodeBytes)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("decode llm json: %w", err)
	}
	return nil
}
