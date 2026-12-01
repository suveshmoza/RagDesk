package jobstest

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
)

const defaultMaxAttempts = 5

// Repository is an in-memory jobs.Repository for unit tests.
type Repository struct {
	mu   sync.Mutex
	jobs map[uuid.UUID]jobs.Job

	// Err injects per-method failures.
	Err map[string]error

	// Now overrides time.Now for claim/recover tests.
	Now func() time.Time
}

// NewRepository returns an empty fake jobs repository.
func NewRepository() *Repository {
	return &Repository{
		jobs: make(map[uuid.UUID]jobs.Job),
		Err:  make(map[string]error),
		Now:  func() time.Time { return time.Now().UTC() },
	}
}

var _ jobs.Repository = (*Repository)(nil)

func (r *Repository) Enqueue(_ context.Context, orgID, documentID uuid.UUID, operation jobs.Operation, traceparent *string) (jobs.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Enqueue"]; err != nil {
		return jobs.Job{}, err
	}
	now := r.Now()
	tp := ""
	if traceparent != nil {
		tp = *traceparent
	}
	j := jobs.Job{
		ID:           uuid.New(),
		OrgID:        orgID,
		DocumentID:   documentID,
		Operation:    operation,
		Status:       jobs.StatusQueued,
		AvailableAt:  now,
		AttemptCount: 0,
		MaxAttempts:  defaultMaxAttempts,
		Traceparent:  tp,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	r.jobs[j.ID] = j
	return j, nil
}

func (r *Repository) Claim(_ context.Context, workerID string, leaseExpiresAt time.Time) (jobs.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Claim"]; err != nil {
		return jobs.Job{}, err
	}
	now := r.Now()
	var candidates []jobs.Job
	for _, j := range r.jobs {
		if (j.Status == jobs.StatusQueued || j.Status == jobs.StatusRetrying) && !j.AvailableAt.After(now) {
			candidates = append(candidates, j)
		}
	}
	if len(candidates) == 0 {
		return jobs.Job{}, jobs.ErrJobNotFound
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})
	j := candidates[0]
	locked := workerID
	lease := leaseExpiresAt.UTC()
	j.Status = jobs.StatusRunning
	j.LockedBy = &locked
	j.LeaseExpiresAt = &lease
	j.AttemptCount++
	j.UpdatedAt = now
	r.jobs[j.ID] = j
	return j, nil
}

func (r *Repository) RenewLease(_ context.Context, jobID uuid.UUID, workerID string, leaseExpiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["RenewLease"]; err != nil {
		return err
	}
	j, ok := r.jobs[jobID]
	if !ok || j.Status != jobs.StatusRunning || j.LockedBy == nil || *j.LockedBy != workerID {
		return jobs.ErrJobNotFound
	}
	lease := leaseExpiresAt.UTC()
	j.LeaseExpiresAt = &lease
	j.UpdatedAt = r.Now()
	r.jobs[jobID] = j
	return nil
}

func (r *Repository) Complete(_ context.Context, jobID uuid.UUID, workerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Complete"]; err != nil {
		return err
	}
	j, ok := r.jobs[jobID]
	if !ok || j.Status != jobs.StatusRunning || j.LockedBy == nil || *j.LockedBy != workerID {
		return jobs.ErrJobNotFound
	}
	j.Status = jobs.StatusSucceeded
	j.LockedBy = nil
	j.LeaseExpiresAt = nil
	j.LastError = nil
	j.UpdatedAt = r.Now()
	r.jobs[jobID] = j
	return nil
}

func (r *Repository) FailRetry(_ context.Context, jobID uuid.UUID, workerID string, availableAt time.Time, lastError string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["FailRetry"]; err != nil {
		return err
	}
	j, ok := r.jobs[jobID]
	if !ok || j.Status != jobs.StatusRunning || j.LockedBy == nil || *j.LockedBy != workerID {
		return jobs.ErrJobNotFound
	}
	errCopy := lastError
	j.Status = jobs.StatusRetrying
	j.AvailableAt = availableAt.UTC()
	j.LastError = &errCopy
	j.LockedBy = nil
	j.LeaseExpiresAt = nil
	j.UpdatedAt = r.Now()
	r.jobs[jobID] = j
	return nil
}

func (r *Repository) DeadLetter(_ context.Context, jobID uuid.UUID, workerID string, lastError string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["DeadLetter"]; err != nil {
		return err
	}
	j, ok := r.jobs[jobID]
	if !ok || j.Status != jobs.StatusRunning || j.LockedBy == nil || *j.LockedBy != workerID {
		return jobs.ErrJobNotFound
	}
	errCopy := lastError
	j.Status = jobs.StatusDead
	j.LastError = &errCopy
	j.LockedBy = nil
	j.LeaseExpiresAt = nil
	j.UpdatedAt = r.Now()
	r.jobs[jobID] = j
	return nil
}

func (r *Repository) Release(_ context.Context, jobID uuid.UUID, workerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Release"]; err != nil {
		return err
	}
	j, ok := r.jobs[jobID]
	if !ok || j.Status != jobs.StatusRunning || j.LockedBy == nil || *j.LockedBy != workerID {
		return jobs.ErrJobNotFound
	}
	if j.AttemptCount > 0 {
		j.AttemptCount--
	}
	j.Status = jobs.StatusRetrying
	j.AvailableAt = r.Now()
	j.LockedBy = nil
	j.LeaseExpiresAt = nil
	j.UpdatedAt = r.Now()
	r.jobs[jobID] = j
	return nil
}

func (r *Repository) RecoverStale(_ context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["RecoverStale"]; err != nil {
		return 0, err
	}
	now := r.Now()
	var n int64
	for id, j := range r.jobs {
		if j.Status != jobs.StatusRunning || j.LeaseExpiresAt == nil || !j.LeaseExpiresAt.Before(now) {
			continue
		}
		if j.AttemptCount >= j.MaxAttempts {
			j.Status = jobs.StatusDead
			if j.LastError == nil {
				msg := "stale lease: max attempts exceeded"
				j.LastError = &msg
			}
		} else {
			j.Status = jobs.StatusRetrying
		}
		j.AvailableAt = now
		j.LockedBy = nil
		j.LeaseExpiresAt = nil
		j.UpdatedAt = now
		r.jobs[id] = j
		n++
	}
	return n, nil
}

func (r *Repository) LatestByDocument(_ context.Context, orgID, documentID uuid.UUID) (jobs.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["LatestByDocument"]; err != nil {
		return jobs.Job{}, err
	}
	var best *jobs.Job
	for _, j := range r.jobs {
		if j.OrgID != orgID || j.DocumentID != documentID {
			continue
		}
		jj := j
		if best == nil || jj.CreatedAt.After(best.CreatedAt) {
			best = &jj
		}
	}
	if best == nil {
		return jobs.Job{}, jobs.ErrJobNotFound
	}
	return *best, nil
}

func (r *Repository) CountActive(_ context.Context, orgID, documentID uuid.UUID, operation jobs.Operation) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["CountActive"]; err != nil {
		return 0, err
	}
	var n int64
	for _, j := range r.jobs {
		if j.OrgID != orgID || j.DocumentID != documentID || j.Operation != operation {
			continue
		}
		switch j.Status {
		case jobs.StatusQueued, jobs.StatusRetrying, jobs.StatusRunning:
			n++
		}
	}
	return n, nil
}

// SetMaxAttempts updates max attempts for a job (test helper mirroring postgres).
func (r *Repository) SetMaxAttempts(jobID uuid.UUID, max int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[jobID]
	if !ok {
		return
	}
	j.MaxAttempts = max
	r.jobs[jobID] = j
}
