package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const (
	claimLease   = time.Minute
	idlePoll     = 2 * time.Second
	staleEvery   = 30 * time.Second
	claimTimeout = 15 * time.Second
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := observability.NewLogger(cfg.LogLevel)
	workerID := cfg.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
	}
	log.Info("starting ingest worker", "worker_id", workerID, "config", cfg.Redacted())

	openCtx, openCancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.OpenPool(openCtx, cfg.DatabaseURL)
	openCancel()
	if err != nil {
		log.Error("database pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	svc := jobs.NewService(postgres.NewStore(pool))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Info("shutdown signal", "signal", sig.String())
		cancel()
	}()

	log.Info("worker loop running; ingest pipeline lands in a later phase")
	runLoop(ctx, log, svc, workerID)
	log.Info("shutdown complete")
}

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

func runLoop(ctx context.Context, log logger, svc *jobs.Service, workerID string) {
	lastStale := time.Time{}

	for {
		if ctx.Err() != nil {
			return
		}

		if time.Since(lastStale) >= staleEvery {
			recoverCtx, recoverCancel := context.WithTimeout(ctx, claimTimeout)
			n, err := svc.RecoverStale(recoverCtx)
			recoverCancel()
			lastStale = time.Now()
			if err != nil && !errors.Is(err, context.Canceled) {
				log.Error("recover stale jobs", "err", err)
			} else if n > 0 {
				log.Info("recovered stale jobs", "count", n)
			}
		}

		claimCtx, claimCancel := context.WithTimeout(ctx, claimTimeout)
		job, err := svc.Claim(claimCtx, workerID, claimLease)
		claimCancel()
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				log.Error("claim job", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(idlePoll):
			}
			continue
		}

		log.Info("claimed job", "job_id", job.ID, "org_id", job.OrgID, "operation", job.Operation)
		completeCtx, completeCancel := context.WithTimeout(ctx, claimTimeout)
		err = svc.Complete(completeCtx, job.ID, workerID)
		completeCancel()
		if err != nil {
			log.Error("complete job", "err", err, "job_id", job.ID)
		} else {
			log.Info("completed job (no ingest yet)", "job_id", job.ID)
		}
	}
}
