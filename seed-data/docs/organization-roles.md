# Organization roles

A person belongs to one Northstar Desk organization per login. The role on that membership decides what they can change.

## Roles

Northstar Desk has two roles: `admin` and `member`.

Admins can upload, delete, and retry documents, and manage members.
Members can ask questions and view documents in their organization but cannot mutate the corpus.

Admins can also cancel the plan, change the billing contact, and unlock password resets.
Members can read citations on answers they asked for. They cannot open the billing page or the member list.

## What members can do

A member can ask questions, read answers, and open the documents those answers cite, when the document is `ready`.
A member cannot upload, delete, retry, invite, change roles, or rename the organization.
A member who was an admin keeps no admin access after the role change. Their existing sessions are ended.

## Org isolation

Users never supply `org_id` from the browser for authorization.
Every query and mutation is scoped to the session org.
Cross-organization document IDs return not found, not forbidden, to avoid leaking existence.

The same rule applies to member lists, invoices, and index jobs. An id from another organization is reported as not found.
Search never returns chunks from another organization, even when the question names that organization.

## Invites

Member invites are email-based and expire after seven days.
Revoking a member ends their sessions immediately.

An admin sends an invite from **Settings → Members → Invite**. The invite names the role, `admin` or `member`, and cannot be changed after it is sent. Send a new invite to offer a different role.
Accepting an invite creates the membership and consumes the link. A second click shows that the invite is already used.
An email address that is already a member of the same organization cannot be invited again.

## Last admin

An organization must keep at least one admin.
The last admin cannot be demoted, removed, or have their invite revoked.
To leave, that admin first promotes another member to admin and then changes their own role.

## Audit

Uploads, deletes, retries, invites, role changes, and unlocks are written to the audit log with the actor's email and the time.
Members cannot read the audit log. Admins can read it under **Settings → Audit**.
The log does not include question text, answer text, or document bodies.
