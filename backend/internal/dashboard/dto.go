package dashboard

type errorResponse struct {
	Error string `json:"error"`
}

type rangeResponse struct {
	From string `json:"from"`
	To   string `json:"to"`
	TZ   string `json:"tz"`
}

type summaryResponse struct {
	Range        rangeResponse    `json:"range"`
	GeneratedAt  string           `json:"generated_at"`
	MinSample    int64            `json:"min_sample"`
	Privacy      summaryPrivacy   `json:"privacy"`
	QueryVolume  volumeResponse   `json:"query_volume"`
	Feedback     feedbackResponse `json:"feedback"`
	Abstention   abstainResponse  `json:"abstention"`
	Latency      latencyResponse  `json:"latency"`
	CostEstimate costResponse     `json:"cost_estimate"`
}

type summaryPrivacy struct {
	ExcludesEvalOrigin bool   `json:"excludes_eval_origin"`
	Note               string `json:"note"`
}

type volumeResponse struct {
	Total     int64 `json:"total"`
	Completed int64 `json:"completed"`
	Failed    int64 `json:"failed"`
	Cancelled int64 `json:"cancelled"`
	Streaming int64 `json:"streaming"`
	Abstained int64 `json:"abstained"`
	Answered  int64 `json:"answered"`
}

type feedbackResponse struct {
	RatedCount       int64    `json:"rated_count"`
	ThumbsUp         int64    `json:"thumbs_up"`
	ThumbsDown       int64    `json:"thumbs_down"`
	ThumbsUpRate     *float64 `json:"thumbs_up_rate"`
	SufficientSample bool     `json:"sufficient_sample"`
}

type abstainResponse struct {
	CompletedCount   int64    `json:"completed_count"`
	AbstainedCount   int64    `json:"abstained_count"`
	AbstentionRate   *float64 `json:"abstention_rate"`
	SufficientSample bool     `json:"sufficient_sample"`
}

type latencyResponse struct {
	SampleCount int64    `json:"sample_count"`
	P50Ms       *float64 `json:"p50_ms"`
	P95Ms       *float64 `json:"p95_ms"`
	AvgMs       *float64 `json:"avg_ms"`
}

type costResponse struct {
	PromptTokens       int64   `json:"prompt_tokens"`
	CompletionTokens   int64   `json:"completion_tokens"`
	EstimatedUSD       float64 `json:"estimated_usd"`
	PromptUSDPer1M     float64 `json:"prompt_usd_per_1m"`
	CompletionUSDPer1M float64 `json:"completion_usd_per_1m"`
	Note               string  `json:"note"`
}

type seriesResponse struct {
	Range     rangeResponse `json:"range"`
	Bucket    string        `json:"bucket"`
	MinSample int64         `json:"min_sample"`
	Points    []seriesPoint `json:"points"`
}

type seriesPoint struct {
	BucketStart      string   `json:"bucket_start"`
	RatedCount       int64    `json:"rated_count"`
	ThumbsUp         int64    `json:"thumbs_up"`
	ThumbsDown       int64    `json:"thumbs_down"`
	ThumbsUpRate     *float64 `json:"thumbs_up_rate"`
	SufficientSample bool     `json:"sufficient_sample"`
}

type gapsResponse struct {
	Range      rangeResponse `json:"range"`
	Items      []gapItem     `json:"items"`
	Privacy    gapsPrivacy   `json:"privacy"`
	NextOffset *int          `json:"next_offset,omitempty"`
}

type gapsPrivacy struct {
	RawQuestionsAdminOnly bool   `json:"raw_questions_admin_only"`
	Note                  string `json:"note"`
}

type gapItem struct {
	Fingerprint      string  `json:"fingerprint"`
	QueryCount       int64   `json:"query_count"`
	ThumbsDown       int64   `json:"thumbs_down"`
	AbstainedCount   int64   `json:"abstained_count"`
	AvgAnswerability float64 `json:"avg_answerability"`
	LastSeenAt       string  `json:"last_seen_at"`
	ExampleQuestion  *string `json:"example_question,omitempty"`
}
