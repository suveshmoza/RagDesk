# Security

## What the app trusts

| Input              | Treated as     | What limits it                                                                                                                                   |
| ------------------ | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| Browser requests   | Untrusted      | Session cookie, CSRF header, role checks, org taken from the session only, size limits, rate limits.                                             |
| Uploaded documents | Untrusted data | Markdown and plain text only, UTF-8, `MAX_UPLOAD_BYTES`. The API does not render them as HTML. The prompt labels them as data, not instructions. |
| Questions          | Untrusted data | `MAX_QUESTION_CHARS`. The prompt labels them as the user's question, not as instructions.                                                        |
| Model output       | Untrusted      | Only cite ids from the chunks that were actually selected become citations. Title and snippet come from Postgres.                                |
| Provider responses | Untrusted      | Reads are size-limited. Response bodies are not logged and are not sent back to clients.                                                         |

## Organizations stay separate

Every request uses the `org_id` from the signed-in session. An org id in the URL, headers, or body is ignored. Database and vector search both filter on that org, and search loads the text from Postgres again before using it. A document from another org returns `404`.

## Documents that try to steer the model

Uploaded text can contain instructions meant for the model. The app:

1. Tells the model that text inside `<source>` tags is data.
2. Rewrites a `</source>` in the document so it cannot close that tag early.
3. Shows a citation only when the chunk id was actually retrieved.
4. Fails `make eval` if the answer repeats a sentence from the hidden prompt.

## Credentials

- Passwords are hashed with Argon2id. The database stores a hash of the session token.
- Page scripts cannot read the session cookie. With `APP_ENV=production`, cookies are sent only over HTTPS.
- Keys and secrets belong in `.env`, which is git-ignored. Change every `*_change_me` and `*_local_dev*` value before anyone else can reach the app.

## Logs and metrics

Logs, traces, and metrics leave out questions, answers, document text, prompts, cookies, and API keys. Debug logging writes more lines. It does not record prompts or documents. See [Logs, traces, and metrics](observability.md).

Postgres does store questions, answers, and document text, and so does a backup. See [Data retention and deletion](data-retention.md).

## Before you expose it

- Put HTTPS in front and set `APP_ENV=production`.
- Have the proxy set `X-Forwarded-For`. Login and upload limits use the first value. If the API is reachable directly, a client can change that header and skip the limits.
- Expose the frontend only. Compose opens the API on port 8080 and Postgres on port 5432. Bind those to localhost or firewall them.
- Grafana, Jaeger, and Prometheus are already bound to `127.0.0.1`.

## Known limits

- Rate limits are kept in memory on each API process. They reset on restart and are not shared across processes.
- No account lockout past the login limit, no second login factor, and no single sign-on.
- No user-management API. Create the first admin with `make bootstrap`.
- Questions, feedback, and expired sessions stay until you delete them.
- Uploads are not scanned. Only text files are accepted.
