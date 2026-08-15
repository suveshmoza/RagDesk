package store_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

func TestMapErrorNil(t *testing.T) {
	if store.MapError(nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestMapErrorNoRows(t *testing.T) {
	if !errors.Is(store.MapError(pgx.ErrNoRows), store.ErrNotFound) {
		t.Fatal("expected ErrNotFound")
	}
}

func TestMapErrorUniqueViolation(t *testing.T) {
	err := store.MapError(&pgconn.PgError{Code: "23505", Message: "duplicate key"})
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("leaked driver text: %s", err.Error())
	}
}

func TestMapErrorForeignKey(t *testing.T) {
	err := store.MapError(&pgconn.PgError{Code: "23503", Message: "fk violation"})
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestMapErrorGenericStripsDriverText(t *testing.T) {
	raw := errors.New("ERROR: syntax error at SELECT * FROM secrets (SQLSTATE 42601)")
	err := store.MapError(raw)
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "SELECT") || strings.Contains(err.Error(), "42601") {
		t.Fatalf("leaked SQL/driver text: %s", err.Error())
	}
	if err.Error() != "database error" {
		t.Fatalf("got %q", err.Error())
	}
}
