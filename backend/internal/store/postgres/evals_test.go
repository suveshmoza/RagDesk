package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestEnsureEvalDatasetRejectsEmptyHash(t *testing.T) {
	_, err := (&Store{}).EnsureEvalDataset(context.Background(), uuid.New(), EvalDatasetWrite{
		Name:    "seed",
		Version: "v1",
	})
	if !errors.Is(err, errEmptyDatasetHash) {
		t.Fatalf("got %v", err)
	}
}

func TestFinishEvalRunRejectsOpenStatus(t *testing.T) {
	_, err := (&Store{}).FinishEvalRun(context.Background(), uuid.New(), "running")
	if !errors.Is(err, errInvalidEvalRunStatus) {
		t.Fatalf("got %v", err)
	}
}
