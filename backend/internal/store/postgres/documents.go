package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) CreateDocument(ctx context.Context, arg CreateDocumentParams) (Document, error) {
	if len(arg.Metadata) == 0 {
		arg.Metadata = json.RawMessage(`{}`)
	}
	if arg.Version == 0 {
		arg.Version = 1
	}
	if arg.Status == "" {
		arg.Status = "pending"
	}
	return mapped(s.q.CreateDocument(ctx, arg))
}

func (s *Store) GetDocument(ctx context.Context, orgID, id uuid.UUID) (Document, error) {
	return mapped(s.q.GetDocument(ctx, sqlc.GetDocumentParams{
		OrgID: orgID,
		ID:    id,
	}))
}

func (s *Store) UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string) error {
	n, err := s.q.UpdateDocumentStatus(ctx, sqlc.UpdateDocumentStatusParams{
		OrgID:  orgID,
		ID:     id,
		Status: status,
	})
	if err != nil {
		return store.MapError(err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) ListDocumentsByOrg(ctx context.Context, orgID uuid.UUID) ([]Document, error) {
	return mapped(s.q.ListDocumentsByOrg(ctx, orgID))
}
