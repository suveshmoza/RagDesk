package document

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
)

// JobsFrom adapts jobs.Service to the Jobs interface this package owns.
func JobsFrom(svc *jobs.Service) Jobs {
	if svc == nil {
		return nil
	}
	return jobBridge{svc: svc}
}

type jobBridge struct {
	svc *jobs.Service
}

func (j jobBridge) EnqueueIndex(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return j.svc.EnqueueIndex(ctx, orgID, documentID)
}

func (j jobBridge) EnqueueDelete(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return j.svc.EnqueueDelete(ctx, orgID, documentID)
}

func (j jobBridge) CountActive(ctx context.Context, orgID, documentID uuid.UUID, operation string) (int64, error) {
	return j.svc.CountActive(ctx, orgID, documentID, jobs.Operation(operation))
}

func (j jobBridge) Latest(ctx context.Context, orgID, documentID uuid.UUID) (JobSummary, error) {
	job, err := j.svc.Latest(ctx, orgID, documentID)
	if err != nil {
		if errors.Is(err, jobs.ErrJobNotFound) {
			return JobSummary{}, ErrJobNotFound
		}
		return JobSummary{}, err
	}
	return JobSummary{
		ID:        job.ID,
		Operation: string(job.Operation),
		Status:    string(job.Status),
	}, nil
}
