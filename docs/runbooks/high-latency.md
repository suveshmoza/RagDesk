# High latency

Queries feel slow. The product target for this single-node deployment is query p95 under 8 seconds, with time to first token tracked separately.

## Check

1. Prometheus:

   ```promql
   histogram_quantile(0.95, sum by (le) (rate(ragdesk_query_duration_seconds_bucket[5m])))
   histogram_quantile(0.95, sum by (le) (rate(ragdesk_query_time_to_first_token_seconds_bucket[5m])))
   ```

   Alert `QueryLatencyP95High` fires when query p95 stays above 8 seconds for 10 minutes. `HTTPErrorRatioHigh` covers HTTP 5xx above 5 percent.

2. Grafana overview: <http://127.0.0.1:3001> dashboard "RagDesk Overview".

3. Jaeger: open one `query.stream` trace. Compare `retrieval.embed`, `retrieval.search`, `llm.stream`, and database spans. The slow span is the one to fix. Attributes include provider and model names. They do not include the question, the prompt, or the answer. Do not turn on a payload logger to see them.

4. Ingestion slowness is `ingest.job` and `ragdesk_ingestion_duration_seconds`, not the query histogram.

## Recover

- A slow `llm.stream` or `embedding.embed` is provider capacity or model size. Reduce concurrency only by the existing `INGEST_EMBED_CONCURRENCY` setting for ingest, not by adding a new limiter in an incident.
- A slow database span with a growing `ragdesk_ingestion_queue_oldest_age_seconds` means the worker is behind. See [Stuck queue](stuck-queue.md).
- Restarting the API drops in-flight streams. Do that only after you have the trace id of a slow request.
