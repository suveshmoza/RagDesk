package documentrepo

import (
	"context"

	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// TxRunner runs document repository and job queue calls in one Postgres transaction.
type TxRunner struct {
	db *postgres.Store
}

func NewTxRunner(db *postgres.Store) *TxRunner {
	return &TxRunner{db: db}
}

var _ document.TxRunner = (*TxRunner)(nil)

func (t *TxRunner) InTx(ctx context.Context, fn func(document.Repository, document.Jobs) error) error {
	return t.db.InTx(ctx, func(tx *postgres.Store) error {
		return fn(NewDocumentRepository(tx.Queries()), document.JobsFrom(tx.Jobs()))
	})
}
