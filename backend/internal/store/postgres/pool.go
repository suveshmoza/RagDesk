package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OpenPool creates a process-lifetime connection pool. Errors never include the DSN.
func OpenPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, fmt.Errorf("database url is empty")
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid database url")
	}

	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnIdleTime = 5 * time.Minute
	// Statement text only. Query arguments are omitted so values never become span attributes.
	cfg.ConnConfig.Tracer = otelpgx.NewTracer()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("database unreachable")
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed")
	}

	return pool, nil
}

// PingPool checks an existing pool. When requireVector is true, verifies pgvector is available.
func PingPool(ctx context.Context, pool *pgxpool.Pool, requireVector bool) error {
	if pool == nil {
		return fmt.Errorf("database ping failed")
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("database ping failed")
	}

	if !requireVector {
		return nil
	}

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
	return nil
}
