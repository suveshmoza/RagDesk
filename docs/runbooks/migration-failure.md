# Migration failure

`make migrate` exits non-zero, or the API logs that the database is unavailable after a schema change.

## Check

```bash
make migrate
docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT version, dirty FROM schema_migrations;"
```

`dirty = true` means a migration stopped halfway. Later migrations will refuse to run.

Read the matching file in `backend/migrations/` for that version. The migrate command redacts `DATABASE_URL` from its own errors. If the database error still contains a password, do not copy it into chat or tickets.

## Recover

1. Leave the API and worker stopped while you inspect: `docker compose stop api worker`.
2. If the migration did not apply, fix the SQL and run `make migrate` again only when `dirty` is false.
3. If `dirty` is true, compare the database to that migration's `.up.sql`. Repair the objects that partially applied, then clear the dirty flag only after the schema matches that version. `golang-migrate` force is a last resort and can mark a version applied when it is not. Do not force a version you have not read.
4. Start the processes again: `docker compose start api worker`.
5. `curl -fsS http://127.0.0.1:8080/health/ready` should return 200.

Do not restore a dump and then run a newer migration without reading [Restore](restore.md).
