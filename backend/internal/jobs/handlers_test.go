package jobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
)

func TestMapProcessor(t *testing.T) {
	called := false
	p := jobs.MapProcessor(map[jobs.Operation]jobs.HandlerFunc{
		jobs.OperationIndex: func(context.Context, jobs.Job, string) error {
			called = true
			return nil
		},
	})
	job := jobs.Job{ID: uuid.New(), Operation: jobs.OperationIndex}
	if err := p.Process(context.Background(), job, "w1"); err != nil {
		t.Fatalf("index: %v", err)
	}
	if !called {
		t.Fatal("handler not called")
	}

	err := p.Process(context.Background(), jobs.Job{Operation: jobs.OperationDelete}, "w1")
	if err == nil {
		t.Fatal("expected error for unmapped op")
	}
	var pe interface{ Permanent() bool }
	if !errors.As(err, &pe) || !pe.Permanent() {
		t.Fatalf("want permanent error, got %v", err)
	}
}
