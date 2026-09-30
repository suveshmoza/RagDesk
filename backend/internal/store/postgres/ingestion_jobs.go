package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) EnqueueIngestionJob(ctx context.Context, orgID, documentID uuid.UUID, operation string, traceparent *string) (IngestionJob, error) {
	return mapped(s.q.EnqueueIngestionJob(ctx, sqlc.EnqueueIngestionJobParams{
		OrgID:       orgID,
		DocumentID:  documentID,
		Operation:   operation,
		Traceparent: traceparent,
	}))
}

func (s *Store) GetIngestionJob(ctx context.Context, orgID, jobID uuid.UUID) (IngestionJob, error) {
	return mapped(s.q.GetIngestionJob(ctx, sqlc.GetIngestionJobParams{
		OrgID: orgID,
		ID:    jobID,
	}))
}

func (s *Store) ClaimIngestionJob(ctx context.Context, workerID string, leaseExpiresAt time.Time) (IngestionJob, error) {
	return mapped(s.q.ClaimIngestionJob(ctx, sqlc.ClaimIngestionJobParams{
		LockedBy:       new(workerID),
		LeaseExpiresAt: timestamptz(leaseExpiresAt),
	}))
}

func (s *Store) RenewIngestionJobLease(ctx context.Context, jobID uuid.UUID, workerID string, leaseExpiresAt time.Time) error {
	return execAffected(s.q.RenewLease(ctx, sqlc.RenewLeaseParams{
		ID:             jobID,
		LockedBy:       new(workerID),
		LeaseExpiresAt: timestamptz(leaseExpiresAt),
	}))
}

func (s *Store) CompleteIngestionJob(ctx context.Context, jobID uuid.UUID, workerID string) error {
	return execAffected(s.q.CompleteIngestionJob(ctx, sqlc.CompleteIngestionJobParams{
		ID:       jobID,
		LockedBy: new(workerID),
	}))
}

func (s *Store) FailIngestionJobRetry(ctx context.Context, jobID uuid.UUID, workerID string, availableAt time.Time, lastError string) error {
	return execAffected(s.q.FailIngestionJobRetry(ctx, sqlc.FailIngestionJobRetryParams{
		ID:          jobID,
		LockedBy:    new(workerID),
		AvailableAt: availableAt,
		LastError:   new(lastError),
	}))
}

func (s *Store) DeadLetterIngestionJob(ctx context.Context, jobID uuid.UUID, workerID string, lastError string) error {
	return execAffected(s.q.DeadLetterIngestionJob(ctx, sqlc.DeadLetterIngestionJobParams{
		ID:        jobID,
		LockedBy:  new(workerID),
		LastError: new(lastError),
	}))
}

func (s *Store) UpdateIngestionJobMaxAttempts(ctx context.Context, jobID uuid.UUID, maxAttempts int32) error {
	return execAffected(s.q.UpdateIngestionJobMaxAttempts(ctx, sqlc.UpdateIngestionJobMaxAttemptsParams{
		ID:          jobID,
		MaxAttempts: maxAttempts,
	}))
}

func (s *Store) RecoverStaleIngestionJobs(ctx context.Context) (int64, error) {
	n, err := s.q.RecoverStaleIngestionJobs(ctx)
	if err != nil {
		return 0, store.MapError(err)
	}
	return n, nil
}

func (s *Store) GetLatestIngestionJobByDocument(ctx context.Context, orgID, documentID uuid.UUID) (IngestionJob, error) {
	return mapped(s.q.GetLatestIngestionJobByDocument(ctx, sqlc.GetLatestIngestionJobByDocumentParams{
		OrgID:      orgID,
		DocumentID: documentID,
	}))
}

func (s *Store) CountActiveIngestionJobs(ctx context.Context, orgID, documentID uuid.UUID, operation string) (int64, error) {
	n, err := s.q.CountActiveIngestionJobs(ctx, sqlc.CountActiveIngestionJobsParams{
		OrgID:      orgID,
		DocumentID: documentID,
		Operation:  operation,
	})
	if err != nil {
		return 0, store.MapError(err)
	}
	return n, nil
}

func (s *Store) IngestionQueueDepth(ctx context.Context) ([]sqlc.IngestionQueueDepthRow, error) {
	rows, err := s.q.IngestionQueueDepth(ctx)
	if err != nil {
		return nil, store.MapError(err)
	}
	return rows, nil
}

func (s *Store) OldestQueuedJobAgeSeconds(ctx context.Context) (float64, error) {
	age, err := s.q.OldestQueuedJobAgeSeconds(ctx)
	if err != nil {
		return 0, store.MapError(err)
	}
	return age, nil
}

func (s *Store) ClearIngestionJobs(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM ingestion_jobs`)
	return store.MapError(err)
}

func execAffected(n int64, err error) error {
	if err != nil {
		return store.MapError(err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
