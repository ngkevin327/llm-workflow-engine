package logging

import (
	"context"
	"log"
	"os"

	"github.com/google/uuid"
)

type ctxKey string

const correlationKey ctxKey = "correlation_id"

// Logger writes structured logs with correlation id.
type Logger struct {
	base *log.Logger
}

func New() *Logger {
	return &Logger{base: log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)}
}

// WithCorrelation stores request id on context.
func WithCorrelation(ctx context.Context, id string) context.Context {
	if id == "" {
		id = uuid.NewString()
	}
	return context.WithValue(ctx, correlationKey, id)
}

func CorrelationID(ctx context.Context) string {
	if v, ok := ctx.Value(correlationKey).(string); ok {
		return v
	}
	return ""
}

func (l *Logger) Info(ctx context.Context, msg string) {
	l.base.Printf("level=info correlation_id=%s msg=%s", CorrelationID(ctx), msg)
}

func (l *Logger) Error(ctx context.Context, msg string, err error) {
	l.base.Printf("level=error correlation_id=%s msg=%s err=%v", CorrelationID(ctx), msg, err)
}
