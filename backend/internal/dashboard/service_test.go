package dashboard

import (
	"context"
	"encoding/json/v2"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeRepo struct {
	summary Summary
	totals  FeedbackTotals
	gaps    []Gap
	limit   int
}

func (f *fakeRepo) LiveSummary(context.Context, uuid.UUID, time.Time, time.Time) (Summary, error) {
	return f.summary, nil
}

func (f *fakeRepo) FeedbackTotals(context.Context, uuid.UUID, time.Time, time.Time) (FeedbackTotals, error) {
	return f.totals, nil
}

func (f *fakeRepo) FeedbackSeries(context.Context, uuid.UUID, time.Time, time.Time, string) ([]FeedbackBucket, error) {
	return nil, nil
}

func (f *fakeRepo) KnowledgeGaps(_ context.Context, _ uuid.UUID, _, _ time.Time, _ float64, _, limit int) ([]Gap, error) {
	f.limit = limit
	return f.gaps, nil
}

func testRange() Range {
	return Range{
		From: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC),
		TZ:   time.UTC,
	}
}

func TestSummaryHidesRateAndLatencyBelowSample(t *testing.T) {
	repo := &fakeRepo{
		summary: Summary{QueryCompleted: 2, AbstainedCount: 1},
		totals:  FeedbackTotals{RatedCount: 2, ThumbsUp: 1, ThumbsDown: 1},
	}
	svc := NewService(repo, Options{MinSample: 10})
	got, err := svc.Summary(context.Background(), uuid.New(), testRange())
	if err != nil {
		t.Fatal(err)
	}
	if got.Feedback.ThumbsUpRate != nil || got.Feedback.SufficientSample {
		t.Fatalf("rate %#v sufficient %v", got.Feedback.ThumbsUpRate, got.Feedback.SufficientSample)
	}
	if got.Latency.P50Ms != nil || got.Latency.P95Ms != nil || got.Latency.AvgMs != nil {
		t.Fatalf("latency %+v", got.Latency)
	}
	raw, err := json.Marshal(got.Latency)
	if err != nil {
		t.Fatal(err)
	}
	var latency map[string]any
	if err := json.Unmarshal(raw, &latency); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"p50_ms", "p95_ms", "avg_ms"} {
		if latency[key] != nil {
			t.Fatalf("%s = %#v", key, latency[key])
		}
	}
}

func TestKnowledgeGapsHidesQuestionForMembers(t *testing.T) {
	seen := time.Date(2026, 10, 2, 3, 4, 5, 0, time.UTC)
	repo := &fakeRepo{gaps: []Gap{{
		Fingerprint:     "fp",
		QueryCount:      3,
		ThumbsDown:      2,
		ExampleQuestion: "what is the refund policy",
		LastSeenAt:      seen,
	}}}
	svc := NewService(repo, Options{MinSample: 10, LowAnswerability: 0.35})
	got, err := svc.KnowledgeGaps(context.Background(), uuid.New(), testRange(), 20, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].ExampleQuestion != nil {
		t.Fatalf("member item %+v", got.Items)
	}
	if got.NextOffset != nil {
		t.Fatalf("next_offset %v", *got.NextOffset)
	}
}

func TestKnowledgeGapsShowsQuestionAndNextOffset(t *testing.T) {
	seen := time.Date(2026, 10, 2, 3, 4, 5, 0, time.UTC)
	repo := &fakeRepo{gaps: []Gap{
		{Fingerprint: "a", ExampleQuestion: "first question", LastSeenAt: seen},
		{Fingerprint: "b", ExampleQuestion: "second question", LastSeenAt: seen},
	}}
	svc := NewService(repo, Options{MinSample: 10})
	got, err := svc.KnowledgeGaps(context.Background(), uuid.New(), testRange(), 1, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 2 {
		t.Fatalf("fetched %d", repo.limit)
	}
	if len(got.Items) != 1 || got.Items[0].ExampleQuestion == nil || *got.Items[0].ExampleQuestion != "first question" {
		t.Fatalf("admin item %+v", got.Items)
	}
	if got.NextOffset == nil || *got.NextOffset != 6 {
		t.Fatalf("next_offset %#v", got.NextOffset)
	}
}
