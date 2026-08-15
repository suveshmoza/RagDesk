package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) EnqueueIngestionJob(ctx context.Context, orgID, documentID uuid.UUID, operation string) (IngestionJob, error) {
	return mapped(s.q.EnqueueIngestionJob(ctx, sqlc.EnqueueIngestionJobParams{
		OrgID:      orgID,
		DocumentID: documentID,
		Operation:  operation,
	}))
}

func (s *Store) GetIngestionJob(ctx context.Context, orgID, jobID uuid.UUID) (IngestionJob, error) {
	return mapped(s.q.GetIngestionJob(ctx, sqlc.GetIngestionJobParams{
		OrgID: orgID,
		ID:    jobID,
	}))
}
