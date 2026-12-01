package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/app"
	"github.com/suveshmoza/ragdesk/backend/internal/bootstrap"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/eval"
	"github.com/suveshmoza/ragdesk/backend/internal/migrate"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/authrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/documentrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/seed"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub, args := os.Args[1], os.Args[2:]
	var err error
	switch sub {
	case "serve", "api":
		err = runServe()
	case "worker":
		err = runWorker()
	case "migrate":
		err = runMigrate(args)
	case "bootstrap":
		err = runBootstrap()
	case "seed":
		err = runSeed()
	case "eval":
		err = eval.CLI(args)
	case "help", "-h", "--help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", sub)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func runServe() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := observability.NewLogger(cfg.LogLevel)
	log.Info("starting api", "config", cfg.Redacted())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return app.RunAPI(ctx, cfg, log)
}

func runWorker() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := observability.NewLogger(cfg.LogLevel)
	workerID := cfg.Ingest.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
	}
	log.Info("starting ingest worker", "worker_id", workerID, "config", cfg.Redacted())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return app.RunWorker(ctx, cfg, log)
}

func runMigrate(args []string) error {
	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd != "up" && cmd != "down" {
		return fmt.Errorf("usage: ragdesk migrate [up|down]")
	}
	dbURL := os.Getenv("DATABASE_URL")
	var (
		result migrate.Result
		err    error
	)
	switch cmd {
	case "up":
		result, err = migrate.Up(dbURL)
	case "down":
		result, err = migrate.Down(dbURL)
	}
	if err != nil {
		return redact(fmt.Errorf("migrate %s: %w", cmd, err), dbURL)
	}
	switch {
	case result.NilVersion:
		fmt.Println("migrate: no version applied")
	case result.Dirty:
		fmt.Printf("migrate: version %d (dirty)\n", result.Version)
	case result.NoChange && cmd == "up":
		fmt.Printf("migrate: already at version %d\n", result.Version)
	case cmd == "down":
		fmt.Printf("migrate: reverted to version %d\n", result.Version)
	default:
		fmt.Printf("migrate: applied, now at version %d\n", result.Version)
	}
	return nil
}

func runBootstrap() error {
	cfg, err := config.LoadBootstrap()
	if err != nil {
		return err
	}
	openCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := postgres.OpenPool(openCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	runCtx, runCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer runCancel()
	result, err := bootstrap.Run(runCtx, postgres.NewStore(pool), cfg)
	if err != nil {
		if errors.Is(err, bootstrap.ErrAlreadyBootstrapped) {
			return fmt.Errorf("bootstrap already completed")
		}
		return err
	}
	fmt.Printf("bootstrap complete\n")
	fmt.Printf("  org_id:      %s\n", result.OrgID)
	fmt.Printf("  org_slug:    %s\n", result.OrgSlug)
	fmt.Printf("  admin_email: %s\n", result.AdminEmail)
	fmt.Println("remove BOOTSTRAP_TOKEN from .env before deploying")
	return nil
}

func runSeed() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	slug := strings.TrimSpace(os.Getenv("SEED_ORG_SLUG"))
	if slug == "" {
		slug = strings.TrimSpace(os.Getenv("BOOTSTRAP_ORG_SLUG"))
	}
	if slug == "" {
		slug = "local"
	}
	dataDir := strings.TrimSpace(os.Getenv("SEED_DATA_DIR"))
	if dataDir == "" {
		dataDir = defaultSeedDataDir()
	}
	openCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := postgres.OpenPool(openCtx, cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	runCtx, runCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer runCancel()
	store := postgres.NewStore(pool)
	queries := store.Queries()
	docs := document.NewService(documentrepo.NewDocumentRepository(queries), document.JobsFrom(store.Jobs())).
		WithTx(documentrepo.NewTxRunner(store))
	orgs := authrepo.NewRepository(queries)
	res, err := seed.Run(runCtx, orgs, docs, seed.Options{DataDir: dataDir, OrgSlug: slug})
	if err != nil {
		return err
	}
	fmt.Printf("seed complete\n")
	fmt.Printf("  org_slug:  %s\n", res.OrgSlug)
	fmt.Printf("  org_id:    %s\n", res.OrgID)
	fmt.Printf("  processed: %d\n", res.Processed)
	fmt.Printf("  inserted:  %d\n", res.Inserted)
	fmt.Printf("  skipped:   %d\n", res.Skipped)
	fmt.Printf("  enqueued:  %d\n", res.Enqueued)
	fmt.Println("index jobs are queued; ensure the ingest worker is running")
	return nil
}

func defaultSeedDataDir() string {
	candidates := []string{"seed-data", filepath.Join("..", "seed-data")}
	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if st, err := os.Stat(filepath.Join(abs, "docs")); err == nil && st.IsDir() {
			return abs
		}
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			return abs
		}
	}
	return "seed-data"
}

func redact(err error, secret string) error {
	if err == nil || secret == "" || !strings.Contains(err.Error(), secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), secret, "[redacted]"))
}

func usage() {
	fmt.Fprintf(os.Stderr, `ragdesk — RagDesk operator CLI

Usage:
  ragdesk <command> [args]

Commands:
  serve|api    run the HTTP API
  worker       run the ingest worker
  migrate      apply or revert migrations (args: up|down)
  bootstrap    create the first admin
  seed         load sample documents
  eval         run the offline eval suite
`)
}
