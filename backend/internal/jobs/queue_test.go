package jobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs/jobstest"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestEnqueueIndexStoresTraceparent(t *testing.T) {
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

	ctx, span := observability.Start(context.Background(), "http.request")
	defer span.End()

	repo := jobstest.NewRepository()
	svc := jobs.NewService(repo)
	org, doc := uuid.New(), uuid.New()
	id, err := svc.EnqueueIndex(ctx, org, doc)
	if err != nil {
		t.Fatal(err)
	}
	job, err := repo.LatestByDocument(context.Background(), org, doc)
	if err != nil {
		t.Fatal(err)
	}
	if job.ID != id || job.Traceparent == "" {
		t.Fatalf("job=%#v", job)
	}
	want := observability.InjectTraceparent(ctx)
	if job.Traceparent != want {
		t.Fatalf("traceparent=%q want %q", job.Traceparent, want)
	}
}

func TestEnqueueIndexWithoutSpanLeavesTraceparentEmpty(t *testing.T) {
	repo := jobstest.NewRepository()
	svc := jobs.NewService(repo)
	org, doc := uuid.New(), uuid.New()
	if _, err := svc.EnqueueIndex(context.Background(), org, doc); err != nil {
		t.Fatal(err)
	}
	job, err := repo.LatestByDocument(context.Background(), org, doc)
	if err != nil {
		t.Fatal(err)
	}
	if job.Traceparent != "" {
		t.Fatalf("expected empty traceparent, got %q", job.Traceparent)
	}
}
