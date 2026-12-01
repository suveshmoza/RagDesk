# RagDesk documentation

| Page                                             | Covers                                                                                    |
| ------------------------------------------------ | ----------------------------------------------------------------------------------------- |
| [Getting started](getting-started.md)            | What you need, the quickstart, and running the app on the host                            |
| [Architecture](architecture.md)                  | Processes, how uploads and questions work, saved settings, where the code lives           |
| [Providers](providers.md)                        | Embedding, answer, and vector interfaces; Ollama, LM Studio, OpenAI, OpenRouter; retries  |
| [How data stays in sync](consistency.md)         | Document states, the job queue, retries, deletes, the cleanup pass                        |
| [Sign-in and access](auth.md)                    | Sessions, CSRF, roles, organization limits, rate limits                                   |
| [Embed the chat widget](embed.md)                | One script tag for customer sites, allowlist, preview, security                           |
| [HTTP API](api.md)                               | Conventions, endpoints, the question event stream                                         |
| [Evaluating answers](eval.md)                    | Question sets, scores, the judge, security checks, reports, baselines                     |
| [Logs, traces, and metrics](observability.md)    | What is recorded, and what is left out                                                    |
| [Security](security.md)                          | What the app trusts, documents that try to steer the model, checklist, known limits       |
| [Data retention and deletion](data-retention.md) | What is stored, what a delete removes, backups                                            |
| [Troubleshooting](troubleshooting.md)            | Common setup, provider, document, and eval problems                                       |
| [Runbooks](runbooks/README.md)                   | Operator steps, including [backup](runbooks/backup.md) and [restore](runbooks/restore.md) |

The OpenAPI contract is [`api/openapi.yml`](../api/openapi.yml).
