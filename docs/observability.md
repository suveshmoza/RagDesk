# Logs, traces, and metrics

The dashboard shows whether an answer helped. Logs, traces, and metrics show where the time went and what failed. A trace is the timeline of one request. Open Jaeger to read it.

## Local stack

```bash
make up-observe
```

| Tool       | URL                                              | What it shows                                                            |
| ---------- | ------------------------------------------------ | ------------------------------------------------------------------------ |
| Grafana    | [http://127.0.0.1:3001](http://127.0.0.1:3001)   | RagDesk overview. Sign in with `GRAFANA_ADMIN_*` from `.env`.            |
| Jaeger     | [http://127.0.0.1:16686](http://127.0.0.1:16686) | Timelines for questions and document indexing.                           |
| Prometheus | [http://127.0.0.1:9090](http://127.0.0.1:9090)   | Metrics and alert rules. Alerts show here. There is no Alertmanager yet. |

`make up-observe` sends traces to `http://otel-collector:4318`. `make up` does not send traces.

After the stack is up, run `make verify-observe` to check health, Jaeger, Grafana, Prometheus, and that key metric names resolve. Then upload a document and ask a question: Jaeger should show an `http.request` that continues into `ingest.job`, and a separate `query.stream` waterfall.

The API and worker serve metrics on `METRICS_ADDR` (default `:9091`). That port is not published to your machine. Prometheus reads `api:9091` and `worker:9091` inside Docker. Metrics stay on that port. They are not sent with the traces.

If you run the API and the worker on the host together, set `METRICS_ADDR=:9092` on the worker so they do not share a port.

## How many traces are kept

When traces are being sent and `OTEL_TRACES_SAMPLER` is unset:

- `APP_ENV=production` keeps about 1 in 10 traces.
- Any other `APP_ENV` keeps every trace.

Set `OTEL_TRACES_SAMPLER` and `OTEL_TRACES_SAMPLER_ARG` to change this. Common values are `always_on`, `always_off`, and `traceidratio`.

`OTEL_EXPORTER_OTLP_ENDPOINT` is a base URL, and `/v1/traces` is added to it. If you set `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, that value is used as the full URL.

## What is recorded

Logs may include the request, trace, query, job, and org ids, plus the provider and model.

They leave out questions, answers, document text, prompts, cookies, API keys, and provider response bodies. Metric labels do not include user, query, job, or org ids.

In Jaeger, HTTP steps are named `METHOD /route`. App fields start with `ragdesk.`, such as `ragdesk.query_id` and `ragdesk.model`. Model steps record the model and token counts. Prompts and answers are not attached. Database steps omit query arguments, and error text is replaced with the word `error`.

A cancelled question is marked `cancelled`, not as an error.

## Debug logging

`LOG_LEVEL=debug` writes more lines. It does not record prompts or documents. Set it back to `info` when you are done.

To investigate a wrong answer, use the eval set, the `queries` row, and the trace timings. Do not log the prompt.

Procedures: [runbooks](runbooks/README.md).
