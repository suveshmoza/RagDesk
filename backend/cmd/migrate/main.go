package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/suveshmoza/ragdesk/backend/internal/migrate"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, redact(err, os.Getenv("DATABASE_URL")))
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd != "up" && cmd != "down" {
		return fmt.Errorf("usage: migrate [up|down]")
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
		return fmt.Errorf("migrate %s: %w", cmd, err)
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

func redact(err error, secret string) error {
	if err == nil {
		return nil
	}
	if secret == "" || !strings.Contains(err.Error(), secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), secret, "[redacted]"))
}
