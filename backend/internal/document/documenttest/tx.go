package documenttest

import (
	"context"

	"github.com/suveshmoza/ragdesk/backend/internal/document"
)

// TxRunner snapshots repo + jobs on entry and restores them when fn fails.
type TxRunner struct {
	Repo *Repository
	Jobs *Jobs
}

var _ document.TxRunner = (*TxRunner)(nil)

func (t *TxRunner) InTx(_ context.Context, fn func(document.Repository, document.Jobs) error) error {
	savedDocs := t.Repo.Snapshot()
	savedJobs, savedByDoc, savedActive := t.Jobs.SnapshotJobs()
	if err := fn(t.Repo, t.Jobs); err != nil {
		t.Repo.Restore(savedDocs)
		t.Jobs.RestoreJobs(savedJobs, savedByDoc, savedActive)
		return err
	}
	return nil
}
