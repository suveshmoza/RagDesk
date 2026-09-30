# Admin recovery

Use this when an admin cannot sign in. This build has no password-reset command. Bootstrap creates the first admin only when none exist.

## Known password, broken session

1. Confirm the API is up: `curl -fsS http://127.0.0.1:8080/health/ready`.
2. Find the admin without printing secrets:

   ```bash
   docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
     "SELECT id, email, role FROM users WHERE role = 'admin';"
   ```

3. Clear that user's sessions. Do not select `token_hash` or `password_hash`:

   ```bash
   docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
     "DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE role = 'admin' AND email = 'admin@local.test');"
   ```

   Use the email you saw in the previous query.

4. Sign in again at <http://localhost:3000/login>.

## No admin row

```bash
docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c \
  "SELECT count(*) FROM users WHERE role = 'admin';"
```

If the count is 0, run `make bootstrap` with `BOOTSTRAP_*` set in `.env`. If the count is greater than 0, bootstrap returns "already completed" and does not change the password.

## Lost password

Do not update `password_hash` in SQL. There is no supported reset. For a local demo database, the practical path is to restore a backup that still has a known admin ([Restore](restore.md)), or to keep the bootstrap password written down outside the database. Deleting the admin user fails while `queries` rows reference that user, so do not delete users to force bootstrap.
