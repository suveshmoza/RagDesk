package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/suveshmoza/ragdesk/backend/internal/app"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := observability.NewLogger(cfg.LogLevel)
	workerID := cfg.Ingest.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
	}
	log.Info("starting ingest worker", "worker_id", workerID, "config", cfg.Redacted())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.RunWorker(ctx, cfg, log); err != nil {
		log.Error("worker stopped", "err", err)
		os.Exit(1)
	}
}
