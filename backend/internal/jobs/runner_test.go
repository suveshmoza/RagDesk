package jobs

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type memRepo struct {
	job       Job
	released  atomic.Int32
	failed    atomic.Int32
	completed atomic.Int32
}

func (m *memRepo) Enqueue(context.Context, uuid.UUID, uuid.UUID, Operation, *string) (Job, error) {
	return Job{}, errors.New("unused")
}
func (m *memRepo) Claim(context.Context, string, time.Time) (Job, error) {
	if m.job.ID == uuid.Nil {
		return Job{}, ErrJobNotFound
	}
	j := m.job
	m.job.ID = uuid.Nil
	return j, nil
}
func (m *memRepo) RenewLease(context.Context, uuid.UUID, string, time.Time) error { return nil }
func (m *memRepo) Complete(context.Context, uuid.UUID, string) error {
	m.completed.Add(1)
	return nil
}
func (m *memRepo) FailRetry(context.Context, uuid.UUID, string, time.Time, string) error {
	m.failed.Add(1)
	return nil
}
func (m *memRepo) DeadLetter(context.Context, uuid.UUID, string, string) error {
	m.failed.Add(1)
	return nil
}
func (m *memRepo) Release(context.Context, uuid.UUID, string) error {
	m.released.Add(1)
	return nil
}
func (m *memRepo) RecoverStale(context.Context) (int64, error) { return 0, nil }
func (m *memRepo) LatestByDocument(context.Context, uuid.UUID, uuid.UUID) (Job, error) {
	return Job{}, ErrJobNotFound
}
func (m *memRepo) CountActive(context.Context, uuid.UUID, uuid.UUID, Operation) (int64, error) {
	return 0, nil
}

type procFunc func(context.Context, Job, string) error

func (f procFunc) Process(ctx context.Context, job Job, workerID string) error {
	return f(ctx, job, workerID)
}

func TestRunnerReleasesOnLeaseLost(t *testing.T) {
	repo := &memRepo{job: Job{
		ID: uuid.New(), OrgID: uuid.New(), DocumentID: uuid.New(),
		Operation: OperationIndex, Status: StatusRunning, AttemptCount: 1, MaxAttempts: 3,
	}}
	svc := NewService(repo)
	ctx, cancel := context.WithCancel(context.Background())
	runner, err := NewRunner(RunnerConfig{
		Service:   svc,
		Processor: procFunc(func(context.Context, Job, string) error { return ErrLeaseLost }),
		WorkerID:  "w1",
		IdlePoll:  time.Millisecond,
		ClaimWait: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_ = runner.Run(ctx)
	if repo.released.Load() != 1 {
		t.Fatalf("released=%d want 1", repo.released.Load())
	}
	if repo.failed.Load() != 0 {
		t.Fatalf("failed=%d want 0", repo.failed.Load())
	}
}

func TestRunnerContinuesJobTrace(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSyncer(exporter),
	)
	prevTP := otel.GetTracerProvider()
	prevProp := otel.GetTextMapPropagator()
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetTextMapPropagator(prevProp)
		_ = tp.Shutdown(context.Background())
	})

	parentCtx, parent := observability.Start(context.Background(), "http.request")
	header := observability.InjectTraceparent(parentCtx)
	parentTraceID := parent.SpanContext().TraceID().String()
	parent.End()
	if header == "" {
		t.Fatal("expected parent traceparent")
	}

	repo := &memRepo{job: Job{
		ID: uuid.New(), OrgID: uuid.New(), DocumentID: uuid.New(),
		Operation: OperationIndex, Status: StatusRunning,
		AttemptCount: 1, MaxAttempts: 3, Traceparent: header,
	}}
	svc := NewService(repo)

	var seenTrace string
	runner, err := NewRunner(RunnerConfig{
		Service: svc,
		Processor: procFunc(func(ctx context.Context, _ Job, _ string) error {
			seenTrace = observability.InjectTraceparent(ctx)
			return nil
		}),
		WorkerID:  "w1",
		IdlePoll:  time.Millisecond,
		ClaimWait: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(40 * time.Millisecond)
		cancel()
	}()
	_ = runner.Run(ctx)

	if seenTrace == "" {
		t.Fatal("processor never saw a trace")
	}
	if !strings.Contains(seenTrace, parentTraceID) {
		t.Fatalf("processor traceparent=%q missing parent %s", seenTrace, parentTraceID)
	}
	var foundJobSpan bool
	for _, sp := range exporter.GetSpans() {
		if sp.Name == "ingest.job" {
			foundJobSpan = true
			if sp.SpanContext.TraceID().String() != parentTraceID {
				t.Fatalf("ingest.job trace=%s want %s", sp.SpanContext.TraceID(), parentTraceID)
			}
		}
	}
	if !foundJobSpan {
		t.Fatal("missing ingest.job span")
	}
}

func TestRunnerRecoversPanicAsFailure(t *testing.T) {
	repo := &memRepo{job: Job{
		ID: uuid.New(), OrgID: uuid.New(), DocumentID: uuid.New(),
		Operation: OperationIndex, Status: StatusRunning, AttemptCount: 1, MaxAttempts: 3,
	}}
	svc := NewService(repo)
	ctx, cancel := context.WithCancel(context.Background())
	runner, err := NewRunner(RunnerConfig{
		Service: svc,
		Processor: procFunc(func(context.Context, Job, string) error {
			panic("boom")
		}),
		WorkerID:  "w1",
		IdlePoll:  time.Millisecond,
		ClaimWait: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_ = runner.Run(ctx)
	if repo.failed.Load() != 1 {
		t.Fatalf("failed=%d want 1", repo.failed.Load())
	}
}
