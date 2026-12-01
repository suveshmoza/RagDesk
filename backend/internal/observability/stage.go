package observability

import (
	"context"
	"log/slog"
	"time"
)

// Stages configures the shared stage runner used by retrieval and ingestion.
type Stages struct {
	Prefix string // "retrieval" | "ingest"
	Log    *slog.Logger
	// Observe is optional; when set it receives duration after each stage.
	Observe func(ctx context.Context, name string, d time.Duration)
	// MetricsObserve is optional Prometheus hook (ingestion stages).
	MetricsObserve func(name string, d time.Duration)
}

// Run executes fn under a span named Prefix.name, records duration, and returns the result.
func Run[T any](ctx context.Context, s Stages, name string, fn func(context.Context) (T, error)) (T, error) {
	spanName := name
	if s.Prefix != "" {
		spanName = s.Prefix + "." + name
	}
	ctx, span := Start(ctx, spanName)
	start := time.Now()
	v, err := fn(ctx)
	elapsed := time.Since(start)
	End(span, err)
	if s.Observe != nil {
		s.Observe(ctx, name, elapsed)
	}
	if s.MetricsObserve != nil {
		s.MetricsObserve(name, elapsed)
	}
	return v, err
}

// RunVoid is Run for stages that only return an error.
func RunVoid(ctx context.Context, s Stages, name string, fn func(context.Context) error) error {
	_, err := Run(ctx, s, name, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}
