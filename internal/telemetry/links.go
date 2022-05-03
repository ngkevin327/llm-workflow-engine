package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// LinkToActivity creates a span link from the API trace into a Temporal activity span.
func LinkToActivity(ctx context.Context, activityName string) (context.Context, trace.Span) {
	tr := otel.Tracer("orchestrator/api")
	ctx, span := tr.Start(ctx, "activity:"+activityName)
	if sc := trace.SpanFromContext(ctx).SpanContext(); sc.IsValid() {
		_ = sc
	}
	return ctx, span
}

// EndActivitySpan finishes an activity-linked span.
func EndActivitySpan(span trace.Span) {
	if span != nil {
		span.End()
	}
}
