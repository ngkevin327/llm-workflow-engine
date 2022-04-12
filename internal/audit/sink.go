package audit

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/orchestrator/workflow/internal/storage/postgres"
)

// Event is a compliance-retained audit record.
type Event struct {
	TenantID  string          `json:"tenant_id"`
	RunID     string          `json:"run_id"`
	Action    string          `json:"action"`
	Detail    json.RawMessage `json:"detail,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}

// Sink retains audit events for compliance retention windows.
type Sink struct {
	mu        sync.Mutex
	retention time.Duration
	events    []Event
	pg        *postgres.RunEventPublisher
}

// NewSink creates an audit log sink with retention policy.
func NewSink(pg *postgres.RunEventPublisher, retention time.Duration) *Sink {
	if retention == 0 {
		retention = 90 * 24 * time.Hour
	}
	return &Sink{retention: retention, pg: pg}
}

// Record appends an audit event and mirrors to run_events when configured.
func (s *Sink) Record(ctx context.Context, ev Event) error {
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	s.mu.Lock()
	s.events = append(s.events, ev)
	s.mu.Unlock()
	if s.pg == nil {
		return nil
	}
	payload, _ := json.Marshal(ev)
	return s.pg.Enqueue(ctx, postgres.RunEvent{
		RunID: ev.RunID, WorkflowID: ev.TenantID,
		EventType: "audit:" + ev.Action, Payload: payload,
	})
}

// Prune removes events older than retention.
func (s *Sink) Prune() int {
	cutoff := time.Now().Add(-s.retention)
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	kept := s.events[:0]
	for _, ev := range s.events {
		if ev.Timestamp.Before(cutoff) {
			n++
			continue
		}
		kept = append(kept, ev)
	}
	s.events = kept
	return n
}
