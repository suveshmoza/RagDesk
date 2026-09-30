# Billing and refunds

Northstar Desk is a fictional B2B support product used only for RagDesk demos.
Billing is per organization. The admin who created the workspace is the billing contact until another admin is named under **Settings → Billing**.

## Plans

Northstar Desk offers three plans: Starter, Growth, and Scale.
Starter includes one admin seat and 500 indexed documents.
Growth includes five admin seats and 5,000 indexed documents.
Scale is custom and billed annually.

Member seats are not capped on any plan. Only admin seats count toward the plan limit.
A document counts toward the limit once it reaches `ready`. Documents in `pending`, `indexing`, `failed`, or `deleting` do not count.
Scale customers agree a document cap in the order form. The cap is shown on the billing page and is not changed by uploading a file.

## Trials

Starter has no trial. The first Starter charge happens when the workspace is created.
Growth includes a 21-day trial with the Growth admin-seat and document limits.
The trial ends early if an admin adds a sixth admin seat or uploads past 5,000 ready documents.
Scale is sold by invoice and has no self-serve trial.

## Invoices

Invoices are emailed on the first business day of each month.
PDF invoices are available under **Settings → Billing → Invoices**.
Payment methods accepted: major credit cards and ACH for Scale customers.

Starter and Growth are billed monthly in USD. Scale is billed annually in USD.
A failed card payment is retried on day 3 and day 7. After the second retry fails, uploads are paused and existing documents stay readable.
ACH payments for Scale are due 30 days from the invoice date. A past-due Scale invoice does not pause the workspace until day 45.

## Taxes

Listed plan prices exclude tax.
US customers are charged sales tax from the billing address on the invoice.
Customers outside the US provide a tax ID under **Settings → Billing → Tax**. Northstar does not calculate VAT for them.

## Changing plans

An upgrade from Starter to Growth takes effect immediately. The difference is prorated on the next invoice.
A downgrade takes effect on the next invoice date. Until then, the higher limits still apply.
If a downgrade would leave the workspace over the new document cap, indexing of new uploads is blocked until ready documents are deleted down to the cap. Existing ready documents are not deleted automatically.
Moving to Scale is not self-serve. An admin emails `billing@northstar.example` with the current org slug.

## Refunds

Refund requests must be submitted within 14 days of the charge.
Partial-month refunds are prorated to the day for Growth and Scale.
Starter subscriptions are non-refundable after the first successful index job completes.
Contact `billing@northstar.example` with the invoice ID.

Refunds are issued to the original payment method. Credit-card refunds appear within 10 business days. ACH refunds appear within 15 business days.
A refund does not delete documents. The admin must delete the corpus separately if the workspace is closing.

## Cancellation

An admin cancels under **Settings → Billing → Cancel plan**.
Access continues until the end of the paid period. No further invoices are sent.
Ready documents remain searchable until 30 days after the paid period ends, then the corpus is deleted.
A cancelled workspace can be restored by the same admin within those 30 days. Restoration charges a new subscription and does not restore the refund window.
