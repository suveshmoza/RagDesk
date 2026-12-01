package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/authrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/documentrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/seed"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run() error {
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

	res, err := seed.Run(runCtx, orgs, docs, seed.Options{
		DataDir: dataDir,
		OrgSlug: slug,
	})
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
	// Prefer repo-root seed-data when run from backend/ via `go run`.
	candidates := []string{
		"seed-data",
		filepath.Join("..", "seed-data"),
	}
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
