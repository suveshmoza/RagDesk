package observability

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestRedactingLoggerDropsSentinels(t *testing.T) {
	var buf bytes.Buffer
	log := newLogger(&buf, "debug")
	log.Info("hello",
		"question", "SECRET_QUESTION_TEXT_XYZ",
		"authorization", "Bearer SECRET_TOKEN_XYZ",
		"note", "postgres://user:SECRET_DSN_XYZ@localhost/db",
		"api_key", "sk-SECRETKEYXYZ12345678",
		"provider", "ollama",
	)
	logged := buf.String()
	for _, secret := range []string{
		"SECRET_QUESTION_TEXT_XYZ",
		"SECRET_TOKEN_XYZ",
		"SECRET_DSN_XYZ",
		"sk-SECRETKEYXYZ12345678",
		"postgres://",
	} {
		if strings.Contains(logged, secret) {
			t.Fatalf("log leaked %q: %s", secret, logged)
		}
	}
	if !strings.Contains(logged, redacted) {
		t.Fatalf("expected redacted marker: %s", logged)
	}
	if !strings.Contains(logged, `"provider":"ollama"`) {
		t.Fatalf("expected provider to remain: %s", logged)
	}
}

func TestSpanExportStripsSensitiveAttributes(t *testing.T) {
	exp := &captureExporter{}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSyncer(redactingExporter{inner: exp}),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(context.Background())
	})

	_, span := Start(context.Background(), "probe",
		attribute.String("question", "SECRET_QUESTION_TEXT_XYZ"),
		attribute.String("provider", "ollama"),
	)
	span.SetAttributes(
		attribute.String("answer", "SECRET_ANSWER_XYZ"),
		attribute.String("note", "sk-SECRETKEYXYZ12345678"),
		attribute.String("http.url", "https://user:SECRETURLXYZ@example.com/db"),
		attribute.String("url.full", "https://example.com/?q=SECRETQUERYXYZ"),
		attribute.String("url.query", "token=SECRETQUERYXYZ"),
	)
	span.SetStatus(codes.Error, "Key (email)=(alice@corp.com) already exists")
	span.RecordError(errors.New("Key (email)=(alice@corp.com) already exists"))
	span.End()

	if len(exp.spans) != 1 {
		t.Fatalf("exported %d spans", len(exp.spans))
	}
	exported := exp.spans[0]
	blob := attributesBlob(exported.Attributes())
	for _, secret := range []string{
		"SECRET_QUESTION_TEXT_XYZ",
		"SECRET_ANSWER_XYZ",
		"sk-SECRETKEYXYZ12345678",
		"SECRETURLXYZ",
		"SECRETQUERYXYZ",
		"alice@corp.com",
		"http.url",
		"url.full",
		"url.query",
	} {
		if strings.Contains(blob, secret) {
			t.Fatalf("span leaked %q: %s", secret, blob)
		}
	}
	if !strings.Contains(blob, "ollama") {
		t.Fatalf("expected provider attribute: %s", blob)
	}
	if got := exported.Status().Description; got != "error" {
		t.Fatalf("status description = %q, want error", got)
	}
	eventBlob := eventsBlob(exported.Events())
	for _, secret := range []string{"alice@corp.com", "exception.message", "exception.stacktrace"} {
		if strings.Contains(eventBlob, secret) {
			t.Fatalf("span event leaked %q: %s", secret, eventBlob)
		}
	}
}

func eventsBlob(events []sdktrace.Event) string {
	var b strings.Builder
	for _, ev := range events {
		b.WriteString(ev.Name)
		b.WriteString(":")
		b.WriteString(attributesBlob(ev.Attributes))
	}
	return b.String()
}

func attributesBlob(attrs []attribute.KeyValue) string {
	var b strings.Builder
	for _, kv := range attrs {
		b.WriteString(string(kv.Key))
		b.WriteString("=")
		b.WriteString(kv.Value.Emit())
		b.WriteString(";")
	}
	return b.String()
}

type captureExporter struct {
	spans []sdktrace.ReadOnlySpan
}

func (c *captureExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	c.spans = append(c.spans, spans...)
	return nil
}

func (c *captureExporter) Shutdown(context.Context) error { return nil }
