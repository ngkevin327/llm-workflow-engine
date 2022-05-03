package activity

import (
	"context"

	"github.com/orchestrator/workflow/internal/telemetry"
)

// WithActivityTrace links API trace context into activity execution.
func WithActivityTrace(ctx context.Context, name string) (context.Context, func()) {
	ctx, span := telemetry.LinkToActivity(ctx, name)
	return ctx, func() { telemetry.EndActivitySpan(span) }
}
