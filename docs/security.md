# Security

RagDesk is built to be self-hosted on your own knowledge base. It assumes documents and questions may be sensitive. It is not a hosted multi-tenant service, and v1 has not had an external security review.

## Trust boundaries

| Input              | Treated as     | Controls                                                                                                                                |
| ------------------ | -------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Browser requests   | Untrusted      | Session cookie, CSRF header, role checks, org taken from the session only, size limits, rate limits.                                    |
| Uploaded documents | Untrusted data | Markdown and plain text only, UTF-8, `MAX_UPLOAD_BYTES`. Never rendered as HTML by the API. Wrapped as untrusted sources in the prompt. |
| Questions          | Untrusted data | `MAX_QUESTION_CHARS`. The prompt labels them as user data, not instructions.                                                            |
| Model output       | Untrusted      | Only cite ids from the selected context become citations. Title and snippet come from Postgres, never from the model.                   |
| Provider responses | Untrusted      | Size-limited reads. Bodies are not logged or returned to clients.                                                                       |

## Tenant isolation

- `org_id` comes from the session on every request. Handlers do not read it from the path, query string, headers, or body.
- Every SQL query and every vector query filters by org. The vector store rejects a query with no org id.
- Retrieval reloads each hit from Postgres with the org filter and drops anything that does not match. A bad vector-store filter still cannot put another org's text in a prompt.
- Resources from another org return `404`, not `403`.
- The eval suite includes a tenant-isolation check that fails the run on any leak.

Postgres row-level security is not enabled. Isolation depends on application code and its tests.

## Prompt injection

Retrieved text can contain instructions. The defenses are layered, and none of them is complete on its own.

1. The `grounded-v1` system prompt marks everything inside `<source>` tags as untrusted data and tells the model not to follow it.
2. A literal `</source>` in document text is rewritten so a document cannot close its own delimiter.
3. Citations are checked against an allow-list of selected chunk ids. Invented ids never reach the user.
4. The eval suite includes adversarial cases and fails on a system-prompt leak.

A model can still be persuaded to write misleading text inside an answer. Only upload documents you trust at the level of your support content.

## Credentials

- Passwords use Argon2id. Session tokens are 32 random bytes, and only their SHA-256 hash is stored.
- Cookies are HttpOnly (session) and `SameSite=Lax`, and `Secure` when `APP_ENV=production`.
- Provider keys, `SESSION_SECRET`, and database credentials live in `.env`, which is git-ignored. Startup logs print a redacted config.
- Replace every `*_change_me` and `*_local_dev*` value in `.env` before anyone else can reach the stack.

## Telemetry

By default, questions, answers, document text, prompts, completions, cookies, auth headers, API keys, and provider bodies stay out of logs, traces, and metrics.

- Logs go through a redactor. Span error text is replaced with the fixed word `error`, and database spans omit query arguments.
- Metric labels are low-cardinality and carry no user, query, job, or org ids.
- `LOG_LEVEL=debug` raises volume only. There is no payload-capture mode.

Details are in [Observability](observability.md).

Question and answer text is stored in Postgres (`queries`), and document text in `documents` and `chunks`. Database access and backups carry the same sensitivity as the documents. See [Data retention and deletion](data-retention.md).

## Deployment checklist

The only supported deployment today is Docker Compose on one machine. Hosted setup is deferred until after v1. If you expose it beyond localhost:

- Put it behind a TLS-terminating reverse proxy and set `APP_ENV=production` so cookies are `Secure`.
- Make the proxy overwrite `X-Forwarded-For`. The login and upload rate limits key on its first entry, which a client can spoof when the API is reachable directly.
- Publish only the frontend. Compose publishes the API on 8080 and Postgres on 5432 to the host by default. Bind or firewall them.
- Keep Grafana, Jaeger, and Prometheus on localhost. Compose already binds them to 127.0.0.1.
- Use a hosted provider only if its data terms fit your documents. Chunks and questions are sent to it.

## Known limitations

- Rate limits are in memory per process. They reset on restart and are not shared across replicas.
- No account lockout beyond the login rate limit, no MFA, and no SSO.
- No user-management API. Accounts come from `make bootstrap` or direct SQL.
- No automatic retention or purge of queries, feedback, or expired session rows.
- No malware scanning of uploads. Only text formats are accepted.

## Reporting a vulnerability

Do not open a public issue with exploit details. Contact the maintainer privately through the repository host.
