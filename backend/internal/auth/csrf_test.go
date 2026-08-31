package auth_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

func TestNewCSRFTokenUnique(t *testing.T) {
	a, err := auth.NewCSRFToken()
	if err != nil {
		t.Fatalf("NewCSRFToken: %v", err)
	}
	b, err := auth.NewCSRFToken()
	if err != nil {
		t.Fatalf("NewCSRFToken: %v", err)
	}
	if a == "" || b == "" {
		t.Fatal("expected non-empty CSRF tokens")
	}
	if a == b {
		t.Fatal("expected unique CSRF tokens")
	}
}

func TestValidCSRF(t *testing.T) {
	const token = "csrf-token-value-12345678901234567890"
	if !auth.ValidCSRF(token, token) {
		t.Fatal("matching cookie and header should be valid")
	}
	if auth.ValidCSRF(token, "wrong") {
		t.Fatal("mismatched header should be invalid")
	}
	if auth.ValidCSRF("", token) {
		t.Fatal("empty cookie should be invalid")
	}
	if auth.ValidCSRF(token, "") {
		t.Fatal("empty header should be invalid")
	}
}
