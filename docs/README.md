# RagDesk documentation

| Page                                             | Covers                                                                                         |
| ------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| [Getting started](getting-started.md)            | Hardware and API-key requirements, quickstart, host-run setup                                  |
| [Architecture](architecture.md)                  | Components, ingestion and query data flow, versioned inputs, code map                          |
| [Providers](providers.md)                        | Embedding, LLM, and vector interfaces; Ollama, LM Studio, OpenAI, OpenRouter setup; retries    |
| [Consistency model](consistency.md)              | Document states, job queue, leases, idempotency, deletes, reconciliation                       |
| [Authentication](auth.md)                        | Sessions, CSRF, roles, tenant scoping, rate limits                                             |
| [HTTP API](api.md)                               | Conventions, endpoints, the typed SSE stream                                                   |
| [Eval methodology](eval.md)                      | Datasets, metrics, judge, security checks, reports, baselines                                  |
| [Observability](observability.md)                | Traces, metrics, logs, redaction rules                                                         |
| [Security](security.md)                          | Trust boundaries, prompt injection, deployment checklist, known limits                         |
| [Data retention and deletion](data-retention.md) | What is stored, what a delete removes, backups                                                 |
| [Troubleshooting](troubleshooting.md)            | Common setup, provider, document, and eval problems                                            |
| [Runbooks](runbooks/README.md)                   | Operator procedures, including [backup](runbooks/backup.md) and [restore](runbooks/restore.md) |

The OpenAPI contract is [`api/openapi.yml`](../api/openapi.yml).
