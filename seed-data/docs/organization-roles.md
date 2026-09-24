# Organization roles

## Roles

Northstar Desk has two roles: `admin` and `member`.

Admins can upload, delete, and retry documents, and manage members.
Members can ask questions and view documents in their organization but cannot mutate the corpus.

## Org isolation

Users never supply `org_id` from the browser for authorization.
Every query and mutation is scoped to the session org.
Cross-organization document IDs return not found, not forbidden, to avoid leaking existence.

## Invites

Member invites are email-based and expire after seven days.
Revoking a member ends their sessions immediately.
