package observability

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// redactingExporter drops forbidden attributes before they leave the process.
type redactingExporter struct {
	inner sdktrace.SpanExporter
}

func (e redactingExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	out := make([]sdktrace.ReadOnlySpan, len(spans))
	for i, sp := range spans {
		out[i] = filteringSpan{ReadOnlySpan: sp}
	}
	return e.inner.ExportSpans(ctx, out)
}

func (e redactingExporter) Shutdown(ctx context.Context) error {
	if e.inner == nil {
		return nil
	}
	return e.inner.Shutdown(ctx)
}

type filteringSpan struct {
	sdktrace.ReadOnlySpan
}

func (s filteringSpan) Name() string {
	return scrubString(s.ReadOnlySpan.Name())
}

func (s filteringSpan) Attributes() []attribute.KeyValue {
	return filterAttrs(s.ReadOnlySpan.Attributes())
}

func (s filteringSpan) Events() []sdktrace.Event {
	evs := s.ReadOnlySpan.Events()
	if len(evs) == 0 {
		return evs
	}
	out := make([]sdktrace.Event, len(evs))
	for i, ev := range evs {
		ev.Name = scrubString(ev.Name)
		// filterAttrs drops exception.message and exception.stacktrace.
		ev.Attributes = filterAttrs(ev.Attributes)
		out[i] = ev
	}
	return out
}

func (s filteringSpan) Status() sdktrace.Status {
	st := s.ReadOnlySpan.Status()
	if st.Code == codes.Error {
		st.Description = "error"
		return st
	}
	st.Description = ""
	return st
}

func filterAttrs(in []attribute.KeyValue) []attribute.KeyValue {
	if len(in) == 0 {
		return in
	}
	out := make([]attribute.KeyValue, 0, len(in))
	for _, kv := range in {
		if sensitiveKey(string(kv.Key)) {
			continue
		}
		if kv.Value.Type() == attribute.STRING {
			kv.Value = attribute.StringValue(scrubString(kv.Value.AsString()))
		}
		out = append(out, kv)
	}
	return out
}
