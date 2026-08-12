package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ping opens a short-lived pool connection and verifies Postgres responds.
// When requireVector is true, also checks that the vector extension is available
// (installed or installable by a superuser — we only probe pg_available_extensions /
// pg_extension, never emit the DSN).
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
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("database ping failed")
	}

	if requireVector {
		var ok bool
		err := pool.QueryRow(pingCtx, `
			SELECT EXISTS (
				SELECT 1 FROM pg_extension WHERE extname = 'vector'
			) OR EXISTS (
				SELECT 1 FROM pg_available_extensions WHERE name = 'vector'
			)
		`).Scan(&ok)
		if err != nil {
			return fmt.Errorf("vector extension check failed")
		}
		if !ok {
			return fmt.Errorf("pgvector extension is not available")
		}
	}

	return nil
}
