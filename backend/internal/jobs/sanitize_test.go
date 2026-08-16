package jobs

import (
	"errors"
	"strings"
	"testing"
	"time"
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

func TestBackoffIncreasesWithAttempt(t *testing.T) {
	a := backoffWithJitter(1, time.Second, time.Minute)
	b := backoffWithJitter(4, time.Second, time.Minute)
	if a < 800*time.Millisecond || a > 1200*time.Millisecond {
		t.Fatalf("attempt 1 delay %s", a)
	}
	if b <= a {
		t.Fatalf("expected later attempt larger: %s vs %s", b, a)
	}
	if b > time.Minute {
		t.Fatalf("exceeded cap: %s", b)
	}
}

func TestTransitionRecoverStale(t *testing.T) {
	next, err := Transition(StatusRunning, EventRecoverStale)
	if err != nil {
		t.Fatal(err)
	}
	if next != StatusRetrying {
		t.Fatalf("got %s", next)
	}
}
