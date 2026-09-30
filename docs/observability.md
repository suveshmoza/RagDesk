# Observability

RagDesk system telemetry is separate from the product dashboard. The dashboard answers "did this help the user?" Traces, metrics, and logs answer "where did the time go, and what failed?"

## Local stack

```bash
make up-observe
```

| Surface    | URL                                              | What it shows                                                                                      |
| ---------- | ------------------------------------------------ | -------------------------------------------------------------------------------------------------- |
| Grafana    | [http://127.0.0.1:3001](http://127.0.0.1:3001)   | Provisioned RagDesk overview. Credentials are `GRAFANA_ADMIN_*` in `.env`.                         |
| Jaeger     | [http://127.0.0.1:16686](http://127.0.0.1:16686) | Query and ingestion traces.                                                                        |
| Prometheus | [http://127.0.0.1:9090](http://127.0.0.1:9090)   | Metrics and alert rules. Alerts show in the Prometheus UI. There is no Alertmanager in this phase. |

`make up-observe` sets `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318` for that command. `make up` leaves the endpoint empty, so the API and worker do not export traces.

API and worker expose Prometheus on `METRICS_ADDR` (default `:9091`) on a listener that is not the public API port. Compose does not publish 9091 to the host. Prometheus scrapes `api:9091` and `worker:9091` on the Docker network.

If you run the API and worker on the host at the same time, set `METRICS_ADDR=:9092` on the worker. Point a local collector at `http://127.0.0.1:4318` only when `make up-observe` has published the collector ports.

## Metrics are Prometheus

API and worker metrics are Prometheus instruments served on `METRICS_ADDR`. They are not OpenTelemetry metrics, and the collector pipeline carries traces only.

## Sampling

When an endpoint is set and `OTEL_TRACES_SAMPLER` is unset:

- `APP_ENV=production` uses parent-based trace-id ratio sampling at `0.1`.
- Any other `APP_ENV` uses the SDK default, parent-based always-on.

Set `OTEL_TRACES_SAMPLER` and `OTEL_TRACES_SAMPLER_ARG` to override both cases. The SDK reads those variables (`always_on`, `always_off`, `traceidratio`, `parentbased_always_on`, `parentbased_always_off`, `parentbased_traceidratio`).

The exporter URL also comes from the SDK. `OTEL_EXPORTER_OTLP_ENDPOINT` is a base URL and the SDK appends `/v1/traces`. `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, when set, is the full traces URL.

## Span and attribute conventions

HTTP spans are named `METHOD /route` and use `http.request.method`, `http.route`, and `http.response.status_code`.

Application attributes use the `ragdesk.` prefix: `ragdesk.org_id`, `ragdesk.job_id`, `ragdesk.query_id`, `ragdesk.stage`, `ragdesk.operation`, `ragdesk.provider`, and `ragdesk.model`.

LLM spans use `gen_ai.system`, `gen_ai.request.model`, `gen_ai.usage.input_tokens`, and `gen_ai.usage.output_tokens`. Prompts and completions are not attributes.

Database spans come from the Postgres driver. Query arguments are omitted. Before a span leaves the process, status text is replaced with the fixed word `error`, and `exception.message` and `exception.stacktrace` are dropped.

A query the caller cancels is outcome `cancelled`. It is not an error span and it is not counted in the provider-failure alert.

## What is recorded

Logs may include `request_id`, `trace_id`, `span_id`, `query_id`, `job_id`, `org_id`, provider, and model.

They must not include questions, answers, document text, prompts, auth headers, cookies, API keys, provider bodies, or full URLs. Prometheus labels are a smaller set: method, route template, status, outcome, kind, provider, operation, result, model, direction, and job status. They never include `user_id`, `query_id`, `job_id`, `org_id`, or a raw path. Outcome includes `answered`, `abstained`, `cancelled`, and `error`.

Ingestion jobs store a W3C `traceparent` so the worker continues the enqueue trace. An empty value starts a new trace.

## Debug logging

`LOG_LEVEL=debug` raises verbosity only. There is no payload-capture mode, and debug logs still pass through the redactor.

Turning on debug in a shared environment increases log volume and can surface hostnames, ids, and error kinds. It does not make questions, answers, document bodies, or secrets safe to collect. Turn it back to `info` when you are done. Do not ship debug logs to a system you would not trust with operational metadata.

If a wrong answer needs investigation, use the eval set, the `queries` row (access-controlled), and the trace timings. Do not add a temporary log of the prompt.

Operator procedures: [runbooks](runbooks/README.md).
