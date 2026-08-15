package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, redact(err, os.Getenv("DATABASE_URL")))
		os.Exit(1)
	}
}

func run(args []string) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = defaultMigrationsDir()
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("migrations dir: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return fmt.Errorf("migrations dir not found: %s", abs)
	}

	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}

	if cmd != "up" && cmd != "down" {
		return fmt.Errorf("usage: migrate [up|down]")
	}

	m, err := migrate.New("file://"+filepath.ToSlash(abs), migrateDatabaseURL(dbURL))
	if err != nil {
		return fmt.Errorf("initialize migrate: %w", err)
	}
	defer m.Close()

	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	}
	noChange := errors.Is(err, migrate.ErrNoChange)
	if err != nil && !noChange {
		return fmt.Errorf("migrate %s: %w", cmd, err)
	}

	version, dirty, verr := m.Version()
	if verr != nil && !errors.Is(verr, migrate.ErrNilVersion) {
		return fmt.Errorf("migrate version: %w", verr)
	}

	switch {
	case errors.Is(verr, migrate.ErrNilVersion):
		fmt.Println("migrate: no version applied")
	case dirty:
		fmt.Printf("migrate: version %d (dirty)\n", version)
	case noChange && cmd == "up":
		fmt.Printf("migrate: already at version %d\n", version)
	case cmd == "down":
		fmt.Printf("migrate: reverted to version %d\n", version)
	default:
		fmt.Printf("migrate: applied, now at version %d\n", version)
	}
	return nil
}

func defaultMigrationsDir() string {
	if _, err := os.Stat("backend/migrations"); err == nil {
		return "backend/migrations"
	}
	return "migrations"
}

func migrateDatabaseURL(raw string) string {
	switch {
	case strings.HasPrefix(raw, "postgres://"):
		return "pgx5://" + strings.TrimPrefix(raw, "postgres://")
	case strings.HasPrefix(raw, "postgresql://"):
		return "pgx5://" + strings.TrimPrefix(raw, "postgresql://")
	default:
		return raw
	}
}

func redact(err error, secret string) error {
	if err == nil {
		return nil
	}
	if secret == "" || !strings.Contains(err.Error(), secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), secret, "[redacted]"))
}
