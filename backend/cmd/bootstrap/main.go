package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/bootstrap"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run() error {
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
		if errors.Is(err, bootstrap.ErrInvalidToken) {
			return fmt.Errorf("invalid bootstrap token")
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
