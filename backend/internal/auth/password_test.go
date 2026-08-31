package auth_test

import (
	"strings"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

func TestHashPasswordVerifyRoundTrip(t *testing.T) {
	encoded, err := auth.HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=1,p=4$") {
		t.Fatalf("unexpected prefix: %s", encoded)
	}
	if !auth.VerifyPassword(encoded, "correct-horse-battery") {
		t.Fatal("VerifyPassword should succeed")
	}
}

func TestVerifyPasswordWrongPlain(t *testing.T) {
	encoded, err := auth.HashPassword("secret-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if auth.VerifyPassword(encoded, "wrong-password") {
		t.Fatal("VerifyPassword should fail for wrong password")
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	if auth.VerifyPassword("not-a-hash", "secret-password") {
		t.Fatal("expected malformed hash to fail")
	}
}
