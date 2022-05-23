package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// TerminalState is a workflow completion status.
type TerminalState string

const (
	StateSucceeded TerminalState = "succeeded"
	StateFailed    TerminalState = "failed"
	StateCanceled  TerminalState = "canceled"
)

// Payload is sent to subscriber webhooks on terminal transitions.
type Payload struct {
	RunID      string        `json:"run_id"`
	WorkflowID string        `json:"workflow_id"`
	State      TerminalState `json:"state"`
	FinishedAt time.Time     `json:"finished_at"`
}

// Delivery dispatches webhook notifications.
type Delivery struct {
	client  *http.Client
	timeout time.Duration
}

func NewDelivery() *Delivery {
	return &Delivery{
		client:  &http.Client{Timeout: 10 * time.Second},
		timeout: 10 * time.Second,
	}
}

// NotifyTerminal posts payload to the subscriber URL when a run reaches a terminal state.
func (d *Delivery) NotifyTerminal(ctx context.Context, url string, p Payload) error {
	if p.FinishedAt.IsZero() {
		p.FinishedAt = time.Now().UTC()
	}
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if prop := otel.GetTextMapPropagator(); prop != nil {
		prop.Inject(ctx, propagation.HeaderCarrier(req.Header))
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}
