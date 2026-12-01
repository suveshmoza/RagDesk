package dashboard

import "time"

type Summary struct {
	QueryTotal         int64
	QueryCompleted     int64
	QueryFailed        int64
	QueryCancelled     int64
	QueryStreaming     int64
	AbstainedCount     int64
	AnsweredCount      int64
	PromptTokens       int64
	CompletionTokens   int64
	LatencySampleCount int64
	LatencyP50Ms       float64
	LatencyP95Ms       float64
	LatencyAvgMs       float64
}

type FeedbackTotals struct {
	RatedCount int64
	ThumbsUp   int64
	ThumbsDown int64
}

type FeedbackBucket struct {
	BucketStart time.Time
	RatedCount  int64
	ThumbsUp    int64
	ThumbsDown  int64
}

type Gap struct {
	Fingerprint      string
	QueryCount       int64
	ThumbsDown       int64
	AbstainedCount   int64
	AvgAnswerability float64
	LastSeenAt       time.Time
	ExampleQuestion  string
}
