# Restore

Restoring replaces the current database, including users, sessions, documents, and vectors. Stop writers first.

## Steps

1. Take a fresh dump of the current database if you might still need it ([Backup](backup.md)).
2. Stop the API and worker so they do not write during the restore:

   ```bash
   docker compose stop api worker
   ```

3. Restore the custom-format dump:

   ```bash
   set -a
   . ./.env
   set +a
   docker compose exec -T postgres pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner < ragdesk.dump
   ```

   `--clean` drops objects before recreating them. Point it at the dump you intend to keep.

4. Start the processes:

   ```bash
   docker compose start api worker
   curl -fsS http://127.0.0.1:8080/health/ready
   ```

5. Check counts without reading bodies:

   ```bash
   docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
     "SELECT status, count(*) FROM documents GROUP BY status;"
   ```

If the dump is from an older migration than the code, run `make migrate` only after the API and worker are stopped, then start them. If migrate reports dirty, follow [Migration failure](migration-failure.md).
