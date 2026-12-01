package embed_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embed"
)

func TestNormalizeOrigin(t *testing.T) {
	got, err := embed.NormalizeOrigin("https://docs.example.com/path")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://docs.example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestOriginAllowed(t *testing.T) {
	allowed := []string{"https://docs.example.com", "http://localhost:3000"}
	if !embed.OriginAllowed(allowed, "https://docs.example.com/") {
		t.Fatal("expected allow")
	}
	if embed.OriginAllowed(allowed, "https://evil.example.com") {
		t.Fatal("expected deny")
	}
}

func TestHashRoundTrip(t *testing.T) {
	raw, hash, prefix, err := embed.NewRawToken()
	if err != nil {
		t.Fatal(err)
	}
	if prefix == "" || len(prefix) > 12 {
		t.Fatalf("bad prefix %q", prefix)
	}
	if embed.HashRawToken(raw) != hash {
		t.Fatal("hash mismatch")
	}
}
