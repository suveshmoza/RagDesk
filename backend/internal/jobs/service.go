package jobs

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
)

const (
	retryBase = time.Second
	retryCap  = time.Minute
)

// Notifier wakes idle workers after enqueue (best-effort).
type Notifier interface {
	NotifyJobs(ctx context.Context) error
}

type Service struct {
	repo   Repository
	notify Notifier
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// WithNotifier attaches an optional enqueue notifier (LISTEN/NOTIFY).
func (s *Service) WithNotifier(n Notifier) *Service {
	if s != nil {
		s.notify = n
	}
	return s
}

func (s *Service) Enqueue(ctx context.Context, orgID, documentID uuid.UUID, operation Operation, traceparent *string) (Job, error) {
	if !ValidOperation(operation) {
		return Job{}, ErrInvalidOperation
	}
	job, err := s.repo.Enqueue(ctx, orgID, documentID, operation, traceparent)
	if err != nil {
		return Job{}, err
	}
	if s.notify != nil {
		_ = s.notify.NotifyJobs(ctx)
	}
	return job, nil
}

func (s *Service) Claim(ctx context.Context, workerID string, lease time.Duration) (Job, error) {
	if lease <= 0 {
		lease = time.Minute
	}
	return s.repo.Claim(ctx, workerID, time.Now().Add(lease))
}

func (s *Service) Renew(ctx context.Context, jobID uuid.UUID, workerID string, lease time.Duration) error {
	if lease <= 0 {
		lease = time.Minute
	}
	return s.repo.RenewLease(ctx, jobID, workerID, time.Now().Add(lease))
}

func (s *Service) Complete(ctx context.Context, jobID uuid.UUID, workerID string) error {
	return s.repo.Complete(ctx, jobID, workerID)
}

// Fail retries the job, or dead-letters it once AttemptCount has reached MaxAttempts.
// Claim already increments AttemptCount, so the count on job is the attempt that just failed.
func (s *Service) Fail(ctx context.Context, job *Job, workerID string, cause error) error {
	if job == nil {
		return ErrNilJob
	}
	lastError := sanitizeError(cause)
	if job.AttemptCount >= job.MaxAttempts {
		return s.repo.DeadLetter(ctx, job.ID, workerID, lastError)
	}
	delay := backoffWithJitter(job.AttemptCount, retryBase, retryCap)
	err := s.repo.FailRetry(ctx, job.ID, workerID, time.Now().Add(delay), lastError)
	if err == nil {
		observability.DefaultMetrics.ObserveIngestionRetry(string(job.Operation))
	}
	return err
}

// FailPermanent dead-letters the job without another attempt.
func (s *Service) FailPermanent(ctx context.Context, job *Job, workerID string, cause error) error {
	if job == nil {
		return ErrNilJob
	}
	return s.repo.DeadLetter(ctx, job.ID, workerID, sanitizeError(cause))
}

// Release returns a running job to retrying and undoes the claim attempt count bump.
func (s *Service) Release(ctx context.Context, jobID uuid.UUID, workerID string) error {
	return s.repo.Release(ctx, jobID, workerID)
}

func (s *Service) RecoverStale(ctx context.Context) (int64, error) {
	return s.repo.RecoverStale(ctx)
}

func (s *Service) Latest(ctx context.Context, orgID, documentID uuid.UUID) (Job, error) {
	return s.repo.LatestByDocument(ctx, orgID, documentID)
}

func (s *Service) CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation Operation) (int64, error) {
	if !ValidOperation(operation) {
		return 0, ErrInvalidOperation
	}
	return s.repo.CountActive(ctx, orgID, documentID, operation)
}

func backoffWithJitter(attempt int, base, capDelay time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := base
	for i := 1; i < attempt; i++ {
		if delay > capDelay/2 {
			delay = capDelay
			break
		}
		delay *= 2
	}
	if delay > capDelay {
		delay = capDelay
	}
	j := delay / 5
	if j <= 0 {
		return delay
	}
	n := randUint64() % (uint64(j)*2 + 1)
	out := delay - j + time.Duration(n)
	if out < 0 {
		return 0
	}
	return out
}

func randUint64() uint64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint64(time.Now().UnixNano())
	}
	return binary.LittleEndian.Uint64(b[:])
}
