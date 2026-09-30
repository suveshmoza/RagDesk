# HTTP API

The contract is `[api/openapi.yml](../api/openapi.yml)`. The frontend generates its types from it (`frontend/lib/api/schema.d.ts`). This page covers the conventions and the streaming protocol, which OpenAPI describes poorly.

All routes are under `/api/v1` except health. The browser reaches them through the frontend's same-origin `/api` proxy.

## Conventions

- **Auth.** Cookie session. Mutating requests need `X-CSRF-Token`. See [Authentication](auth.md).
- **Errors.** JSON `{"error": "<short code or phrase>"}` with the matching status, such as `malformed request`, `unauthorized`, `forbidden`, `not found`, `conflict`, `too many requests`, or `payload too large`. The body never echoes input, SQL errors, or provider responses.
- **Request id.** Every response carries `X-Request-ID`. A client-supplied `X-Request-ID` is reused. Logs and traces carry the same id.
- **Unknown fields.** JSON bodies for queries and feedback reject unknown fields with `400`.
- **Pagination.** `GET /admin/documents` takes `limit` (1–100, default 50) and `cursor`. It returns `next_cursor` when another page may exist. The knowledge-gaps endpoint uses `limit` and `offset`.
- **Time ranges.** Dashboard endpoints take `from`, `to` (RFC 3339), and `tz`. The span is capped at `DASHBOARD_MAX_RANGE_DAYS` (default 90).

## Endpoints

| Method and path                           | Purpose                                                                                                                                                              |
| ----------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /health/live`                        | Process is up.                                                                                                                                                       |
| `GET /health/ready`                       | Config loaded and Postgres with pgvector reachable. `503` otherwise.                                                                                                 |
| `POST /api/v1/auth/login`                 | Start a session.                                                                                                                                                     |
| `GET /api/v1/auth/me`                     | Current user and org.                                                                                                                                                |
| `POST /api/v1/auth/logout`                | End the session.                                                                                                                                                     |
| `POST /api/v1/admin/documents`            | Multipart upload with `file` and an optional `title`. Returns `202` with `document_id` and `job_id`, or `409` with the existing `document_id` for duplicate content. |
| `GET /api/v1/admin/documents`             | List documents, optionally filtered by `status`.                                                                                                                     |
| `DELETE /api/v1/admin/documents/{id}`     | Start an asynchronous delete. `202`.                                                                                                                                 |
| `POST /api/v1/admin/documents/{id}/retry` | Re-index a failed document or one whose job is dead. `409` when not allowed.                                                                                         |
| `GET /api/v1/documents/{id}`              | Document metadata. Admins can add `?include_content=1`.                                                                                                              |
| `POST /api/v1/queries`                    | Ask a question. Responds with an SSE stream.                                                                                                                         |
| `PUT /api/v1/queries/{id}/feedback`       | `{"rating": 1 or -1, "comment": optional, at most 2000 chars}`. Upserts one rating per user per query.                                                               |
| `GET /api/v1/dashboard/summary`           | Volume, answer and abstain rates, feedback, latency, tokens, estimated cost.                                                                                         |
| `GET /api/v1/dashboard/feedback-series`   | Feedback counts over time.                                                                                                                                           |
| `GET /api/v1/dashboard/knowledge-gaps`    | Questions that got a thumbs-down and were either abstained on or had answerability below `DASHBOARD_LOW_ANSWERABILITY`. Grouped by question fingerprint.             |

Dashboard numbers include only live queries. Eval runs are excluded.

## Query stream

`POST /api/v1/queries` with `{"question": "..."}`.

The body is checked before streaming starts. A malformed body, an over-length question, the rate limit, or a missing pipeline returns an ordinary JSON error. After that the response is `200 text/event-stream`, and every outcome, including failures, arrives as events.

Every event's `data` is one JSON object with an increasing `seq`, starting at 1.

```text
event: meta
data: {"seq":1,"query_id":"…","prompt_version":"grounded-v1","abstained":false,"answerability_score":0.71,"context_coverage":0.64,"selected_count":4}

event: token
data: {"seq":2,"text":"Refunds are available for 30 days "}

event: citation
data: {"seq":3, …trusted source for one chunk…}

event: done
data: {"seq":9,"status":"completed","prompt_tokens":812,"completion_tokens":96,"latency_ms":2140,"answerability_score":0.71,"abstained":false,"citation_correctness":1,"citations_emitted":1,"citations_discarded":0}
```

| Event      | When                                                               | Payload                                                                                                                                                                                   |
| ---------- | ------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `meta`     | Once, after retrieval and the answerability decision.              | `query_id`, `prompt_version`, `abstained`, `answerability_score`, `context_coverage`, `selected_count`, and `abstain_reason` (`no_context`, `low_coverage`, `low_score`) when abstaining. |
| `token`    | Zero or more.                                                      | `text`, an answer fragment. It may contain `[cite:<chunk id>]` markers.                                                                                                                   |
| `citation` | The first time a valid cite marker for a selected chunk completes. | `chunk_id`, `document_id`, `title`, `heading_path`, and `snippet` (up to 240 characters), all from Postgres.                                                                              |
| `done`     | Once on success.                                                   | Final status, token usage, latency, answerability, and citation counts.                                                                                                                   |
| `error`    | Once, instead of `done`.                                           | `code` and `message`.                                                                                                                                                                     |

Error codes on the stream:

| Code                   | Cause                                          |
| ---------------------- | ---------------------------------------------- |
| `provider_timeout`     | Embedding or generation timed out.             |
| `provider_unavailable` | Provider down, model missing, or rate limited. |
| `retrieval_failed`     | Retrieval failed for a non-provider reason.    |
| `invalid_request`      | The provider rejected the request.             |
| `internal`             | Anything else.                                 |

Keep `query_id` from `meta` to send feedback.

An abstained answer still streams normally: `meta` with `abstained: true`, one `token` with the fixed abstention sentence, then `done` with zero tokens. The LLM is not called.

If the client disconnects, the server stops generating, records the query as `cancelled`, and sends nothing more. Each event write has a 30-second deadline, so a stalled client cannot hold the handler open forever.

Proxies must not buffer this route. The server sends `X-Accel-Buffering: no` for nginx.
