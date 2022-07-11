package logging

import (
	"context"
	"os"

	"github.com/google/uuid"
)

type ctxKey string

const (
	correlationKey ctxKey = "correlation_id"
	workflowKey    ctxKey = "workflow_id"
	tenantKey      ctxKey = "tenant_id"
)

// Logger writes structured JSON logs with correlation, workflow, and tenant fields.
type Logger struct {
	enc *JSONEncoder
}

func New() *Logger {
	enc := NewJSONEncoder()
	if os.Getenv("LOG_FORMAT") == "text" {
		return &Logger{enc: enc}
	}
	return &Logger{enc: enc}
}

func WithCorrelation(ctx context.Context, id string) context.Context {
	if id == "" {
		id = uuid.NewString()
	}
	return context.WithValue(ctx, correlationKey, id)
}

func WithWorkflow(ctx context.Context, workflowID string) context.Context {
	return context.WithValue(ctx, workflowKey, workflowID)
}

func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey, tenantID)
}

func CorrelationID(ctx context.Context) string {
	if v, ok := ctx.Value(correlationKey).(string); ok {
		return v
	}
	return ""
}

func WorkflowID(ctx context.Context) string {
	if v, ok := ctx.Value(workflowKey).(string); ok {
		return v
	}
	return ""
}

func TenantID(ctx context.Context) string {
	if v, ok := ctx.Value(tenantKey).(string); ok {
		return v
	}
	return "default"
}

func (l *Logger) Info(ctx context.Context, msg string) {
	l.enc.Info(CorrelationID(ctx), WorkflowID(ctx), TenantID(ctx), msg)
}

func (l *Logger) Error(ctx context.Context, msg string, err error) {
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	l.enc.Error(CorrelationID(ctx), WorkflowID(ctx), TenantID(ctx), msg, errStr)
}
