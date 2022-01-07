package workflow

import (
	"go.temporal.io/sdk/workflow"
)

const cancelSignalName = "user_cancel"

// CancelSignalPayload is optional metadata from the API.
type CancelSignalPayload struct {
	Reason string `json:"reason"`
}

// waitForCancelOrDone returns when cancel signal received or parent ctx cancelled.
func waitForCancelOrDone(ctx workflow.Context) (bool, CancelSignalPayload) {
	cancelCh := workflow.GetSignalChannel(ctx, cancelSignalName)
	var payload CancelSignalPayload
	selector := workflow.NewSelector(ctx)
	cancelled := false
	selector.AddReceive(cancelCh, func(c workflow.ReceiveChannel, _ bool) {
		c.Receive(ctx, &payload)
		cancelled = true
	})
	selector.AddReceive(ctx.Done(), func(c workflow.ReceiveChannel, _ bool) {})
	selector.Select(ctx)
	return cancelled, payload
}

// WithCancelHandler registers signal handler and invokes fn until cancel.
func WithCancelHandler(ctx workflow.Context, fn func(workflow.Context) error) error {
	ctx, cancel := workflow.WithCancel(ctx)
	defer cancel()
	done := workflow.NewChannel(ctx)
	workflow.Go(ctx, func(ctx workflow.Context) {
		if ok, _ := waitForCancelOrDone(ctx); ok {
			cancel()
		}
		done.Send(ctx, true)
	})
	err := fn(ctx)
	_ = done.Receive(ctx, nil)
	return err
}
