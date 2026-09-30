package observability

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func TestTraceparentRoundTrip(t *testing.T) {
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prevTP := otel.GetTracerProvider()
	prevProp := otel.GetTextMapPropagator()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetTextMapPropagator(prevProp)
		_ = tp.Shutdown(context.Background())
	})

	ctx, span := Start(context.Background(), "enqueue")
	header := InjectTraceparent(ctx)
	parent := span.SpanContext()
	span.End()
	if header == "" {
		t.Fatal("expected traceparent")
	}

	continued := ExtractTraceparent(context.Background(), header)
	_, child := Start(continued, "ingest.job")
	defer child.End()
	if child.SpanContext().TraceID() != parent.TraceID() {
		t.Fatalf("trace id %s, want %s", child.SpanContext().TraceID(), parent.TraceID())
	}
	if !child.SpanContext().IsValid() {
		t.Fatal("child span invalid")
	}
}

func TestExtractEmptyTraceparentStartsFresh(t *testing.T) {
	ctx := ExtractTraceparent(context.Background(), "")
	if trace.SpanFromContext(ctx).SpanContext().IsValid() {
		t.Fatal("empty traceparent should not invent a span")
	}
}
