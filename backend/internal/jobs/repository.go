package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	Enqueue(ctx context.Context, orgID, documentID uuid.UUID, operation Operation, traceparent *string) (Job, error)
	Claim(ctx context.Context, workerID string, leaseExpiresAt time.Time) (Job, error)
	RenewLease(ctx context.Context, jobID uuid.UUID, workerID string, leaseExpiresAt time.Time) error
	Complete(ctx context.Context, jobID uuid.UUID, workerID string) error
	FailRetry(ctx context.Context, jobID uuid.UUID, workerID string, availableAt time.Time, lastError string) error
	DeadLetter(ctx context.Context, jobID uuid.UUID, workerID string, lastError string) error
	Release(ctx context.Context, jobID uuid.UUID, workerID string) error
	RecoverStale(ctx context.Context) (int64, error)
	LatestByDocument(ctx context.Context, orgID, documentID uuid.UUID) (Job, error)
	CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation Operation) (int64, error)
}
