package ingestion_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

func TestCanonicalForHashNormalizesNewlinesAndBOM(t *testing.T) {
	got, err := ingestion.CanonicalForHash([]byte("\xEF\xBB\xBFhello\r\nworld\r!"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello\nworld\n!" {
		t.Fatalf("got %q", got)
	}
	a := ingestion.ContentHash(got)
	b := ingestion.ContentHash("hello\nworld\n!")
	if a != b || a == "" {
		t.Fatalf("hash mismatch %s vs %s", a, b)
	}
}

func TestCanonicalForHashRejectsInvalidUTF8(t *testing.T) {
	_, err := ingestion.CanonicalForHash([]byte{0xff, 0xfe, 0xfd})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCanonicalForHashRejectsEmpty(t *testing.T) {
	_, err := ingestion.CanonicalForHash([]byte("\xEF\xBB\xBF\n\n  "))
	if err != ingestion.ErrEmptyContent {
		t.Fatalf("got %v", err)
	}
}
