package ingestion

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const (
	defaultStuckDeletingAfter = 10 * time.Minute
	defaultReconcileBatch     = 100
)

// Reconciler repairs stuck document/job states for the ingest worker.
type Reconciler struct {
	db                 *postgres.Store
	jobs               *jobs.Service
	stuckDeletingAfter time.Duration
	batch              int32
	log                *slog.Logger
}

// ReconcileConfig wires the reconciler.
type ReconcileConfig struct {
	DB                 *postgres.Store
	Jobs               *jobs.Service
	StuckDeletingAfter time.Duration
	Batch              int32
	Log                *slog.Logger
}

// ReconcileResult summarizes one reconcile pass (low-cardinality counters only).
type ReconcileResult struct {
	StaleRecovered    int64
	ReadyMarkedFailed int
	DeleteRequeued    int
}

// NewReconciler builds a Reconciler. Jobs may be nil (derived from DB).
func NewReconciler(cfg ReconcileConfig) *Reconciler {
	jobsSvc := cfg.Jobs
	if jobsSvc == nil && cfg.DB != nil {
		jobsSvc = cfg.DB.Jobs()
	}
	stuck := cfg.StuckDeletingAfter
	if stuck <= 0 {
		stuck = defaultStuckDeletingAfter
	}
	batch := cfg.Batch
	if batch <= 0 {
		batch = defaultReconcileBatch
	}
	return &Reconciler{
		db:                 cfg.DB,
		jobs:               jobsSvc,
		stuckDeletingAfter: stuck,
		batch:              batch,
		log:                cfg.Log,
	}
}

// Reconcile recovers stale leases, marks ready-without-chunks as failed,
// and re-enqueues delete jobs for stuck deleting documents.
func (r *Reconciler) Reconcile(ctx context.Context) (ReconcileResult, error) {
	var out ReconcileResult
	if r == nil || r.db == nil || r.jobs == nil {
		return out, nil
	}

	n, err := r.jobs.RecoverStale(ctx)
	if err != nil {
		return out, err
	}
	out.StaleRecovered = n

	ready, err := r.db.ListReadyDocumentsMissingChunks(ctx, r.batch)
	if err != nil {
		return out, err
	}
	for _, doc := range ready {
		if err := r.db.UpdateDocumentStatus(ctx, doc.OrgID, doc.ID, "failed", "ready"); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return out, err
		}
		out.ReadyMarkedFailed++
		if r.log != nil {
			r.log.Info("reconcile marked ready document failed (no chunks)",
				"org_id", doc.OrgID, "document_id", doc.ID)
		}
	}

	cutoff := time.Now().UTC().Add(-r.stuckDeletingAfter)
	stuck, err := r.db.ListStuckDeletingDocuments(ctx, cutoff, r.batch)
	if err != nil {
		return out, err
	}
	for _, doc := range stuck {
		if _, err := r.jobs.Enqueue(ctx, doc.OrgID, doc.ID, jobs.OperationDelete, nil); err != nil {
			return out, err
		}
		out.DeleteRequeued++
		if r.log != nil {
			r.log.Info("reconcile requeued stuck delete",
				"org_id", doc.OrgID, "document_id", doc.ID)
		}
	}

	return out, nil
}
