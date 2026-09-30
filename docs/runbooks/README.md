# Runbooks

These procedures use the Compose layout in this repo. SQL below never selects questions, answers, document bodies, embeddings, password hashes, or session token hashes.

| Symptom | Runbook |
| --- | --- |
| Embedding or LLM calls fail | [Provider outage](provider-outage.md) |
| Jobs sit in `queued` or `retrying` | [Stuck queue](stuck-queue.md) |
| A job is `dead` | [Dead job](dead-job.md) |
| `make migrate` fails or the schema is dirty | [Migration failure](migration-failure.md) |
| Answers are slow | [High latency](high-latency.md) |
| Disk is full | [Disk exhaustion](disk-exhaustion.md) |
| Chunks and vectors disagree | [Vector drift](vector-drift.md) |
| Take a database backup | [Backup](backup.md) |
| Restore a database backup | [Restore](restore.md) |
| Admin cannot sign in | [Admin recovery](admin-recovery.md) |

Start from health:

```bash
curl -fsS http://127.0.0.1:8080/health/live
curl -fsS http://127.0.0.1:8080/health/ready
```

`/health/ready` returns 503 when Postgres is down. Traces and metrics need `make up-observe`.
