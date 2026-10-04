package observability

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	Level       string
	Environment string
}

// redactHandler is a slog.Handler that redacts sensitive information from the logs.
type redactHandler struct {
	next slog.Handler
}

// NewLogger creates a new logger with the given configuration.
func NewLogger(cfg Config) *slog.Logger {
	return newLogger(os.Stdout, cfg)
}

// intenal function used by NewLogger to create a new logger.
func newLogger(w io.Writer, cfg Config) *slog.Logger {
	// get the log level
	level := parseLevel(cfg.Level)

	// create slog.HandlerOptions
	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: cfg.Environment == "production",
	}

	var handler slog.Handler
	if cfg.Environment == "production" {
		handler = slog.NewJSONHandler(w, opts)
	} else {
		handler = slog.NewTextHandler(w, opts)
	}

	// create a new logger with the given handler
	return slog.New(&redactHandler{next: handler})
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Enabled checks if the logger is enabled for the given level.
func (h *redactHandler) Enabled(
	ctx context.Context,
	level slog.Level,
) bool {
	return h.next.Enabled(ctx, level)
}

// Handle logs the given record.
func (h *redactHandler) Handle(
	ctx context.Context,
	r slog.Record,
) error {
	// create a new record with the given time, level, message, and program counter
	nr := slog.NewRecord(
		r.Time,
		r.Level,
		scrubString(r.Message),
		r.PC,
	)

	// check if the record has a request id, trace id, or span id
	hasRequestID := false
	hasTraceID := false
	hasSpanID := false

	// iterate over the attributes of the record
	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "request_id":
			hasRequestID = true
		case "trace_id":
			hasTraceID = true
		case "span_id":
			hasSpanID = true
		}

		nr.AddAttrs(scrubAttr(a))
		return true
	})

	// if the record does not have a request id, add the request id from the context
	if !hasRequestID {
		if id := RequestIDFromContext(ctx); id != "" {
			nr.AddAttrs(slog.String("request_id", id))
		}
	}

	// get the span context from the context
	sc := trace.SpanContextFromContext(ctx)

	// if the span context is valid, add the trace id and span id to the record
	if sc.IsValid() {
		if !hasTraceID {
			nr.AddAttrs(slog.String(
				"trace_id",
				sc.TraceID().String(),
			))
		}

		if !hasSpanID {
			nr.AddAttrs(slog.String(
				"span_id",
				sc.SpanID().String(),
			))
		}
	}

	return h.next.Handle(ctx, nr)
}

// WithAttrs creates a new handler with the given attributes.
func (h *redactHandler) WithAttrs(
	attrs []slog.Attr,
) slog.Handler {
	cleaned := make([]slog.Attr, len(attrs))

	for i, attr := range attrs {
		cleaned[i] = scrubAttr(attr)
	}

	return &redactHandler{
		next: h.next.WithAttrs(cleaned),
	}
}

// WithGroup creates a new handler with the given group name.
func (h *redactHandler) WithGroup(
	name string,
) slog.Handler {
	return &redactHandler{
		next: h.next.WithGroup(name),
	}
}
