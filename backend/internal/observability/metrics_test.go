package observability

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricLabelsStayBounded(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := NewMetrics(reg)
	forbidden := map[string]struct{}{
		"user_id": {}, "query_id": {}, "job_id": {}, "org_id": {}, "path": {},
		"question": {}, "answer": {}, "prompt": {}, "content": {}, "body": {},
		"url": {}, "title": {}, "error": {}, "document_title": {},
	}
	required := map[string]struct{}{
		"ragdesk_http_requests_total":                {},
		"ragdesk_http_request_duration_seconds":      {},
		"ragdesk_query_duration_seconds":             {},
		"ragdesk_query_time_to_first_token_seconds":  {},
		"ragdesk_provider_calls_total":               {},
		"ragdesk_provider_duration_seconds":          {},
		"ragdesk_tokens_total":                       {},
		"ragdesk_estimated_cost_usd_total":           {},
		"ragdesk_ingestion_jobs_total":               {},
		"ragdesk_ingestion_duration_seconds":         {},
		"ragdesk_ingestion_stage_duration_seconds":   {},
		"ragdesk_ingestion_retries_total":            {},
		"ragdesk_ingestion_queue_depth":              {},
		"ragdesk_ingestion_queue_oldest_age_seconds": {},
	}
	if len(m.collectors) == 0 {
		t.Fatal("no collectors")
	}
	seen := map[string]struct{}{}
	for _, c := range m.collectors {
		ch := make(chan *prometheus.Desc, 8)
		c.Describe(ch)
		close(ch)
		for d := range ch {
			text := d.String()
			name := fqName(text)
			seen[name] = struct{}{}
			for _, label := range labelNames(text) {
				if _, ok := forbidden[label]; ok {
					t.Errorf("%s has forbidden label %q (%s)", name, label, text)
				}
			}
		}
	}
	for name := range required {
		if _, ok := seen[name]; !ok {
			t.Errorf("missing metric %s", name)
		}
	}
}

func fqName(desc string) string {
	const marker = `fqName: "`
	i := strings.Index(desc, marker)
	if i < 0 {
		return ""
	}
	rest := desc[i+len(marker):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return ""
	}
	return rest[:j]
}

func labelNames(desc string) []string {
	var names []string
	for _, marker := range []string{"variableLabels: {", "constLabels: {"} {
		i := strings.Index(desc, marker)
		if i < 0 {
			continue
		}
		rest := desc[i+len(marker):]
		j := strings.Index(rest, "}")
		if j < 0 {
			continue
		}
		inner := strings.TrimSpace(rest[:j])
		if inner == "" {
			continue
		}
		for _, part := range strings.Split(inner, ",") {
			part = strings.TrimSpace(part)
			if eq := strings.Index(part, "="); eq >= 0 {
				part = part[:eq]
			}
			part = strings.Trim(part, `"`)
			if part != "" {
				names = append(names, part)
			}
		}
	}
	return names
}
