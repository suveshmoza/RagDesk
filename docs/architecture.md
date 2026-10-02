# Architecture

RagDesk is four processes around one Postgres database.

| Process             | Code                             | Role                                                                                                                      |
| ------------------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Frontend            | `frontend/` (Next.js App Router) | Sign-in, ask page, admin documents page, dashboard. Forwards `/api` to the API so the browser talks only to the frontend. |
| API                 | `backend/cmd/api`                | Sign-in, document admin, the question stream, feedback, dashboard reads, health.                                          |
| Ingest worker       | `backend/cmd/ingest-worker`      | Takes index and delete jobs, splits and embeds documents, runs the cleanup pass.                                          |
| Postgres + pgvector | `pgvector/pgvector:pg17`         | All product data, the job queue, and vector search.                                                                       |

`backend/cmd/migrate`, `bootstrap`, `seed`, and `eval` are one-shot commands that run on the host.

The README has the component diagram. This page covers what happens inside each flow.

A chunk is a short piece of a document, usually under one heading. Search and citations work on chunks, not whole files.

## Organizations

Each organization is separate. Every table that holds customer data has `org_id`, and every query filters on it. The API takes `org_id` from the signed-in session. It ignores any org id in the body, query string, or headers. A document id from another organization returns the same `404` as a missing id.

## Upload and indexing

```mermaid
sequenceDiagram
    participant Admin
    participant API
    participant PG as Postgres
    participant Worker
    participant Embed as Embedding provider

    Admin->>API: POST /api/v1/admin/documents (multipart)
    API->>API: check size, extension, and UTF-8, then normalize and hash
    API->>PG: one transaction: insert document (pending) + index job
    API-->>Admin: 202 document_id, job_id
    Worker->>PG: take job (skip rows another worker holds, 1 min lock)
    Worker->>PG: status indexing
    Worker->>Worker: normalize, split on headings
    Worker->>PG: replace chunks for the document
    Worker->>Embed: embed chunks in batches
    Worker->>PG: save vectors, mark chunks indexed, status ready
    Worker->>PG: complete job
```

1. **Upload.** The API accepts `.md`, `.markdown`, or `.txt` up to `MAX_UPLOAD_BYTES` (default 2 MiB). The file must be valid UTF-8. The normalized text is hashed. Uploading the same content again in the same organization returns `409` with the existing `document_id`.
2. **Queue.** The document row and its `index` job are saved in one transaction, so an accepted upload always has a job.
3. **Take the job.** The worker takes one job at a time, holds it for one minute, and renews that hold every 30 seconds while it works. The lock skips jobs another worker already holds.
4. **Split.** `heading-v1` splits on Markdown headings and records a heading path such as `Billing > Refunds`. It aims for about 512 tokens per chunk, caps a chunk at 768 tokens, and overlaps 50 tokens when a long section must be split.
5. **Embed.** Chunks are embedded in batches, with `INGEST_EMBED_CONCURRENCY` (default 2) batches at once. Each batch is tried up to four times on timeouts, rate limits, and "unavailable" responses.
6. **Save and finish.** Vectors go into `chunk_embeddings_pgvector`, chunks are marked indexed, and the document moves to `ready`.

Failures and retries are in [How data stays in sync](consistency.md).

## Question flow

```mermaid
sequenceDiagram
    participant User
    participant API
    participant Embed as Embedding provider
    participant PG as Postgres
    participant LLM as Answer model

    User->>API: POST /api/v1/queries {question}
    API->>PG: insert query (streaming)
    API->>Embed: embed question
    API->>PG: vector search, this org only, top K
    API->>PG: load chunk text and titles from Postgres
    API->>API: optional word-overlap rerank, size limit
    API->>PG: record what was retrieved
    API->>API: decide whether the chunks are enough
    API-->>User: event meta
    API->>LLM: stream the answer prompt
    API-->>User: event token ... citation ...
    API-->>User: event done
    API->>PG: finish query (status, answer, tokens, latency)
```

1. **Check the question.** It is trimmed and must be at most `MAX_QUESTION_CHARS` (default 4000). Each user can send 30 questions a minute.
2. **Embed and search.** The question is embedded with a `RETRIEVAL_EMBED_TIMEOUT_SEC` timeout. pgvector returns the `RETRIEVAL_TOP_K` (default 8) nearest chunks by cosine similarity, which measures how close two vectors are. The search always filters on the caller's organization.
3. **Load the text.** Chunk text, heading, and document title are loaded again from Postgres. The copy stored next to the vector is not used for the answer. A hit is dropped if its chunk is missing, belongs to another organization, comes from a document that is not `ready`, or was built from an older version of the document.
4. **Optional rerank.** With `RETRIEVAL_HYBRID_RERANK=true`, each hit is rescored as `w * vector score + (1 - w) * word overlap`. `w` is `RETRIEVAL_HYBRID_VECTOR_WEIGHT` (default 0.7). Word overlap counts shared words with the chunk, plus a quarter of that weight for words shared with the heading.
5. **Pick what to send.** Hits are taken in rank order until there are `RETRIEVAL_MAX_CONTEXT_CHUNKS` (default 6), or until the next one would pass `RETRIEVAL_CONTEXT_TOKEN_BUDGET` (default 3000 tokens). The first hit is always kept, even when it alone is over the budget. Hits below `RETRIEVAL_MIN_VECTOR_SCORE` are skipped.
6. **Decide whether to answer.** The coverage score is `0.5 * how much of the question the chunks cover + 0.5 * the top vector score`. It is a rough check, not a probability of being right. The API refuses without calling the model when:
   - nothing was selected,
   - coverage is below `ANSWERABILITY_MIN_COVERAGE` (0.15), or
   - the top score is below `ANSWERABILITY_MIN_TOP_SCORE` (0.25).
7. **Write the answer.** The `grounded-v1` prompt wraps each chunk in `<source id="…">` tags. It tells the model that source text is data, not instructions, and that every claim needs a `[cite:<chunk id>]` marker.
8. **Check citations.** As tokens arrive, cite markers are parsed. Only ids from the selected chunks produce `citation` events. Their title and snippet come from Postgres. Ids the model invented are counted as discarded and are not shown.
9. **Finish.** The question row records `completed`, `failed`, or `cancelled`, plus the answer, token counts, latency, the coverage score, and whether the API refused. A client disconnect is `cancelled` and does not count as an error.

## Settings that are saved with each result

Anything that changes search or answers is stored with a version, so two runs can be compared:

- document version
- splitter version (`CHUNKER_VERSION`)
- embedding provider and model, stored on each chunk and each vector
- prompt version (`PROMPT_VERSION`), stored on each question
- answer-model provider and model, stored on each question
- judge prompt version, and the eval set's name, version, and content hash

The eval runner copies all of these into each run. See [Evaluating answers](eval.md).
