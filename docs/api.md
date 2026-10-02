# HTTP API

The full description is [`api/openapi.yml`](../api/openapi.yml). The frontend generates its types from that file (`frontend/lib/api/schema.d.ts`). This page covers the conventions and the answer stream, which OpenAPI describes poorly.

All routes are under `/api/v1` except health. The browser reaches them through the frontend, which forwards `/api` to the API.

## Conventions

- **Auth.** Cookie session. Requests that change data need the `X-CSRF-Token` header. See [Sign-in and access](auth.md).
- **Errors.** JSON `{"error": "<short code or phrase>"}` with the matching status, such as `malformed request`, `unauthorized`, `forbidden`, `not found`, `conflict`, `too many requests`, or `payload too large`. The body is only that short phrase.
- **Request id.** Every response includes `X-Request-ID`. If the client sent one, that value is reused. Logs and traces use the same id.
- **Unknown fields.** JSON bodies for questions and feedback reject unknown fields with `400`.
- **Pagination.** `GET /admin/documents` takes `limit` (1–100, default 50) and `cursor`. It returns `next_cursor` when another page may exist. The knowledge-gaps endpoint uses `limit` and `offset`.
- **Time ranges.** Dashboard endpoints take `from` and `to` (timestamps such as `2026-10-02T12:00:00Z`) and `tz`. The span is capped at `DASHBOARD_MAX_RANGE_DAYS` (default 90).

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
| `DELETE /api/v1/admin/documents/{id}`     | Start a delete that finishes in the background. `202`.                                                                                                               |
| `POST /api/v1/admin/documents/{id}/retry` | Index again a failed document, or one whose job has given up. `409` when that is not allowed.                                                                        |
| `GET /api/v1/documents/{id}`              | Document metadata. Admins can add `?include_content=1`.                                                                                                              |
| `POST /api/v1/queries`                    | Ask a question. The response is a stream of events.                                                                                                                  |
| `PUT /api/v1/queries/{id}/feedback`       | `{"rating": 1 or -1, "comment": optional, at most 2000 chars}`. One rating per user per question; sending again replaces it.                                         |
| `GET /api/v1/dashboard/summary`           | Volume, answer and refusal rates, feedback, latency, tokens, estimated cost.                                                                                         |
| `GET /api/v1/dashboard/feedback-series`   | Feedback counts over time.                                                                                                                                           |
| `GET /api/v1/dashboard/knowledge-gaps`    | Questions with a thumbs-down that were refused, or scored below `DASHBOARD_LOW_ANSWERABILITY`. Grouped by similar wording.                                           |

Dashboard numbers include only real user questions. Eval runs are left out.

## Question stream

`POST /api/v1/queries` with `{"question": "..."}`.

The body is checked before the stream starts. A bad body, a question that is too long, the rate limit, or a missing model setup returns a normal JSON error. After that the response is `200 text/event-stream`. Success and failure both arrive as events.

Each event's `data` is one JSON object with an increasing `seq`, starting at 1.

```text
event: meta
data: {"seq":1,"query_id":"…","prompt_version":"grounded-v1","abstained":false,"answerability_score":0.71,"context_coverage":0.64,"selected_count":4}

event: token
data: {"seq":2,"text":"Refunds are available for 30 days "}

event: citation
data: {"seq":3, …source for one chunk…}

event: done
data: {"seq":9,"status":"completed","prompt_tokens":812,"completion_tokens":96,"latency_ms":2140,"answerability_score":0.71,"abstained":false,"citation_correctness":1,"citations_emitted":1,"citations_discarded":0}
```

| Event      | When                                                               | Payload                                                                                                                                                                                 |
| ---------- | ------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `meta`     | Once, after search and the decision to answer or refuse.           | `query_id`, `prompt_version`, `abstained`, `answerability_score`, `context_coverage`, `selected_count`, and `abstain_reason` (`no_context`, `low_coverage`, `low_score`) when refusing. |
| `token`    | Zero or more.                                                      | `text`, a piece of the answer. It may contain `[cite:<chunk id>]` markers.                                                                                                              |
| `citation` | The first time a valid cite marker for a selected chunk completes. | `chunk_id`, `document_id`, `title`, `heading_path`, and `snippet` (up to 240 characters), all read from Postgres.                                                                       |
| `done`     | Once on success.                                                   | Final status, token usage, latency, how well the chunks covered the question, and citation counts.                                                                                      |
| `error`    | Once, instead of `done`.                                           | `code` and `message`.                                                                                                                                                                   |

`abstained: true` means the bot refused to answer. `answerability_score` is a rough coverage score from 0 to 1, described in [Architecture](architecture.md#question-flow). `citation_correctness` is the share of cite markers that pointed at a real selected chunk.

Error codes on the stream:

| Code                   | Cause                                          |
| ---------------------- | ---------------------------------------------- |
| `provider_timeout`     | Embedding or the answer model timed out.       |
| `provider_unavailable` | Provider down, model missing, or rate limited. |
| `retrieval_failed`     | Search failed for some other reason.           |
| `invalid_request`      | The provider rejected the request.             |
| `internal`             | Anything else.                                 |

Keep `query_id` from `meta` to send feedback.

A refusal still uses the same stream: `meta` with `abstained: true`, one `token` with a fixed sentence, then `done` with zero tokens. The answer model is not called.

If the client disconnects, the server stops generating, records the question as `cancelled`, and sends nothing more. Each event write has a 30-second deadline, so a stalled client cannot hold the handler open.

Proxies must pass this route through without buffering. The server sends `X-Accel-Buffering: no` so nginx does that.
