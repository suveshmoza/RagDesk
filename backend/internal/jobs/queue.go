package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
)

func (s *Service) EnqueueIndex(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return s.enqueueWithTrace(ctx, orgID, documentID, OperationIndex)
}

func (s *Service) EnqueueDelete(ctx context.Context, orgID, documentID uuid.UUID) (uuid.UUID, error) {
	return s.enqueueWithTrace(ctx, orgID, documentID, OperationDelete)
}

func (s *Service) enqueueWithTrace(ctx context.Context, orgID, documentID uuid.UUID, op Operation) (uuid.UUID, error) {
	var tp *string
	if header := observability.InjectTraceparent(ctx); header != "" {
		tp = &header
	}
	job, err := s.Enqueue(ctx, orgID, documentID, op, tp)
	if err != nil {
		return uuid.Nil, err
	}
	return job.ID, nil
}
