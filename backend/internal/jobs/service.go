package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type Service struct {
	db *postgres.Store
}

func NewService(db *postgres.Store) *Service {
	return &Service{db: db}
}

func (s *Service) Enqueue(ctx context.Context, orgID, documentID uuid.UUID, operation string) (*Job, error) {
	ctx, span := observability.Start(ctx, "queue.enqueue", observability.AttrOperation.String(operation))
	var traceparent *string
	if tp := observability.InjectTraceparent(ctx); tp != "" {
		traceparent = &tp
	}
	row, err := s.db.EnqueueIngestionJob(ctx, orgID, documentID, operation, traceparent)
	observability.End(span, err)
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
	ctx, span := observability.Start(ctx, "queue.complete")
	err := s.db.CompleteIngestionJob(ctx, jobID, workerID)
	observability.End(span, err)
	return err
}

func (s *Service) Fail(ctx context.Context, job *Job, workerID string, err error) error {
	ctx, span := observability.Start(ctx, "queue.fail", observability.AttrOperation.String(boundedJobOp(job)))
	if job == nil {
		observability.End(span, errNilJob)
		return errNilJob
	}
	lastError := sanitizeError(err)
	var failErr error
	if job.AttemptCount >= job.MaxAttempts {
		failErr = s.db.DeadLetterIngestionJob(ctx, job.ID, workerID, lastError)
	} else {
		delay := backoffWithJitter(job.AttemptCount, time.Second, time.Minute)
		failErr = s.db.FailIngestionJobRetry(ctx, job.ID, workerID, time.Now().Add(delay), lastError)
		if failErr == nil {
			observability.DefaultMetrics.ObserveIngestionRetry(job.Operation)
		}
	}
	observability.End(span, failErr)
	return failErr
}

// FailPermanent dead-letters the job immediately (auth/invalid/missing document).
func (s *Service) FailPermanent(ctx context.Context, job *Job, workerID string, err error) error {
	ctx, span := observability.Start(ctx, "queue.fail_permanent", observability.AttrOperation.String(boundedJobOp(job)))
	if job == nil {
		observability.End(span, errNilJob)
		return errNilJob
	}
	failErr := s.db.DeadLetterIngestionJob(ctx, job.ID, workerID, sanitizeError(err))
	observability.End(span, failErr)
	return failErr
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
	traceparent := ""
	if row.Traceparent != nil {
		traceparent = *row.Traceparent
	}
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
		Traceparent:    traceparent,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func (s *Service) PublishQueueGauges(ctx context.Context) error {
	rows, err := s.db.IngestionQueueDepth(ctx)
	if err != nil {
		return err
	}
	depths := map[string]float64{
		"queued": 0, "retrying": 0, "running": 0, "succeeded": 0, "dead": 0,
	}
	for _, row := range rows {
		if _, ok := depths[row.Status]; ok {
			depths[row.Status] = float64(row.Depth)
		}
	}
	for status, n := range depths {
		observability.DefaultMetrics.SetQueueDepth(status, n)
	}
	age, err := s.db.OldestQueuedJobAgeSeconds(ctx)
	if err != nil {
		return err
	}
	observability.DefaultMetrics.SetQueueOldestAge(age)
	return nil
}

func boundedJobOp(job *Job) string {
	if job == nil {
		return "other"
	}
	switch job.Operation {
	case "index", "delete":
		return job.Operation
	default:
		return "other"
	}
}

func timestamptzPtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}
