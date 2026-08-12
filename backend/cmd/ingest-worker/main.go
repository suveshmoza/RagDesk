package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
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
	log.Info("worker idle; ingestion pipeline lands in a later phase")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	log.Info("shutdown signal", "signal", sig.String())
	log.Info("shutdown complete")
}
