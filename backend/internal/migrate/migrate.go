package migrate

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/suveshmoza/ragdesk/backend/migrations"
)

// Result describes what a migrate command did.
type Result struct {
	Version uint
	Dirty   bool
	NoChange bool
	NilVersion bool
}

// Up applies all pending migrations from the embedded filesystem.
func Up(databaseURL string) (Result, error) {
	return run(databaseURL, func(m *migrate.Migrate) error { return m.Up() })
}

// Down reverts one migration.
func Down(databaseURL string) (Result, error) {
	return run(databaseURL, func(m *migrate.Migrate) error { return m.Steps(-1) })
}

func run(databaseURL string, op func(*migrate.Migrate) error) (Result, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return Result{}, fmt.Errorf("DATABASE_URL is required")
	}
	src, err := iofs.New(migrations.Files, ".")
	if err != nil {
		return Result{}, fmt.Errorf("embed migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, databaseURLForMigrate(databaseURL))
	if err != nil {
		return Result{}, fmt.Errorf("initialize migrate: %w", err)
	}
	defer m.Close()

	err = op(m)
	noChange := errors.Is(err, migrate.ErrNoChange)
	if err != nil && !noChange {
		return Result{}, err
	}

	version, dirty, verr := m.Version()
	out := Result{NoChange: noChange, Dirty: dirty}
	if errors.Is(verr, migrate.ErrNilVersion) {
		out.NilVersion = true
		return out, nil
	}
	if verr != nil {
		return Result{}, fmt.Errorf("migrate version: %w", verr)
	}
	out.Version = version
	return out, nil
}

func databaseURLForMigrate(raw string) string {
	switch {
	case strings.HasPrefix(raw, "postgres://"):
		return "pgx5://" + strings.TrimPrefix(raw, "postgres://")
	case strings.HasPrefix(raw, "postgresql://"):
		return "pgx5://" + strings.TrimPrefix(raw, "postgresql://")
	default:
		return raw
	}
}
