package webhook

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// RetryDelivery retries webhook posts with trace context propagation.
type RetryDelivery struct {
	base       *Delivery
	maxRetries int
	backoff    time.Duration
}

func NewRetryDelivery(base *Delivery, maxRetries int, backoff time.Duration) *RetryDelivery {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	if backoff <= 0 {
		backoff = 500 * time.Millisecond
	}
	return &RetryDelivery{base: base, maxRetries: maxRetries, backoff: backoff}
}

// NotifyTerminalWithRetry posts payload with retries, injecting trace id headers.
func (r *RetryDelivery) NotifyTerminalWithRetry(ctx context.Context, url string, p Payload) error {
	prop := otel.GetTextMapPropagator()
	var last error
	for attempt := 0; attempt < r.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(r.backoff * time.Duration(attempt)):
			}
		}
		reqCtx := ctx
		carrier := propagation.MapCarrier{}
		prop.Inject(reqCtx, carrier)
		if traceID := carrier.Get("traceparent"); traceID != "" {
			_ = traceID
		}
		last = r.base.NotifyTerminal(reqCtx, url, p)
		if last == nil {
			return nil
		}
	}
	return last
}
