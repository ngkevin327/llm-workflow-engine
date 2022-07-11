package logging

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// JSONEncoder writes single-line JSON logs for Loki ingestion.
type JSONEncoder struct {
	out io.Writer
	mu  sync.Mutex
}

func NewJSONEncoder() *JSONEncoder {
	return &JSONEncoder{out: os.Stdout}
}

type logRecord struct {
	Timestamp     string `json:"timestamp"`
	Level         string `json:"level"`
	CorrelationID string `json:"correlation_id,omitempty"`
	WorkflowID    string `json:"workflow_id,omitempty"`
	TenantID      string `json:"tenant_id,omitempty"`
	Message       string `json:"message"`
	Error         string `json:"error,omitempty"`
}

func (e *JSONEncoder) write(level, corr, wf, tenant, msg, errStr string) {
	rec := logRecord{
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
		Level:         level,
		CorrelationID: corr,
		WorkflowID:    wf,
		TenantID:      tenant,
		Message:       RedactPII(msg),
		Error:         errStr,
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	_ = json.NewEncoder(e.out).Encode(rec)
}

func (e *JSONEncoder) Info(corr, wf, tenant, msg string) {
	e.write("info", corr, wf, tenant, msg, "")
}

func (e *JSONEncoder) Error(corr, wf, tenant, msg, errStr string) {
	e.write("error", corr, wf, tenant, msg, errStr)
}
