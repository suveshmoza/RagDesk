package jobs

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) EnqueueIndex(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	job, err := s.Enqueue(ctx, orgID, documentID, OperationIndex, nil)
	if err != nil {
		return uuid.Nil, err
	}
	return job.ID, nil
}

func (s *Service) EnqueueDelete(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	job, err := s.Enqueue(ctx, orgID, documentID, OperationDelete, nil)
	if err != nil {
		return uuid.Nil, err
	}
	return job.ID, nil
}
