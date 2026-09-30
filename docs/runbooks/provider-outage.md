# Provider outage

Embedding, vector, or generation calls are failing. Documents stay `indexing` or jobs move to `retrying`. Queries return a provider error over SSE.

## Check

1. Open Prometheus at <http://127.0.0.1:9090> and run:

   ```promql
   sum by (kind, provider, result) (rate(ragdesk_provider_calls_total{result!~"ok|cancelled"}[5m]))
   ```

   Alert `ProviderFailureSpike` fires when that rate stays above 0.2 for 10 minutes.

2. In Jaeger (<http://127.0.0.1:16686>), open a `query.stream` or `ingest.job` trace. Failed work shows `embedding.embed`, `vector.query`, `vector.upsert`, or `llm.stream` with status `error`. The status text is that fixed word. The Prometheus `result` label carries the short code (`timeout`, `unavailable`, `auth`). Cancelled calls are omitted from the query above. Neither the status text nor the label is the provider body.

3. Worker logs:

   ```bash
   docker compose logs --since 15m worker
   ```

   Look for `job failed` and `result`. Do not paste log lines that you have not checked for secrets. The process redacts known secret shapes, but treat logs as operational data.

4. If the provider is Ollama:

   ```bash
   docker compose --profile ollama ps ollama
   curl -fsS "${OLLAMA_BASE_URL:-http://127.0.0.1:11434}/api/tags"
   ```

   From inside the API container the base URL is `http://ollama:11434`, not localhost.

## Recover

- Start or restart the local runtime: `make up-ollama`, or restart the hosted endpoint you configured.
- Confirm `EMBEDDING_PROVIDER`, `LLM_PROVIDER`, and model names in `.env` match a running server. Do not print API keys.
- Retryable jobs go back to `retrying` with backoff. After the provider is healthy, wait for the worker or restart it: `docker compose restart worker`.
- A job that exhausted attempts is `dead`. Follow [Dead job](dead-job.md).
