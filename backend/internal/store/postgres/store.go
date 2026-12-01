package postgres

//go:generate sqlc generate -f ../../sqlc.yaml

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

var savepointSeq atomic.Uint64

// Store is the Postgres-backed repository. Methods that mutate multiple
// aggregates should run inside InTx.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	tx   pgx.Tx // non-nil when this Store is bound to an open transaction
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

// InTx runs fn in a single transaction. Nested calls use SAVEPOINTs on the
// same connection instead of opening a second pool transaction.
func (s *Store) InTx(ctx context.Context, fn func(*Store) error) error {
	if s.tx != nil {
		return s.inSavepoint(ctx, fn)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return store.MapError(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txs := &Store{pool: s.pool, q: s.q.WithTx(tx), tx: tx}
	if err := fn(txs); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return store.MapError(err)
	}
	return nil
}

func (s *Store) inSavepoint(ctx context.Context, fn func(*Store) error) error {
	name := fmt.Sprintf("ragdesk_sp_%d", savepointSeq.Add(1))
	if _, err := s.tx.Exec(ctx, "SAVEPOINT "+name); err != nil {
		return store.MapError(err)
	}
	if err := fn(s); err != nil {
		_, _ = s.tx.Exec(ctx, "ROLLBACK TO SAVEPOINT "+name)
		return err
	}
	if _, err := s.tx.Exec(ctx, "RELEASE SAVEPOINT "+name); err != nil {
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
