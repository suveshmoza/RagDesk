package postgres

//go:generate sqlc generate -f ../../sqlc.yaml

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

// Store is the Postgres-backed repository. Methods that mutate multiple
// aggregates should run inside InTx.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

// Queries exposes the sqlc query surface for feature repositories.
func (s *Store) Queries() *sqlc.Queries {
	if s == nil {
		return nil
	}
	return s.q
}

// InTx runs fn in a single transaction. The callback receives a Store whose
// queries use that transaction. Nested InTx is not supported.
func (s *Store) InTx(ctx context.Context, fn func(*Store) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return store.MapError(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txs := &Store{pool: s.pool, q: s.q.WithTx(tx)}
	if err := fn(txs); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return store.MapError(err)
	}
	return nil
}

func mapped[T any](v T, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, store.MapError(err)
	}
	return v, nil
}
