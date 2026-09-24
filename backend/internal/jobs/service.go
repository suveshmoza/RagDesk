package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type Service struct {
	db *postgres.Store
}

func NewService(db *postgres.Store) *Service {
	return &Service{db: db}
}

func (s *Service) Enqueue(ctx context.Context, orgID, documentID uuid.UUID, operation string) (*Job, error) {
	row, err := s.db.EnqueueIngestionJob(ctx, orgID, documentID, operation)
	if err != nil {
		return nil, err
	}
	job := jobFromRow(row)
	return &job, nil
}

func (s *Service) Claim(ctx context.Context, workerID string, lease time.Duration) (*Job, error) {
	row, err := s.db.ClaimIngestionJob(ctx, workerID, time.Now().Add(lease))
	if err != nil {
		return nil, err
	}
	job := jobFromRow(row)
	return &job, nil
}

func (s *Service) Renew(ctx context.Context, jobID uuid.UUID, workerID string, lease time.Duration) error {
	return s.db.RenewIngestionJobLease(ctx, jobID, workerID, time.Now().Add(lease))
}

func (s *Service) Complete(ctx context.Context, jobID uuid.UUID, workerID string) error {
	return s.db.CompleteIngestionJob(ctx, jobID, workerID)
}

func (s *Service) Fail(ctx context.Context, job *Job, workerID string, err error) error {
	if job == nil {
		return errNilJob
	}
	lastError := sanitizeError(err)
	if job.AttemptCount >= job.MaxAttempts {
		return s.db.DeadLetterIngestionJob(ctx, job.ID, workerID, lastError)
	}
	delay := backoffWithJitter(job.AttemptCount, time.Second, time.Minute)
	return s.db.FailIngestionJobRetry(ctx, job.ID, workerID, time.Now().Add(delay), lastError)
}

// FailPermanent dead-letters the job immediately (auth/invalid/missing document).
func (s *Service) FailPermanent(ctx context.Context, job *Job, workerID string, err error) error {
	if job == nil {
		return errNilJob
	}
	return s.db.DeadLetterIngestionJob(ctx, job.ID, workerID, sanitizeError(err))
}

func (s *Service) RecoverStale(ctx context.Context) (int64, error) {
	return s.db.RecoverStaleIngestionJobs(ctx)
}

func (s *Service) LatestForDocument(ctx context.Context, orgID, documentID uuid.UUID) (*Job, error) {
	row, err := s.db.GetLatestIngestionJobByDocument(ctx, orgID, documentID)
	if err != nil {
		return nil, err
	}
	job := jobFromRow(row)
	return &job, nil
}

func (s *Service) CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation string) (int64, error) {
	return s.db.CountActiveIngestionJobs(ctx, orgID, documentID, operation)
}

func jobFromRow(row postgres.IngestionJob) Job {
	return Job{
		ID:             row.ID,
		OrgID:          row.OrgID,
		DocumentID:     row.DocumentID,
		Operation:      row.Operation,
		Status:         Status(row.Status),
		LockedBy:       row.LockedBy,
		LeaseExpiresAt: timestamptzPtr(row.LeaseExpiresAt),
		AvailableAt:    row.AvailableAt,
		AttemptCount:   int(row.AttemptCount),
		MaxAttempts:    int(row.MaxAttempts),
		LastError:      row.LastError,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func timestamptzPtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}
