package dashboard_test

import (
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
)

func TestParseRangeDefaults(t *testing.T) {
	now := time.Date(2026, 9, 24, 15, 0, 0, 0, time.UTC)
	rng, err := dashboard.ParseRange("", "", "", now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if rng.TZ.String() != "UTC" {
		t.Fatalf("tz=%s", rng.TZ)
	}
	if !rng.To.Equal(now.UTC()) {
		t.Fatalf("to=%v want %v", rng.To, now.UTC())
	}
	wantFrom := now.AddDate(0, 0, -7).UTC()
	if !rng.From.Equal(wantFrom) {
		t.Fatalf("from=%v want %v", rng.From, wantFrom)
	}
}

func TestParseRangeDateOnlyInTimezone(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 24, 12, 0, 0, 0, loc)
	rng, err := dashboard.ParseRange("2026-09-01", "2026-09-03", "America/New_York", now, 90)
	if err != nil {
		t.Fatal(err)
	}
	fromLocal := time.Date(2026, 9, 1, 0, 0, 0, 0, loc)
	toLocal := time.Date(2026, 9, 4, 0, 0, 0, 0, loc) // exclusive end of 09-03
	if !rng.From.Equal(fromLocal.UTC()) || !rng.To.Equal(toLocal.UTC()) {
		t.Fatalf("from=%v to=%v", rng.From, rng.To)
	}
}

func TestParseRangeRejectsTooWide(t *testing.T) {
	now := time.Date(2026, 9, 24, 0, 0, 0, 0, time.UTC)
	_, err := dashboard.ParseRange("2026-01-01", "2026-09-01", "UTC", now, 90)
	if err == nil {
		t.Fatal("expected range error")
	}
}

func TestParseRangeRejectsBadTZ(t *testing.T) {
	_, err := dashboard.ParseRange("", "", "Not/AZone", time.Now(), 90)
	if err == nil {
		t.Fatal("expected tz error")
	}
}
