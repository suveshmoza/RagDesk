# Data retention and deletion

Everything RagDesk stores is in Postgres. Nothing is written to local disk except the database volume, telemetry volumes, and the eval report file.

## What is stored

| Data                 | Table                                                      | Contains text                                                     |
| -------------------- | ---------------------------------------------------------- | ----------------------------------------------------------------- |
| Organizations, users | `organizations`, `users`                                   | Names, emails, Argon2id password hashes                           |
| Sessions             | `sessions`                                                 | SHA-256 token hash and expiry only                                |
| Documents            | `documents`                                                | Full canonical document text                                      |
| Chunks               | `chunks`                                                   | Chunk text and heading path                                       |
| Embeddings           | `chunk_embeddings_pgvector`                                | Vectors only                                                      |
| Ingestion jobs       | `ingestion_jobs`                                           | Status and a sanitized last error                                 |
| Queries              | `queries`                                                  | Question, answer, tokens, latency, model, prompt version          |
| Retrievals           | `query_retrievals`                                         | Which chunks were retrieved and selected for a query              |
| Feedback             | `feedback`                                                 | Rating and an optional comment of up to 2000 characters           |
| Eval                 | `eval_datasets`, `eval_cases`, `eval_runs`, `eval_results` | Eval questions, expected answers, judge reasons, config snapshots |

Model providers receive chunk text during indexing, and questions with selected chunks during answering. What they keep is governed by the provider's terms. Local Ollama and LM Studio send nothing off the machine.

Logs, traces, and metrics do not contain questions, answers, or document text. See [Observability](observability.md). Grafana, Prometheus, and Jaeger data live in their own Docker volumes.

## Retention

RagDesk has no automatic retention policy. Rows stay until deleted.

- **Sessions** stop working after 7 days or at logout. Logout deletes the row. Expired rows that never logged out stay until you delete them.
- **Queries, retrievals, feedback, and eval rows** are kept indefinitely. The dashboard reads them for trends over at most `DASHBOARD_MAX_RANGE_DAYS`, but nothing is purged.
- **Succeeded and dead ingestion jobs** are kept until their document is deleted.

To purge old data, run SQL during a quiet period, after a [backup](runbooks/backup.md). For example, to drop live queries older than 180 days (retrievals and feedback cascade):

```sql
DELETE FROM queries WHERE origin = 'live' AND created_at < now() - interval '180 days';
DELETE FROM sessions WHERE expires_at < now();
```

Eval queries are referenced by `eval_results`. Delete the eval runs before deleting their `origin = 'eval'` queries.

## Deleting a document

`DELETE /api/v1/admin/documents/{id}`, or the delete button on the admin documents page, removes:

- the document row and its full text,
- all chunks,
- all vectors,
- its ingestion jobs,
- `query_retrievals` rows that pointed at its chunks.

The delete is asynchronous. The document stops appearing in answers as soon as it is marked `deleting`, and the worker removes the rows shortly after. See [Consistency model](consistency.md#deletes-are-eventually-consistent).

A document delete does **not** remove:

- **Past answers.** `queries.answer` may quote or paraphrase the deleted document. Delete those queries with SQL if the content must be gone.
- **Feedback comments** on those answers.
- **Backups** taken before the delete.
- **Copies held by a hosted provider**, under that provider's retention terms.

## Deleting users and organizations

There is no API for this yet. `sessions` cascade from `users`. Every other table references `organizations` and `users` without cascade, so an org must be emptied table by table. Do this in a transaction, children first. Documents go through the document delete above, or a direct delete that cascades to chunks and vectors.

## Backups

One `pg_dump` covers everything above, including vectors. A dump holds document text, questions, and answers, so store it as carefully as the database. Procedures: [Backup](runbooks/backup.md) and [Restore](runbooks/restore.md).

Restoring an older dump brings back documents and queries deleted since it was taken. Re-apply any required deletions after a restore.

## Reset

`RESET_CONFIRM=yes make reset` deletes every Compose volume: the database, Ollama models, and telemetry. It cannot be undone.
