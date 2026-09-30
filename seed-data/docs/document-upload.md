# Document upload limits

Northstar Desk stores one knowledge base per organization. Uploads become searchable only after the ingest worker finishes indexing them.

## Who can upload

Only admins can upload, replace, or delete documents.
Members who call the upload API receive a forbidden response. The document is not stored.
An invite that is still pending does not grant upload access.

## Supported formats

Northstar Desk accepts Markdown (`.md`, `.markdown`) and plain text (`.txt`) uploads in the MVP.
HTML, PDF, and Office formats are rejected with an unsupported-type error.

The file extension decides the type. A PDF renamed to `.txt` is stored as plain text and is not parsed as a PDF.
Markdown may contain fenced code blocks. Those blocks are kept as text. Images, HTML tags, and remote links are not fetched or transcribed.

## File names and text

Files must be UTF-8. A byte-order mark at the start of the file is stripped.
The file name may be up to 180 characters. Characters other than letters, numbers, spaces, dots, hyphens, and underscores are replaced with a hyphen in the stored title.
If the Markdown file starts with a level-1 heading, that heading is the document title. Otherwise the file name is the title.
Plain-text files always use the file name as the title. A first line that looks like a heading is still body text.

## Size and rate limits

The default maximum upload size is 2 MiB per file.
Admins may upload up to 30 documents per minute per organization.
Duplicate content (same SHA-256 after newline normalization) returns a conflict and does not create a second document.

Empty files, and files whose body is only whitespace, are rejected.
A file over 2 MiB is rejected before a document row is created. Raising the limit is an operator setting, not a per-plan setting.
The per-minute cap counts successful accepts only. Rejected uploads do not consume a slot.

## After upload

New uploads start as `pending`, move to `indexing` while the worker embeds chunks, then become `ready`.
Failures set status to `failed`; admins can retry from the documents API.
Deletes are asynchronous: the document shows `deleting` until vectors and rows are removed.

A document is not returned by search while it is `pending`, `indexing`, `failed`, or `deleting`.
Retrying a failed document reuses the same document id and enqueues a new index job. It does not create a second document.
Deleting a `ready` document removes it from search before the row disappears. Queries that were already running may still cite a chunk from that document until they finish.

## Replacing a document

There is no in-place edit. To change content, delete the document and upload the new file.
The new file gets a new document id. Old citations that named the deleted id no longer resolve.
Uploading a file whose normalized body matches a document that is still `deleting` returns a conflict until the delete finishes.
