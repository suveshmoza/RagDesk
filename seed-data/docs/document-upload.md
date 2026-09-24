# Document upload limits

## Supported formats

Northstar Desk accepts Markdown (`.md`, `.markdown`) and plain text (`.txt`) uploads in the MVP.
HTML, PDF, and Office formats are rejected with an unsupported-type error.

## Size and rate limits

The default maximum upload size is 2 MiB per file.
Admins may upload up to 30 documents per minute per organization.
Duplicate content (same SHA-256 after newline normalization) returns a conflict and does not create a second document.

## After upload

New uploads start as `pending`, move to `indexing` while the worker embeds chunks, then become `ready`.
Failures set status to `failed`; admins can retry from the documents API.
Deletes are asynchronous: the document shows `deleting` until vectors and rows are removed.
