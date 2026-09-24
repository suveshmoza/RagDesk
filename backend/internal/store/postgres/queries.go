package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) CreateQuery(ctx context.Context, arg CreateQueryParams) (Query, error) {
	return mapped(s.q.CreateQuery(ctx, arg))
}

func (s *Store) GetQuery(ctx context.Context, orgID, id uuid.UUID) (Query, error) {
	return mapped(s.q.GetQuery(ctx, sqlc.GetQueryParams{
		OrgID: orgID,
		ID:    id,
	}))
}

// FinishQuery transitions a streaming query to a terminal status.
// Returns store.ErrNotFound when the row is missing or already terminal.
func (s *Store) FinishQuery(ctx context.Context, arg FinishQueryParams) error {
	n, err := s.q.FinishQuery(ctx, arg)
	if err != nil {
		return store.MapError(err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteQueryRetrievalsByQuery(ctx context.Context, queryID uuid.UUID) error {
	err := s.q.DeleteQueryRetrievalsByQuery(ctx, queryID)
	if err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) InsertQueryRetrievals(ctx context.Context, rows []InsertQueryRetrievalsParams) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := s.q.InsertQueryRetrievals(ctx, rows)
	if err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) ListQueryRetrievalsByQuery(ctx context.Context, queryID uuid.UUID) ([]QueryRetrieval, error) {
	return mapped(s.q.ListQueryRetrievalsByQuery(ctx, queryID))
}

// ReplaceQueryRetrievals deletes existing rows for queryID then inserts rows
// inside a single transaction (idempotent re-retrieve).
func (s *Store) ReplaceQueryRetrievals(ctx context.Context, queryID uuid.UUID, rows []InsertQueryRetrievalsParams) error {
	return s.InTx(ctx, func(tx *Store) error {
		if err := tx.DeleteQueryRetrievalsByQuery(ctx, queryID); err != nil {
			return err
		}
		return tx.InsertQueryRetrievals(ctx, rows)
	})
}
