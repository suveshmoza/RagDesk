#!/usr/bin/env bash
# Phase 10 exit helper: confirm observe endpoints and key Prometheus series.
# Run after: make up-observe
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi

API_PORT="${API_PORT:-8080}"
fail=0

check_http() {
  local name="$1" url="$2"
  if curl -fsS -o /dev/null --max-time 5 "$url" 2>/dev/null; then
    echo "ok  $name  $url"
  else
    echo "FAIL $name  $url" >&2
    fail=1
  fi
}

echo "== health =="
check_http "api live"  "http://127.0.0.1:${API_PORT}/health/live"
check_http "api ready" "http://127.0.0.1:${API_PORT}/health/ready"

echo "== observe UIs =="
check_http "jaeger"     "http://127.0.0.1:16686"
check_http "prometheus" "http://127.0.0.1:9090/-/ready"
check_http "grafana"    "http://127.0.0.1:3001/api/health"

echo "== prometheus series (via API query) =="
prom_has() {
  local metric="$1"
  local body
  body="$(curl -fsS --max-time 5 --get "http://127.0.0.1:9090/api/v1/query" --data-urlencode "query=${metric}" 2>/dev/null || true)"
  if echo "$body" | grep -q '"result":\['; then
    if echo "$body" | grep -q '"result":\[\]'; then
      echo "warn $metric  (series registered but empty — generate traffic: upload a doc + ask)"
    else
      echo "ok  $metric"
    fi
  else
    echo "FAIL $metric  (prometheus query failed)" >&2
    fail=1
  fi
}

prom_has 'ragdesk_http_requests_total'
prom_has 'ragdesk_ingestion_queue_depth'
prom_has 'ragdesk_retrieval_hits_total'
prom_has 'ragdesk_ingestion_retries_total'

echo
echo "Manual Jaeger check (after one upload + one ask with up-observe):"
echo "  1. Open http://127.0.0.1:16686"
echo "  2. Service: find the API/worker service name from the dropdown"
echo "  3. Upload a document, then find an http.request that continues into ingest.job"
echo "  4. Ask a question and open a query.stream waterfall"
echo
echo "Manual Grafana check:"
echo "  Open http://127.0.0.1:3001  (GRAFANA_ADMIN_* from .env) → RagDesk Overview"
echo
echo "Runbook drill (pick one): docs/runbooks/stuck-queue.md or docs/runbooks/dead-job.md"

if [[ "$fail" -ne 0 ]]; then
  echo >&2
  echo "verify-observe: some checks failed. Is Docker running? Did you run make up-observe?" >&2
  exit 1
fi
echo "verify-observe: endpoints ok"
