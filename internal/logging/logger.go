package logging

import (
	"context"
	"log"
	"os"

	"github.com/google/uuid"
)

type ctxKey string

const (
	correlationKey ctxKey = "correlation_id"
	workflowKey   ctxKey = "workflow_id"
	tenantKey     ctxKey = "tenant_id"
)

// Logger writes structured logs with correlation, workflow, and tenant fields.
type Logger struct {
	base *log.Logger
}

func New() *Logger {
	return &Logger{base: log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)}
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
	msg = RedactPII(msg)
	l.base.Printf("level=info correlation_id=%s workflow_id=%s tenant_id=%s msg=%s",
		CorrelationID(ctx), WorkflowID(ctx), TenantID(ctx), msg)
}

func (l *Logger) Error(ctx context.Context, msg string, err error) {
	l.base.Printf("level=error correlation_id=%s workflow_id=%s tenant_id=%s msg=%s err=%v",
		CorrelationID(ctx), WorkflowID(ctx), TenantID(ctx), msg, err)
}
