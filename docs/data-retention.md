# Data retention and deletion

Everything RagDesk stores is in Postgres. The only files on disk are the database volume, the metrics volumes, and the eval report.

## What is stored

| Data                 | Table                                                      | Contains text                                                        |
| -------------------- | ---------------------------------------------------------- | -------------------------------------------------------------------- |
| Organizations, users | `organizations`, `users`                                   | Names, emails, Argon2id password hashes                              |
| Sessions             | `sessions`                                                 | SHA-256 hash of the session token, and when it expires               |
| Documents            | `documents`                                                | The full stored text of the file                                     |
| Chunks               | `chunks`                                                   | Chunk text and heading path                                          |
| Embeddings           | `chunk_embeddings_pgvector`                                | Vectors only. A vector is a list of numbers used for search.         |
| Ingestion jobs       | `ingestion_jobs`                                           | Status and a short last error, with secrets removed                  |
| Questions            | `queries`                                                  | Question, answer, tokens, latency, model, prompt version             |
| What was retrieved   | `query_retrievals`                                         | Which chunks were found and which were sent to the model             |
| Feedback             | `feedback`                                                 | Rating and an optional comment of up to 2000 characters              |
| Eval                 | `eval_datasets`, `eval_cases`, `eval_runs`, `eval_results` | Eval questions, expected answers, judge notes, and the settings used |

Model providers receive chunk text while indexing, and the question plus selected chunks while answering. What they keep follows that provider's terms. Local Ollama and LM Studio send nothing off the machine.

Logs, traces, and metrics do not contain questions, answers, or document text. See [Logs, traces, and metrics](observability.md). Grafana, Prometheus, and Jaeger data live in their own Docker volumes.

## How long data is kept

RagDesk does not delete old rows on its own. Rows stay until you delete them.

- **Sessions** stop working after 7 days, or at logout. Logout deletes the row. Expired rows from users who never logged out stay until you delete them.
- **Questions, retrieval rows, feedback, and eval rows** are kept until you delete them. The dashboard reads at most `DASHBOARD_MAX_RANGE_DAYS` of history, but older rows remain.
- **Finished and failed ingestion jobs** stay until their document is deleted.

To delete old data, run SQL during a quiet period, after a [backup](runbooks/backup.md). For example, to drop live questions older than 180 days (retrieval rows and feedback go with them):

```sql
DELETE FROM queries WHERE origin = 'live' AND created_at < now() - interval '180 days';
DELETE FROM sessions WHERE expires_at < now();
```

Eval questions are referenced by `eval_results`. Delete the eval runs before deleting their `origin = 'eval'` questions.

## Deleting a document

`DELETE /api/v1/admin/documents/{id}`, or the delete button on the admin documents page, removes:

- the document row and its full text,
- all chunks,
- all vectors,
- its ingestion jobs,
- `query_retrievals` rows that pointed at its chunks.

The delete finishes in the background. The document stops appearing in answers as soon as it is marked `deleting`, and the worker removes the rows shortly after. See [How data stays in sync](consistency.md#deletes-finish-in-two-steps).

A document delete leaves these in place:

- **Past answers.** `queries.answer` may quote or rephrase the deleted document. Delete those question rows with SQL if the content must be gone.
- **Feedback comments** on those answers.
- **Backups** taken before the delete.
- **Copies held by a hosted model provider**, under that provider's terms.

## Deleting users and organizations

There is no API for this yet. Deleting a user deletes that user's `sessions`. Every other table points at `organizations` and `users` without deleting children automatically, so an organization has to be emptied table by table. Do this in one transaction, child rows first. Remove documents through the document delete above, or with a direct delete that also removes chunks and vectors.

## Backups

One `pg_dump` covers everything above, including vectors. A dump contains document text, questions, and answers, so store it with the same care as the database. Procedures: [Backup](runbooks/backup.md) and [Restore](runbooks/restore.md).

Restoring an older dump brings back documents and questions deleted after that dump was taken. Repeat any required deletions after a restore.

## Reset

`RESET_CONFIRM=yes make reset` deletes every Compose volume: the database, Ollama models, and metrics data. This cannot be undone.
