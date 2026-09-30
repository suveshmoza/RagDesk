# Architecture

RagDesk is four processes around one Postgres database.

| Process             | Code                             | Role                                                                                                            |
| ------------------- | -------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Frontend            | `frontend/` (Next.js App Router) | Sign-in, ask page, admin documents page, dashboard. Proxies `/api` to the API so the browser stays same-origin. |
| API                 | `backend/cmd/api`                | Auth, document admin, the query stream, feedback, dashboard reads, health.                                      |
| Ingest worker       | `backend/cmd/ingest-worker`      | Claims index and delete jobs, chunks and embeds documents, runs reconciliation.                                 |
| Postgres + pgvector | `pgvector/pgvector:pg17`         | System of record, job queue, and vector store.                                                                  |

`backend/cmd/migrate`, `bootstrap`, `seed`, and `eval` are one-shot CLIs that run on the host.

The README has the component diagram. This page covers what happens inside each flow.

## Tenancy

Each organization is a tenant. Every table that holds customer data carries `org_id`, and every query filters on it. The API takes `org_id` from the signed-in session. Request bodies, query strings, and headers are never used for it. A document id from another org returns the same `404` as a missing id.

## Ingestion flow

```mermaid
sequenceDiagram
    participant Admin
    participant API
    participant PG as Postgres
    participant Worker
    participant Embed as Embedding provider

    Admin->>API: POST /api/v1/admin/documents (multipart)
    API->>API: check size, extension, UTF-8; canonicalize; hash
    API->>PG: one transaction: insert document (pending) + index job
    API-->>Admin: 202 document_id, job_id
    Worker->>PG: claim job (FOR UPDATE SKIP LOCKED, 1 min lease)
    Worker->>PG: status indexing
    Worker->>Worker: normalize, heading-aware chunking
    Worker->>PG: replace chunks for the document
    Worker->>Embed: embed chunks in batches
    Worker->>PG: upsert vectors, mark chunks indexed, status ready
    Worker->>PG: complete job
```

1. **Upload.** The API accepts `.md`, `.markdown`, or `.txt` up to `MAX_UPLOAD_BYTES` (default 2 MiB). The file must be valid UTF-8. The canonical text is hashed. A second upload of the same content in the same org returns `409` with the existing `document_id`.
2. **Enqueue.** The document row and its `index` job commit in one transaction, so an accepted upload always has a job.
3. **Claim.** The worker claims one job at a time with a one-minute lease and renews it every 30 seconds while working.
4. **Chunk.** `heading-v1` splits on Markdown headings and records a heading path such as `Billing > Refunds`. It packs sections toward 512 tokens, caps chunks at 768, and overlaps 50 tokens when it has to split a long section.
5. **Embed.** Chunks are embedded in batches with `INGEST_EMBED_CONCURRENCY` (default 2) batches in flight. Each batch retries up to four times on timeouts, rate limits, and unavailable responses.
6. **Upsert and finish.** Vectors go into `chunk_embeddings_pgvector`, chunks are marked indexed, and the document moves to `ready`.

Failures and retries are in [Consistency model](consistency.md).

## Query flow

```mermaid
sequenceDiagram
    participant User
    participant API
    participant Embed as Embedding provider
    participant PG as Postgres
    participant LLM as LLM provider

    User->>API: POST /api/v1/queries {question}
    API->>PG: insert query (streaming)
    API->>Embed: embed question
    API->>PG: vector search, org-filtered, top K
    API->>PG: hydrate chunks and titles from Postgres
    API->>API: optional hybrid rerank, context budget
    API->>PG: record retrievals
    API->>API: answerability check
    API-->>User: SSE meta
    API->>LLM: stream grounded prompt
    API-->>User: SSE token ... citation ...
    API-->>User: SSE done
    API->>PG: finish query (status, answer, tokens, latency)
```

1. **Validate.** The question is trimmed and must be at most `MAX_QUESTION_CHARS` (default 4000). Each user can send 30 questions a minute.
2. **Embed and search.** The question is embedded with a `RETRIEVAL_EMBED_TIMEOUT_SEC` timeout. pgvector returns the `RETRIEVAL_TOP_K` (default 8) nearest chunks by cosine similarity. The query always filters on the caller's org.
3. **Hydrate.** Chunk text, heading, and document title are reloaded from Postgres. The vector store's copy is not used. A hit is dropped if its chunk is missing or belongs to another org. It is also dropped if its document is not `ready`, or if the vector was built from an older document version.
4. **Rerank (optional).** With `RETRIEVAL_HYBRID_RERANK=true`, each hit is rescored as `w * vector + (1 - w) * lexical`. `w` is `RETRIEVAL_HYBRID_VECTOR_WEIGHT` (default 0.7). The lexical score is word overlap with the chunk text, plus a quarter weight for overlap with the heading.
5. **Select context.** Hits are taken in rank order until there are `RETRIEVAL_MAX_CONTEXT_CHUNKS` (default 6) or adding one would pass `RETRIEVAL_CONTEXT_TOKEN_BUDGET` (default 3000). The first hit is always taken, even if it alone is over the budget. Hits below `RETRIEVAL_MIN_VECTOR_SCORE` are skipped.
6. **Decide.** The answerability score is `0.5 * context coverage + 0.5 * top score`. It is a heuristic, not a probability of being right. The API abstains without calling the LLM if:
   - no hit was selected,
   - coverage is below `ANSWERABILITY_MIN_COVERAGE` (0.15), or
   - the top score is below `ANSWERABILITY_MIN_TOP_SCORE` (0.25).
7. **Generate.** The `grounded-v1` prompt wraps each chunk in `<source id="…">` tags. It tells the model that source text is untrusted data, and that every claim needs a `[cite:<chunk id>]` marker.
8. **Validate citations.** As tokens arrive, cite markers are parsed. Only ids from the selected context produce `citation` events, and their title and snippet come from Postgres. Ids the model invented are counted as discarded and never shown.
9. **Finish.** The query row records the status (`completed`, `failed`, or `cancelled`). It also records the answer, token counts, latency, answerability score, and whether the API abstained. A client disconnect is `cancelled` and does not count as an error.

## Versioned inputs

Anything that changes retrieval or answers carries a version so results stay comparable:

- document version
- chunker version (`CHUNKER_VERSION`)
- embedding provider and model, stored per chunk and per vector
- prompt version (`PROMPT_VERSION`), stored per query
- LLM provider and model, stored per query
- judge prompt version, and eval dataset name, version, and hash

The eval runner copies all of these into each run's `config_snapshot`. See [Eval methodology](eval.md).

## Code map

| Package                                                       | Responsibility                                                      |
| ------------------------------------------------------------- | ------------------------------------------------------------------- |
| `internal/httpapi`                                            | Routes, middleware, SSE writer, citation tracking for the stream.   |
| `internal/auth`                                               | Password hashing, session and CSRF tokens, cookies.                 |
| `internal/ingestion`                                          | Normalize, chunk, embed, upsert, delete, reconcile.                 |
| `internal/jobs`                                               | Postgres job queue: enqueue, claim, lease, retry, dead-letter.      |
| `internal/retrieval`                                          | Embed, search, hydrate, rerank, context budget, persist retrievals. |
| `internal/generation`                                         | Prompt templates, answerability, citation parsing.                  |
| `internal/embedding`, `internal/llm`, `internal/store/vector` | Provider interfaces and adapters. See [Providers](providers.md).    |
| `internal/eval`                                               | Dataset loading, metrics, judge, security checks, reports.          |
| `internal/dashboard`                                          | Aggregates over live queries and feedback.                          |
| `internal/observability`                                      | Logger with redaction, tracing, Prometheus metrics.                 |
| `internal/store/postgres`                                     | sqlc queries and transactions.                                      |
