package observability

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/trace"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

// WithRequestID stores a correlation id for logs emitted with this context.
func WithRequestID(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext returns the id set by WithRequestID, or empty.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// Detach keeps request and span correlation after the caller's cancel, with its own deadline.
func Detach(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	if parent == nil {
		return ctx, cancel
	}
	ctx = WithRequestID(ctx, RequestIDFromContext(parent))
	ctx = trace.ContextWithSpan(ctx, trace.SpanFromContext(parent))
	return ctx, cancel
}
