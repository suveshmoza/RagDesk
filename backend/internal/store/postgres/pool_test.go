package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestOpenPoolEmptyURL(t *testing.T) {
	_, err := postgres.OpenPool(context.Background(), "")
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("leaked url: %s", err.Error())
	}
}

func TestOpenPoolInvalidURL(t *testing.T) {
	_, err := postgres.OpenPool(context.Background(), "://not-a-dsn")
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "invalid database url" {
		t.Fatalf("got %q", err.Error())
	}
	if strings.Contains(err.Error(), "postgres://") || strings.Contains(err.Error(), "supersecret") {
		t.Fatalf("leaked secret: %s", err.Error())
	}
}

func TestOpenPoolDoesNotEchoDSNOnUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	dsn := "postgres://user:supersecret@127.0.0.1:1/ragdesk?sslmode=disable"
	_, err := postgres.OpenPool(ctx, dsn)
	if err == nil {
		t.Fatal("expected unreachable error")
	}
	if strings.Contains(err.Error(), "supersecret") || strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("leaked dsn: %s", err.Error())
	}
}
