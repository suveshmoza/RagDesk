package ingestion

import (
	"testing"

	"github.com/google/uuid"
)

func TestDeterministicChunkIDStable(t *testing.T) {
	org := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	doc := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	a := DeterministicChunkID(org, doc, "heading-v1", "hash1", 0)
	b := DeterministicChunkID(org, doc, "heading-v1", "hash1", 0)
	if a != b {
		t.Fatalf("unstable id: %s vs %s", a, b)
	}
	c := DeterministicChunkID(org, doc, "heading-v1", "hash2", 0)
	if a == c {
		t.Fatal("content change must change id")
	}
	d := DeterministicChunkID(org, doc, "heading-v1", "hash1", 1)
	if a == d {
		t.Fatal("index change must change id")
	}
}
