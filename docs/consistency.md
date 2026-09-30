# Consistency model

Postgres is the source of truth for documents, chunks, jobs, queries, and, with pgvector, embeddings. Work that calls a provider runs outside the request in the ingest worker. The model has three properties:

- An accepted upload or delete always has a job.
- Every job is safe to run more than once.
- A periodic reconciler repairs states that a crash can leave behind.

There is no exactly-once guarantee across Postgres and a remote vector store. With pgvector both live in the same database, and chunk deletes cascade to their vectors.

## Document status

```mermaid
stateDiagram-v2
    [*] --> pending: upload (document + index job in one transaction)
    pending --> indexing: worker claims job
    indexing --> ready: chunks embedded and upserted
    indexing --> failed: permanent error
    failed --> pending: admin retry
    ready --> deleting: admin delete
    pending --> deleting: admin delete
    failed --> deleting: admin delete
    indexing --> deleting: admin delete
    deleting --> [*]: worker deletes vectors, then the row
    ready --> failed: reconciler finds zero chunks
```

| Status     | Meaning                                                                                                             | Searchable |
| ---------- | ------------------------------------------------------------------------------------------------------------------- | ---------- |
| `pending`  | Accepted, index job queued.                                                                                         | no         |
| `indexing` | The worker is chunking and embedding. It is also left here when retryable failures use up every attempt; see below. | no         |
| `ready`    | Chunks and vectors are present.                                                                                     | yes        |
| `failed`   | Permanent error, such as empty content, a provider auth failure, or a dimension mismatch.                           | no         |
| `deleting` | Delete accepted; the worker has not finished.                                                                       | no         |

Only `ready` documents reach an answer. Retrieval drops any hit whose document is in another status, or whose vector was built from an older document version.

## Job queue

`ingestion_jobs` is the queue. Operations are `index` and `delete`.

| Job status  | Meaning                                                         |
| ----------- | --------------------------------------------------------------- |
| `queued`    | Waiting for a worker.                                           |
| `running`   | Claimed. `lease_expires_at` is set.                             |
| `retrying`  | Failed with a retryable error; `available_at` is in the future. |
| `succeeded` | Done.                                                           |
| `dead`      | Out of attempts, or failed permanently.                         |

- **Claim.** Workers use `FOR UPDATE SKIP LOCKED`, so two workers never take the same job. Each claim takes a one-minute lease, renewed every 30 seconds while the job runs. A job has 10 minutes in total before its context is cancelled.
- **Retry.** A retryable failure (timeout, rate limit, unavailable) increments `attempt_count` and schedules the next attempt with exponential backoff and jitter. The backoff runs from 1 second up to a cap of 1 minute. After `max_attempts` (5) the job is `dead`.
- **Permanent failure.** Auth, invalid-request, and not-found errors move the job straight to `dead` and the document to `failed`.
- **Exhausted retries.** When a retryable failure uses up every attempt, the job is `dead` but the document stays `indexing`. The admin retry endpoint accepts this case.
- **Trace context.** Each job stores the enqueuing request's `traceparent`, so the worker's spans join the upload trace.

Within one job, each embedding batch also retries up to four times (5 s, 15 s, 45 s) before the job-level retry takes over.

## Idempotency

- **Upload.** The canonical content hash is unique per org. Re-uploading the same text returns `409` with the existing document id. `make seed` relies on this to skip documents already loaded.
- **Index.** Staging deletes the document's existing chunks and inserts the new set in one transaction. Vectors are upserted by chunk id. Running an index job twice leaves one set of chunks and vectors.
- **Delete.** A missing document is a successful no-op. A second delete request while one is active returns the existing job instead of enqueuing another.
- **Retry.** Allowed only when the document is `failed`, or its latest job is `dead`. It is refused for `deleting`.

## Deletes are eventually consistent

`DELETE /api/v1/admin/documents/{id}` marks the document `deleting`, enqueues a `delete` job in the same transaction, and returns `202`. The document leaves search immediately because it is no longer `ready`. The worker then:

1. deletes the document's vectors from the vector store,
2. deletes the document row.

Chunks, pgvector embeddings, ingestion jobs, and `query_retrievals` rows cascade from the document row. The UI shows `deleting` until the row is gone.

What a delete does not remove is in [Data retention and deletion](data-retention.md).

## Reconciliation

The worker runs a reconcile pass every `RECONCILE_EVERY_SEC` (default 30):

1. `running` jobs whose lease expired go back to `retrying`. This covers a worker that crashed mid-job.
2. `ready` documents with zero chunks become `failed`.
3. Documents stuck in `deleting` longer than `RECONCILE_STUCK_DELETING_MIN` (default 10) with no active delete job get a new delete job.

Each pass handles up to 100 rows per step. A full scan for orphan vectors is not implemented. With pgvector, cascades prevent orphans. [Vector drift](runbooks/vector-drift.md) has SQL to check.

## Query records

Each question inserts a `queries` row as `streaming` before any provider call, and finishes it as `completed`, `failed`, or `cancelled`. The finish write uses its own short timeout, so a client disconnect still records `cancelled`. Eval runs write the same rows with `origin=eval`. Dashboard aggregates read only `origin=live`.
