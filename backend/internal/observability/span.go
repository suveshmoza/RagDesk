package observability

import (
	"context"
	"errors"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/suveshmoza/ragdesk/backend"

type resultLabelFunc func(error) string

var resultLabeler atomic.Value

func init() {
	resultLabeler.Store(resultLabelFunc(defaultResultLabel))
}

// SetResultLabeler installs the function End and provider metrics use to turn
// an error into a bounded label. A nil function restores the default, which
// reports context.Canceled as "cancelled" and every other error as "error".
func SetResultLabeler(fn func(error) string) {
	if fn == nil {
		resultLabeler.Store(resultLabelFunc(defaultResultLabel))
		return
	}
	resultLabeler.Store(resultLabelFunc(fn))
}

func labelResult(err error) string {
	fn, _ := resultLabeler.Load().(resultLabelFunc)
	if fn == nil {
		return defaultResultLabel(err)
	}
	label := fn(err)
	if label == "" {
		return defaultResultLabel(err)
	}
	return label
}

func defaultResultLabel(err error) string {
	if err == nil {
		return "ok"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	return "error"
}

// Start begins a span with sensitive attributes removed.
func Start(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	if ctx == nil {
		ctx = context.Background()
	}
	return otel.Tracer(tracerName).Start(ctx, name, trace.WithAttributes(filterAttrs(attrs)...))
}

// End marks a non-cancel failure with a low-cardinality status and ends the span.
// The status description is a result label, never the error text. Export replaces
// that description with a fixed word so provider and database errors cannot leak.
func End(span trace.Span, err error) {
	if span == nil {
		return
	}
	if err != nil {
		if label := labelResult(err); label != "cancelled" {
			span.SetStatus(codes.Error, label)
		}
	}
	span.End()
}
