package documenttest

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
)

// Jobs is an in-memory document.Jobs for unit tests.
type Jobs struct {
	mu     sync.Mutex
	jobs   map[uuid.UUID]document.JobSummary
	byDoc  map[uuid.UUID]uuid.UUID // documentID -> latest jobID
	active map[string]int64        // org|doc|op -> count

	// Err injects per-method failures.
	Err map[string]error
}

// NewJobs returns an empty fake jobs adapter.
func NewJobs() *Jobs {
	return &Jobs{
		jobs:   make(map[uuid.UUID]document.JobSummary),
		byDoc:  make(map[uuid.UUID]uuid.UUID),
		active: make(map[string]int64),
		Err:    make(map[string]error),
	}
}

var _ document.Jobs = (*Jobs)(nil)

func (j *Jobs) EnqueueIndex(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return j.enqueue(ctx, "EnqueueIndex", documentID, "index")
}

func (j *Jobs) EnqueueDelete(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return j.enqueue(ctx, "EnqueueDelete", documentID, "delete")
}

func (j *Jobs) enqueue(_ context.Context, method string, documentID uuid.UUID, op string) (uuid.UUID, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.Err[method]; err != nil {
		return uuid.Nil, err
	}
	id := uuid.New()
	j.jobs[id] = document.JobSummary{ID: id, Operation: op, Status: "queued"}
	j.byDoc[documentID] = id
	key := documentID.String() + "|" + op
	j.active[key]++
	return id, nil
}

func (j *Jobs) CountActive(_ context.Context, _, documentID uuid.UUID, operation string) (int64, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.Err["CountActive"]; err != nil {
		return 0, err
	}
	return j.active[documentID.String()+"|"+operation], nil
}

func (j *Jobs) Latest(_ context.Context, _, documentID uuid.UUID) (document.JobSummary, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.Err["Latest"]; err != nil {
		return document.JobSummary{}, err
	}
	id, ok := j.byDoc[documentID]
	if !ok {
		return document.JobSummary{}, document.ErrJobNotFound
	}
	return j.jobs[id], nil
}

// SnapshotJobs returns copies of job maps for rollback.
func (j *Jobs) SnapshotJobs() (map[uuid.UUID]document.JobSummary, map[uuid.UUID]uuid.UUID, map[string]int64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	jobs := make(map[uuid.UUID]document.JobSummary, len(j.jobs))
	for k, v := range j.jobs {
		jobs[k] = v
	}
	byDoc := make(map[uuid.UUID]uuid.UUID, len(j.byDoc))
	for k, v := range j.byDoc {
		byDoc[k] = v
	}
	active := make(map[string]int64, len(j.active))
	for k, v := range j.active {
		active[k] = v
	}
	return jobs, byDoc, active
}

// RestoreJobs replaces job state (for TxRunner rollback).
func (j *Jobs) RestoreJobs(jobs map[uuid.UUID]document.JobSummary, byDoc map[uuid.UUID]uuid.UUID, active map[string]int64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.jobs = jobs
	j.byDoc = byDoc
	j.active = active
}
