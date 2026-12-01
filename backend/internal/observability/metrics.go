package observability

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Bounded Prometheus label values. user_id, query_id, job_id, org_id, and raw paths are not labels.
const (
	OutcomeAnswered  = "answered"
	OutcomeAbstained = "abstained"
	OutcomeCancelled = "cancelled"
	OutcomeError     = "error"
)

var latencyBuckets = []float64{.05, .1, .25, .5, 1, 2, 4, 8, 15, 30, 60, 120}

// Metrics holds the process instruments.
type Metrics struct {
	HTTPRequests           *prometheus.CounterVec
	HTTPDuration           *prometheus.HistogramVec
	QueryDuration          *prometheus.HistogramVec
	QueryTTFT              prometheus.Histogram
	ProviderCalls          *prometheus.CounterVec
	ProviderDuration       *prometheus.HistogramVec
	Tokens                 *prometheus.CounterVec
	EstimatedCost          *prometheus.CounterVec
	IngestionJobs          *prometheus.CounterVec
	IngestionDuration      *prometheus.HistogramVec
	IngestionStageDuration *prometheus.HistogramVec
	IngestionRetries       *prometheus.CounterVec
	QueueDepth             *prometheus.GaugeVec
	QueueOldestAge         prometheus.Gauge
	RetrievalHits          prometheus.Counter
	RetrievalSelected      prometheus.Counter
	RetrievalEmpty         prometheus.Counter

	collectors []prometheus.Collector
}

// DefaultMetrics is registered on the default Prometheus gatherer.
var DefaultMetrics = NewMetrics(prometheus.DefaultRegisterer)

// NewMetrics registers instruments on reg. reg may be nil to build descriptors without publishing.
func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_http_requests_total",
			Help: "HTTP requests by method, route template, and status.",
		}, []string{"method", "route", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ragdesk_http_request_duration_seconds",
			Help:    "HTTP request latency by method and route template.",
			Buckets: latencyBuckets,
		}, []string{"method", "route"}),
		QueryDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ragdesk_query_duration_seconds",
			Help:    "Query handling latency by outcome.",
			Buckets: latencyBuckets,
		}, []string{"outcome"}),
		QueryTTFT: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "ragdesk_query_time_to_first_token_seconds",
			Help:    "Time from query start until the first token is written.",
			Buckets: latencyBuckets,
		}),
		ProviderCalls: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_provider_calls_total",
			Help: "Embedding, vector, and LLM calls.",
		}, []string{"kind", "provider", "operation", "result"}),
		ProviderDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ragdesk_provider_duration_seconds",
			Help:    "Provider call latency.",
			Buckets: latencyBuckets,
		}, []string{"kind", "provider", "operation", "result"}),
		Tokens: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_tokens_total",
			Help: "Prompt and completion tokens. Local models are counted with zero cost.",
		}, []string{"provider", "model", "direction"}),
		EstimatedCost: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_estimated_cost_usd_total",
			Help: "Estimated generation cost in USD from configured per-million token rates.",
		}, []string{"provider", "model"}),
		IngestionJobs: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_ingestion_jobs_total",
			Help: "Finished ingestion jobs by operation and result.",
		}, []string{"operation", "result"}),
		IngestionDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ragdesk_ingestion_duration_seconds",
			Help:    "Ingestion job duration by operation and result.",
			Buckets: []float64{.5, 1, 2, 5, 10, 30, 60, 120, 300, 600},
		}, []string{"operation", "result"}),
		IngestionStageDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ragdesk_ingestion_stage_duration_seconds",
			Help:    "Ingestion stage duration.",
			Buckets: []float64{.05, .1, .25, .5, 1, 2, 5, 10, 30, 60, 120, 300},
		}, []string{"operation", "stage"}),
		IngestionRetries: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ragdesk_ingestion_retries_total",
			Help: "Ingestion jobs scheduled for another attempt.",
		}, []string{"operation"}),
		QueueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "ragdesk_ingestion_queue_depth",
			Help: "Ingestion jobs currently in each status.",
		}, []string{"status"}),
		QueueOldestAge: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "ragdesk_ingestion_queue_oldest_age_seconds",
			Help: "Age of the oldest queued or retrying ingestion job.",
		}),
		RetrievalHits: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ragdesk_retrieval_hits_total",
			Help: "Hydrated retrieval hits considered for context selection.",
		}),
		RetrievalSelected: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ragdesk_retrieval_selected_total",
			Help: "Retrieval hits selected into the prompt context.",
		}),
		RetrievalEmpty: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ragdesk_retrieval_empty_total",
			Help: "Retrieval calls that produced zero hydrated hits.",
		}),
	}
	m.collectors = []prometheus.Collector{
		m.HTTPRequests, m.HTTPDuration, m.QueryDuration, m.QueryTTFT,
		m.ProviderCalls, m.ProviderDuration, m.Tokens, m.EstimatedCost,
		m.IngestionJobs, m.IngestionDuration, m.IngestionStageDuration, m.IngestionRetries,
		m.QueueDepth, m.QueueOldestAge,
		m.RetrievalHits, m.RetrievalSelected, m.RetrievalEmpty,
	}
	if reg != nil {
		reg.MustRegister(m.collectors...)
	}
	return m
}

// ObserveHTTP records one request. route must be a template, not a raw path.
func (m *Metrics) ObserveHTTP(method, route string, status int, elapsed time.Duration) {
	if m == nil {
		return
	}
	if route == "" {
		route = "unmatched"
	}
	if status == 0 {
		status = 200
	}
	code := strconv.Itoa(status)
	m.HTTPRequests.WithLabelValues(method, route, code).Inc()
	m.HTTPDuration.WithLabelValues(method, route).Observe(elapsed.Seconds())
}

// ObserveQuery records end-to-end query latency.
func (m *Metrics) ObserveQuery(outcome string, elapsed time.Duration) {
	if m == nil {
		return
	}
	switch outcome {
	case OutcomeAnswered, OutcomeAbstained, OutcomeCancelled, OutcomeError:
	default:
		outcome = OutcomeError
	}
	m.QueryDuration.WithLabelValues(outcome).Observe(elapsed.Seconds())
}

// ObserveProvider records one embedding, vector, or LLM call.
func (m *Metrics) ObserveProvider(kind, provider, operation string, elapsed time.Duration, err error) {
	if m == nil {
		return
	}
	result := labelResult(err)
	m.ProviderCalls.WithLabelValues(kind, provider, operation, result).Inc()
	m.ProviderDuration.WithLabelValues(kind, provider, operation, result).Observe(elapsed.Seconds())
}

// ObserveTokens adds prompt or completion tokens. direction is prompt or completion.
func (m *Metrics) ObserveTokens(provider, model, direction string, tokens int) {
	if m == nil || tokens <= 0 {
		return
	}
	if direction != "prompt" && direction != "completion" {
		direction = "prompt"
	}
	m.Tokens.WithLabelValues(provider, model, direction).Add(float64(tokens))
}

// ObserveCost adds estimated USD. Zero still creates the series when called with tokens present.
func (m *Metrics) ObserveCost(provider, model string, usd float64) {
	if m == nil || usd < 0 {
		return
	}
	m.EstimatedCost.WithLabelValues(provider, model).Add(usd)
}

// ObserveIngestion records a finished job.
func (m *Metrics) ObserveIngestion(operation, result string, elapsed time.Duration) {
	if m == nil {
		return
	}
	operation = boundedOperation(operation)
	result = boundedResult(result)
	m.IngestionJobs.WithLabelValues(operation, result).Inc()
	m.IngestionDuration.WithLabelValues(operation, result).Observe(elapsed.Seconds())
}

// ObserveIngestionStage records one pipeline stage.
func (m *Metrics) ObserveIngestionStage(operation, stage string, elapsed time.Duration) {
	if m == nil || stage == "" {
		return
	}
	m.IngestionStageDuration.WithLabelValues(boundedOperation(operation), stage).Observe(elapsed.Seconds())
}

// ObserveIngestionRetry counts a job that will run again.
func (m *Metrics) ObserveIngestionRetry(operation string) {
	if m == nil {
		return
	}
	m.IngestionRetries.WithLabelValues(boundedOperation(operation)).Inc()
}

// SetQueueDepth sets the gauge for one known status.
func (m *Metrics) SetQueueDepth(status string, depth float64) {
	if m == nil {
		return
	}
	switch status {
	case "queued", "retrying", "running", "succeeded", "dead":
	default:
		return
	}
	m.QueueDepth.WithLabelValues(status).Set(depth)
}

// SetQueueOldestAge sets the age gauge in seconds.
func (m *Metrics) SetQueueOldestAge(seconds float64) {
	if m == nil {
		return
	}
	if seconds < 0 {
		seconds = 0
	}
	m.QueueOldestAge.Set(seconds)
}

// ObserveRetrievalTotals records hydrated and selected hit counts (no org/query labels).
func (m *Metrics) ObserveRetrievalTotals(hitCount, selectedCount int) {
	if m == nil {
		return
	}
	if hitCount > 0 {
		m.RetrievalHits.Add(float64(hitCount))
	}
	if selectedCount > 0 {
		m.RetrievalSelected.Add(float64(selectedCount))
	}
	if hitCount == 0 {
		m.RetrievalEmpty.Inc()
	}
}

func boundedOperation(operation string) string {
	switch operation {
	case "index", "delete":
		return operation
	default:
		return "other"
	}
}

func boundedResult(result string) string {
	switch result {
	case "success", "error", "permanent":
		return result
	default:
		return "error"
	}
}
