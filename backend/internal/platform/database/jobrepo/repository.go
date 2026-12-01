package jobrepo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type JobRepository struct {
	queries *sqlc.Queries
}

func NewJobRepository(queries *sqlc.Queries) *JobRepository {
	return &JobRepository{queries: queries}
}

var _ jobs.Repository = (*JobRepository)(nil)

func (r *JobRepository) Enqueue(ctx context.Context, orgID, documentID uuid.UUID, operation jobs.Operation, traceparent *string) (jobs.Job, error) {
	row, err := r.queries.EnqueueIngestionJob(ctx, sqlc.EnqueueIngestionJobParams{
		OrgID:       orgID,
		DocumentID:  documentID,
		Operation:   string(operation),
		Traceparent: traceparent,
	})
	if err != nil {
		return jobs.Job{}, mapErr(err)
	}
	return toJob(row), nil
}

func (r *JobRepository) Claim(ctx context.Context, workerID string, leaseExpiresAt time.Time) (jobs.Job, error) {
	row, err := r.queries.ClaimIngestionJob(ctx, sqlc.ClaimIngestionJobParams{
		LockedBy:       new(workerID),
		LeaseExpiresAt: pgtype.Timestamptz{Time: leaseExpiresAt.UTC(), Valid: true},
	})
	if err != nil {
		return jobs.Job{}, mapErr(err)
	}
	return toJob(row), nil
}

func (r *JobRepository) RenewLease(ctx context.Context, jobID uuid.UUID, workerID string, leaseExpiresAt time.Time) error {
	n, err := r.queries.RenewLease(ctx, sqlc.RenewLeaseParams{
		ID:             jobID,
		LockedBy:       new(workerID),
		LeaseExpiresAt: pgtype.Timestamptz{Time: leaseExpiresAt.UTC(), Valid: true},
	})
	return affected(n, err)
}

func (r *JobRepository) Complete(ctx context.Context, jobID uuid.UUID, workerID string) error {
	n, err := r.queries.CompleteIngestionJob(ctx, sqlc.CompleteIngestionJobParams{
		ID:       jobID,
		LockedBy: new(workerID),
	})
	return affected(n, err)
}

func (r *JobRepository) FailRetry(ctx context.Context, jobID uuid.UUID, workerID string, availableAt time.Time, lastError string) error {
	n, err := r.queries.FailIngestionJobRetry(ctx, sqlc.FailIngestionJobRetryParams{
		ID:          jobID,
		LockedBy:    new(workerID),
		AvailableAt: availableAt.UTC(),
		LastError:   new(lastError),
	})
	return affected(n, err)
}

func (r *JobRepository) DeadLetter(ctx context.Context, jobID uuid.UUID, workerID string, lastError string) error {
	n, err := r.queries.DeadLetterIngestionJob(ctx, sqlc.DeadLetterIngestionJobParams{
		ID:        jobID,
		LockedBy:  new(workerID),
		LastError: new(lastError),
	})
	return affected(n, err)
}

func (r *JobRepository) Release(ctx context.Context, jobID uuid.UUID, workerID string) error {
	n, err := r.queries.ReleaseIngestionJob(ctx, sqlc.ReleaseIngestionJobParams{
		ID:       jobID,
		LockedBy: new(workerID),
	})
	return affected(n, err)
}

func (r *JobRepository) RecoverStale(ctx context.Context) (int64, error) {
	n, err := r.queries.RecoverStaleIngestionJobs(ctx)
	if err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *JobRepository) LatestByDocument(ctx context.Context, orgID, documentID uuid.UUID) (jobs.Job, error) {
	row, err := r.queries.GetLatestIngestionJobByDocument(ctx, sqlc.GetLatestIngestionJobByDocumentParams{
		OrgID:      orgID,
		DocumentID: documentID,
	})
	if err != nil {
		return jobs.Job{}, mapErr(err)
	}
	return toJob(row), nil
}

func (r *JobRepository) CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation jobs.Operation) (int64, error) {
	n, err := r.queries.CountActiveIngestionJobs(ctx, sqlc.CountActiveIngestionJobsParams{
		OrgID:      orgID,
		DocumentID: documentID,
		Operation:  string(operation),
	})
	if err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func toJob(row sqlc.IngestionJob) jobs.Job {
	traceparent := ""
	if row.Traceparent != nil {
		traceparent = *row.Traceparent
	}
	return jobs.Job{
		ID:             row.ID,
		OrgID:          row.OrgID,
		DocumentID:     row.DocumentID,
		Operation:      jobs.Operation(row.Operation),
		Status:         jobs.Status(row.Status),
		LockedBy:       row.LockedBy,
		LeaseExpiresAt: timePtr(row.LeaseExpiresAt),
		AvailableAt:    row.AvailableAt,
		AttemptCount:   int(row.AttemptCount),
		MaxAttempts:    int(row.MaxAttempts),
		LastError:      row.LastError,
		Traceparent:    traceparent,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func timePtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func affected(n int64, err error) error {
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return jobs.ErrJobNotFound
	}
	return nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.ErrJobNotFound
	}
	return errors.New("database error")
}
