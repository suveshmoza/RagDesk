# How data stays in sync

Postgres is the copy that matters for documents, chunks, jobs, questions, and (through pgvector) embeddings. Work that calls a model runs in the ingest worker, outside the HTTP request. Three rules hold:

- An accepted upload or delete always has a job.
- Running a job twice leaves the same result as running it once.
- A periodic cleanup pass repairs states a crash can leave behind.

A job may run more than once. That is safe. With pgvector, chunks and their vectors live in the same database, and deleting a chunk deletes its vector too.

## Document status

```mermaid
stateDiagram-v2
    [*] --> pending: upload (document + index job in one transaction)
    pending --> indexing: worker takes the job
    indexing --> ready: chunks embedded and saved
    indexing --> failed: permanent error
    failed --> pending: admin retry
    ready --> deleting: admin delete
    pending --> deleting: admin delete
    failed --> deleting: admin delete
    indexing --> deleting: admin delete
    deleting --> [*]: worker deletes vectors, then the row
    ready --> failed: cleanup finds zero chunks
```

| Status     | Meaning                                                                                                      | Used in answers |
| ---------- | ------------------------------------------------------------------------------------------------------------ | --------------- |
| `pending`  | Accepted, index job queued.                                                                                  | no              |
| `indexing` | The worker is splitting and embedding. A document also stays here when every retry has been used; see below. | no              |
| `ready`    | Chunks and vectors are present.                                                                              | yes             |
| `failed`   | Permanent error, such as empty content, a bad API key, or a vector of the wrong length.                      | no              |
| `deleting` | Delete accepted; the worker has not finished.                                                                | no              |

Only `ready` documents can appear in an answer. Search drops any hit whose document is in another status, or whose vector was built from an older version of the document.

## Job queue

`ingestion_jobs` is the queue. The two operations are `index` and `delete`.

| Job status  | Meaning                                                           |
| ----------- | ----------------------------------------------------------------- |
| `queued`    | Waiting for a worker.                                             |
| `running`   | Taken. `lease_expires_at` is when the hold runs out.              |
| `retrying`  | Failed in a way that can be tried again. `available_at` is later. |
| `succeeded` | Done.                                                             |
| `dead`      | Out of attempts, or failed in a way that will not succeed later.  |

- **Take a job.** Workers lock a row and skip rows another worker already holds, so two workers never take the same job. Each take holds the job for one minute and renews that hold every 30 seconds. A job is cancelled after 10 minutes of work.
- **Retry.** A failure that can succeed later (timeout, rate limit, provider down) increases `attempt_count` and waits before the next try. The wait starts at 1 second, grows each time, adds a little randomness, and caps at 1 minute. After `max_attempts` (5) the job is `dead`.
- **Permanent failure.** A bad API key, a request the provider rejects, or a not-found error moves the job straight to `dead` and the document to `failed`. A model that is not loaded is different: the provider returns "unavailable", and that is retried.
- **Retries used up.** When a retryable failure uses every attempt, the job is `dead` and the document stays `indexing`. The admin retry endpoint accepts this case.
- **Trace id.** Each job stores the upload request's trace id, so the worker's trace continues the upload.

Inside one job, each embedding batch is also tried up to four times (waits of 5 s, 15 s, and 45 s) before the job-level retry takes over.

## Safe to repeat

- **Upload.** The hash of the normalized text is unique per organization. Uploading the same text again returns `409` with the existing document id. `make seed` uses this to skip documents already loaded.
- **Index.** The job deletes that document's chunks and inserts the new set in one transaction. Vectors are saved by chunk id, replacing any previous vector for that id. Running an index job twice leaves one set of chunks and vectors.
- **Delete.** A missing document counts as success. A second delete while one is already running returns the existing job.
- **Retry.** Allowed only when the document is `failed`, or its latest job is `dead`. Refused while the document is `deleting`.

## Deletes finish in two steps

`DELETE /api/v1/admin/documents/{id}` marks the document `deleting`, queues a `delete` job in the same transaction, and returns `202`. The document leaves search immediately because it is no longer `ready`. The worker then:

1. deletes the document's vectors,
2. deletes the document row.

Chunks, pgvector embeddings, ingestion jobs, and `query_retrievals` rows are removed with the document row. The UI shows `deleting` until the row is gone.

What a delete leaves behind is in [Data retention and deletion](data-retention.md).

## Cleanup pass

The worker runs a cleanup every `RECONCILE_EVERY_SEC` (default 30 seconds):

1. `running` jobs whose hold has expired go back to `retrying`. This covers a worker that crashed mid-job.
2. `ready` documents with zero chunks become `failed`.
3. Documents stuck in `deleting` longer than `RECONCILE_STUCK_DELETING_MIN` (default 10 minutes) with no active delete job get a new delete job.

Each pass handles up to 100 rows per step. A full scan for leftover vectors is not built. With pgvector, deleting a chunk deletes its vector, so leftovers should not remain. [Vector drift](runbooks/vector-drift.md) has SQL to check.

## Question records

Each question inserts a `queries` row as `streaming` before any model call, and finishes it as `completed`, `failed`, or `cancelled`. The finish write uses its own short timeout, so a client disconnect still records `cancelled`. Eval runs write the same rows with `origin=eval`. Dashboard totals read only `origin=live`.
