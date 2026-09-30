# Backup

The system of record is Postgres, including pgvector embeddings. One dump covers documents, chunks, jobs, users, and vectors.

The dump contains document text and questions. Store it where you would store the database. Do not attach it to an issue or paste it into logs.

## Take a dump

From the repo root, with the core stack up:

```bash
set -a
. ./.env
set +a
docker compose exec -T postgres pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc > "ragdesk-$(date +%Y%m%dT%H%M%S).dump"
```

Confirm the file is non-empty (`ls -l ragdesk-*.dump`). Do not commit it.

Prometheus, Grafana, and Jaeger volumes are local telemetry. They are not part of this backup.

Restore with [Restore](restore.md).
