package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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

func (s *Store) GetDocumentByContentHash(ctx context.Context, orgID uuid.UUID, contentHash string) (Document, error) {
	return mapped(s.q.GetDocumentByContentHash(ctx, sqlc.GetDocumentByContentHashParams{
		OrgID:       orgID,
		ContentHash: contentHash,
	}))
}

// UpdateDocumentStatus sets status. When from is non-empty, the update is
// compare-and-set: zero rows means the document left those statuses (ErrNotFound).
func (s *Store) UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string, from ...string) error {
	arg := sqlc.UpdateDocumentStatusParams{
		OrgID:  orgID,
		ID:     id,
		Status: status,
	}
	if len(from) > 0 {
		arg.FromStatuses = from
	}
	n, err := s.q.UpdateDocumentStatus(ctx, arg)
	if err != nil {
		return store.MapError(err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error {
	n, err := s.q.DeleteDocument(ctx, sqlc.DeleteDocumentParams{
		OrgID: orgID,
		ID:    id,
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

// ListDocumentsFiltered lists documents newest-first with optional status and created_before cursor.
func (s *Store) ListDocumentsFiltered(ctx context.Context, orgID uuid.UUID, status *string, createdBefore *time.Time, limit int32) ([]Document, error) {
	if limit <= 0 {
		limit = 50
	}
	arg := sqlc.ListDocumentsFilteredParams{
		OrgID:  orgID,
		Status: status,
		Lim:    limit,
	}
	if createdBefore != nil {
		arg.CreatedBefore = pgtype.Timestamptz{Time: createdBefore.UTC(), Valid: true}
		// Nil UUID is the minimum; without an id cursor this matches created_at < T.
		arg.IDBefore = pgtype.UUID{Bytes: uuid.Nil, Valid: true}
	}
	return mapped(s.q.ListDocumentsFiltered(ctx, arg))
}

func (s *Store) ListReadyDocumentsMissingChunks(ctx context.Context, limit int32) ([]Document, error) {
	if limit <= 0 {
		limit = 100
	}
	return mapped(s.q.ListReadyDocumentsMissingChunks(ctx, limit))
}

func (s *Store) ListStuckDeletingDocuments(ctx context.Context, updatedBefore time.Time, limit int32) ([]Document, error) {
	if limit <= 0 {
		limit = 100
	}
	return mapped(s.q.ListStuckDeletingDocuments(ctx, sqlc.ListStuckDeletingDocumentsParams{
		UpdatedBefore: updatedBefore.UTC(),
		Lim:           limit,
	}))
}
