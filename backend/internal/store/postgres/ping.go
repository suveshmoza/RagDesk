package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ping opens a short-lived pool and verifies Postgres responds.
// Prefer OpenPool + PingPool in long-running processes.
func Ping(ctx context.Context, databaseURL string, requireVector bool) error {
	if strings.TrimSpace(databaseURL) == "" {
		return fmt.Errorf("database url is empty")
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("invalid database url")
	}
	cfg.MaxConns = 1
	cfg.MinConns = 0

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return fmt.Errorf("database unreachable")
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return PingPool(pingCtx, pool, requireVector)
}
