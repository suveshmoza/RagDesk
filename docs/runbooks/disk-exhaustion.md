# Disk exhaustion

Postgres, Prometheus, Grafana, or Jaeger fails with disk-full errors, or the host is out of space.

## Check

```bash
df -h
docker system df
```

Compose volumes: `postgres_data` (documents, chunks, embeddings, jobs), `prometheus_data` (7 day retention), `grafana_data`, `jaeger_data`.

## Recover

1. Stop the observability profile before you delete its data. Metrics and traces are replaceable. The Postgres volume is not.

   ```bash
   docker compose --profile observability stop prometheus grafana jaeger otel-collector
   ```

2. Reclaim builder cache if `docker system df` shows it is large:

   ```bash
   docker builder prune
   ```

3. Do not run `docker volume rm` on `postgres_data`. Take a backup first if you must move the database ([Backup](backup.md)).
4. After free space returns, start the stack again: `make up-observe` or `make up`.
5. Confirm `curl -fsS http://127.0.0.1:8080/health/ready`.

If Postgres itself filled the disk, it may need a restart after space is freed: `docker compose restart postgres`, then the API and worker.
