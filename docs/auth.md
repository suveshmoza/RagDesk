# Authentication and authorization

RagDesk uses local email and password accounts with server-side sessions in an HttpOnly cookie. SSO is not part of v1.

## Accounts and organizations

- Each user belongs to one organization and has the role `admin` or `member`.
- Emails are unique per organization. Sign-in takes the org slug, the email, and the password.
- `make bootstrap` creates the first organization and admin from `BOOTSTRAP_*` in `.env`. It is meant to run once. There is no sign-up endpoint and no user-management API yet.
- Passwords are hashed with Argon2id: 64 MiB memory, 1 iteration, 4 lanes, a 16-byte salt, and a 32-byte key, stored in PHC format.

## Sessions

`POST /api/v1/auth/login` with `{"org_slug", "email", "password"}`:

1. The server looks up the org and user and verifies the password. An unknown org, unknown email, and wrong password all return the same `401`.
2. It creates 32 random bytes as the session token and stores only the SHA-256 hash in `sessions`.
3. It sets two cookies, both valid for 7 days:

| Cookie            | HttpOnly | Purpose                                   |
| ----------------- | -------- | ----------------------------------------- |
| `ragdesk_session` | yes      | Raw session token.                        |
| `ragdesk_csrf`    | no       | CSRF token the frontend reads and echoes. |

Both cookies are `SameSite=Lax` and `Path=/`. They are `Secure` when `APP_ENV=production`, which requires HTTPS in front of the stack.

On each request the server hashes the cookie value and loads the session, user, and organization in one query. It accepts the session only while `expires_at` is in the future. `POST /api/v1/auth/logout` deletes the session row and clears both cookies.

Sessions do not slide. A user signs in again after 7 days.

## CSRF

Authenticated `POST`, `PUT`, `PATCH`, and `DELETE` requests must send an `X-CSRF-Token` header equal to the `ragdesk_csrf` cookie. The comparison is constant-time. `GET`, `HEAD`, and `OPTIONS` skip the check. Login is exempt because there is no session yet. Logout without a session returns `204` without checking.

## Authorization

The session supplies the user id, org id, and role. Handlers never read `org_id` from the path, query string, headers, or body, and every database query filters on the session's org. A resource from another org returns `404`, the same as a missing one, so ids cannot be probed across tenants.

| Route                                     | Anonymous | Member                 | Admin                                       |
| ----------------------------------------- | --------- | ---------------------- | ------------------------------------------- |
| `POST /api/v1/auth/login`                 | yes       | yes                    | yes                                         |
| `GET /api/v1/auth/me`                     | 401       | yes                    | yes                                         |
| `POST /api/v1/auth/logout`                | 204       | yes                    | yes                                         |
| `POST /api/v1/queries`                    | 401       | yes                    | yes                                         |
| `PUT /api/v1/queries/{id}/feedback`       | 401       | own org                | own org                                     |
| `GET /api/v1/dashboard/*`                 | 401       | yes                    | yes                                         |
| `GET /api/v1/documents/{id}`              | 401       | own org, metadata only | own org; `?include_content=1` adds the body |
| `GET /api/v1/admin/ping`                  | 401       | 403                    | yes                                         |
| `GET/POST /api/v1/admin/documents`        | 401       | 403                    | yes                                         |
| `DELETE /api/v1/admin/documents/{id}`     | 401       | 403                    | yes                                         |
| `POST /api/v1/admin/documents/{id}/retry` | 401       | 403                    | yes                                         |

Mutating routes also require CSRF. The frontend redirects a signed-out user to `/login` and a member who opens an admin page to `/forbidden`. The API enforces the same rules on its own.

Postgres row-level security is not enabled. Org scoping is enforced in the application and covered by handler tests.

## Rate limits

The limits are in-memory sliding windows per API process. They reset on restart and are not shared between replicas.

| Action   | Limit             | Keyed by  |
| -------- | ----------------- | --------- |
| Login    | 10 per 15 minutes | client IP |
| Upload   | 30 per hour       | client IP |
| Question | 30 per minute     | user      |
| Feedback | 60 per minute     | user      |

A limited request gets `429 {"error": "too many requests"}`.

The client IP is the first `X-Forwarded-For` entry when that header is present, otherwise the socket address. Put the API behind a proxy that overwrites `X-Forwarded-For`. Otherwise a client can change the header to dodge the per-IP limits. See [Security](security.md).

## Locked out

If the only admin cannot sign in, follow [Admin recovery](runbooks/admin-recovery.md).
