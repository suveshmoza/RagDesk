package jobs

import (
	"errors"
	"strings"
	"testing"
)

func TestSanitizeErrorStripsSecrets(t *testing.T) {
	got := sanitizeError(errors.New("openai: sk-secret failed"))
	if strings.Contains(got, "sk-secret") {
		t.Fatalf("leaked secret: %s", got)
	}
	if got != "job failed" {
		t.Fatalf("got %q", got)
	}
}

func TestSanitizeErrorKeepsSafeText(t *testing.T) {
	got := sanitizeError(errors.New("embed timeout"))
	if got != "embed timeout" {
		t.Fatalf("got %q", got)
	}
}
