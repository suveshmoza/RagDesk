package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) InsertChunks(ctx context.Context, rows []InsertChunksParams) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := s.q.InsertChunks(ctx, rows)
	if err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]Chunk, error) {
	return mapped(s.q.ListChunksByDocument(ctx, sqlc.ListChunksByDocumentParams{
		OrgID:      orgID,
		DocumentID: documentID,
	}))
}

func (s *Store) GetChunksByIDs(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]Chunk, error) {
	return mapped(s.q.GetChunksByIDs(ctx, sqlc.GetChunksByIDsParams{
		OrgID: orgID,
		Ids:   ids,
	}))
}

func (s *Store) DeleteChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	err := s.q.DeleteChunksByDocument(ctx, sqlc.DeleteChunksByDocumentParams{
		OrgID:      orgID,
		DocumentID: documentID,
	})
	if err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) MarkChunksIndexedByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	_, err := s.q.MarkChunksIndexedByDocument(ctx, sqlc.MarkChunksIndexedByDocumentParams{
		OrgID:      orgID,
		DocumentID: documentID,
	})
	if err != nil {
		return store.MapError(err)
	}
	return nil
}
