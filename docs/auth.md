# Sign-in and access

RagDesk uses local email and password accounts. The server keeps the session and sends it to the browser as a cookie that page scripts cannot read (`HttpOnly`). Single sign-on is not part of v1.

## Accounts and organizations

- Each user belongs to one organization and has the role `admin` or `member`.
- Emails are unique inside an organization. Sign-in takes the org slug, the email, and the password.
- `make bootstrap` creates the first organization and admin from `BOOTSTRAP_*` in `.env`. Run it once. There is no sign-up endpoint and no user-management API yet.
- Passwords are hashed with Argon2id (a slow hash meant to resist guessing): 64 MiB of memory, 1 pass, 4 threads, a 16-byte salt, and a 32-byte hash, stored as standard Argon2 text.

## Sessions

`POST /api/v1/auth/login` with `{"org_slug", "email", "password"}`:

1. The server looks up the org and user and checks the password. An unknown org, an unknown email, and a wrong password all return the same `401`.
2. It creates 32 random bytes as the session token and stores only the SHA-256 hash of that token in `sessions`.
3. It sets two cookies, both valid for 7 days from sign-in. Using the app does not extend that time.

| Cookie            | Readable by page scripts | Purpose                                           |
| ----------------- | ------------------------ | ------------------------------------------------- |
| `ragdesk_session` | no (`HttpOnly`)          | The session token.                                |
| `ragdesk_csrf`    | yes                      | A second token the frontend copies into a header. |

Both cookies are `SameSite=Lax` (the browser sends them when you open this site, and withholds them from requests another site starts) and `Path=/`. They are `Secure` (HTTPS only) when `APP_ENV=production`.

On each request the server hashes the cookie value and loads the session, user, and organization in one query. It accepts the session only while `expires_at` is in the future. `POST /api/v1/auth/logout` deletes the session row and clears both cookies.

## CSRF

CSRF is a check that a state-changing request came from this app, not from another site that happens to have the cookie.

Authenticated `POST`, `PUT`, `PATCH`, and `DELETE` requests must send an `X-CSRF-Token` header equal to the `ragdesk_csrf` cookie. The comparison takes the same time whether the token matches or not. `GET`, `HEAD`, and `OPTIONS` skip the check. Login is exempt because there is no session yet. Logout without a session returns `204` and skips the check.

## Who can call what

The session supplies the user id, org id, and role. Handlers read `org_id` only from the session. Every database query filters on that org. A resource from another org returns `404`, the same as a missing one, so ids cannot be used to discover other organizations.

| Route                                     | Signed out | Member                 | Admin                                       |
| ----------------------------------------- | ---------- | ---------------------- | ------------------------------------------- |
| `POST /api/v1/auth/login`                 | yes        | yes                    | yes                                         |
| `GET /api/v1/auth/me`                     | 401        | yes                    | yes                                         |
| `POST /api/v1/auth/logout`                | 204        | yes                    | yes                                         |
| `POST /api/v1/queries`                    | 401        | yes                    | yes                                         |
| `PUT /api/v1/queries/{id}/feedback`       | 401        | own org                | own org                                     |
| `GET /api/v1/dashboard/*`                 | 401        | yes                    | yes                                         |
| `GET /api/v1/documents/{id}`              | 401        | own org, metadata only | own org; `?include_content=1` adds the body |
| `GET /api/v1/admin/ping`                  | 401        | 403                    | yes                                         |
| `GET/POST /api/v1/admin/documents`        | 401        | 403                    | yes                                         |
| `DELETE /api/v1/admin/documents/{id}`     | 401        | 403                    | yes                                         |
| `POST /api/v1/admin/documents/{id}/retry` | 401        | 403                    | yes                                         |

Routes that change data also require the CSRF header. The frontend sends a signed-out user to `/login` and a member who opens an admin page to `/forbidden`. The API enforces the same rules on its own.

Postgres is not set up to enforce these org filters itself. The application does, and handler tests cover it.

## Rate limits

These are hard limits, fixed in the API. Make sure to change them to fit your use case. They are counted in memory on each API process and reset when that process restarts.

| Action   | Limit             | Counted by |
| -------- | ----------------- | ---------- |
| Login    | 10 per 15 minutes | client IP  |
| Upload   | 30 per hour       | client IP  |
| Question | 30 per minute     | user       |
| Feedback | 60 per minute     | user       |

A limited request gets `429 {"error": "too many requests"}`.

The client IP is the first `X-Forwarded-For` entry when that header is present, otherwise the connection address. Put the API behind a proxy that sets `X-Forwarded-For` itself. If the API is reachable directly, a client can change the header and skip the per-IP limits. See [Security](security.md).

## Locked out

If the only admin cannot sign in, follow [Admin recovery](runbooks/admin-recovery.md).
