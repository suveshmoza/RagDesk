# Troubleshooting

Start with health, then logs:

```bash
make smoke
curl -s http://127.0.0.1:8080/health/ready
docker compose logs --since 10m api worker
```

Logs contain ids, error kinds, and provider names. They do not contain questions or document text.

For problems that already have a written procedure, use the [runbooks](runbooks/README.md).

## Setup

### `/health/ready` returns 503

The body names the failing check. `database: unavailable` means Postgres is down or `DATABASE_URL` is wrong. Run `docker compose ps postgres`. Processes on the host need `localhost:5432`. Containers use `postgres:5432`, which Compose sets for you.

### `config error: …` at startup

The API and worker check `.env` before doing anything else. The message names the variable. Common causes:

- `SESSION_SECRET` is shorter than 16 characters.
- `OPENAI_API_KEY` is empty while a provider is `openai`. Use any placeholder for LM Studio.
- A provider value is not one of the supported names.

### `unsupported llm provider "anthropic"` or `unsupported vector provider`

That value passes the config check but has no client yet. See [Providers](providers.md#what-works-today).

### `make seed` says the seed data directory is not found

`make seed` runs from `backend/`. A relative `SEED_DATA_DIR` in `.env` is resolved from that directory. Remove the line to use the default (`<repo>/seed-data`), or set an absolute path.

### Seeded documents stay `pending`

`make seed` only queues the work. The worker does the indexing. Check that the worker is running (`docker compose ps worker`, or your host-run worker) and read its log.

### Port already in use

`make doctor` lists ports 3000, 8080, and 5432. Change `FRONTEND_PORT`, `API_PORT`, or `POSTGRES_PORT` in `.env`. If you change `POSTGRES_PORT`, also update the host `DATABASE_URL`.

### The browser blocks API calls

`NEXT_PUBLIC_API_BASE_URL` must be empty. The browser calls the site's own `/api` path, and Next.js forwards it to the API. A value such as `http://localhost:8080` makes the browser block the call (a CORS error).

## Models and providers

### The worker cannot reach Ollama

Inside a container, `localhost` is the container itself. Compose copies `OLLAMA_BASE_URL` from `.env` into the API and worker, so the example value `http://localhost:11434` is what those containers will use.

- Ollama in Compose (`make up-ollama`): `OLLAMA_BASE_URL=http://ollama:11434`.
- Ollama installed on the host, app in Compose: `OLLAMA_BASE_URL=http://host.docker.internal:11434`.
- App running on the host: `OLLAMA_BASE_URL=http://localhost:11434`.

The same rule applies to `OPENAI_BASE_URL` for LM Studio (`host.docker.internal:1234` from containers). After changing `.env`, run `make up` again so the containers pick it up.

### Jobs fail with `unavailable` right away

Usually the model has not been downloaded or loaded. The server returns `404`, and RagDesk reports that as `unavailable`.

- Ollama: `docker compose exec ollama ollama list`, then `ollama pull <model>`.
- LM Studio: load the model and check that the id matches `GET /v1/models`.

### `embedding dimension mismatch`

The embedding model returned something other than 768 numbers. Use a model that returns 768, such as `nomic-embed-text`, or an OpenAI-compatible model that honors `dimensions: 768`. Indexing marks the document `failed` because this error will not succeed on retry. Fix the model, then retry the document from the admin page.

### Provider rate limit (429)

Hosted free tiers, such as OpenRouter's `:free` models, allow few requests per minute.

- **Indexing.** Each embedding batch is tried four times over about a minute. The job is then tried again, waiting longer each time, up to five attempts. Documents may sit in `indexing` for a while, and the job ends `dead` if the limit lasts. Retry from the admin page once the limit resets.
- **Live questions.** No retry. The stream returns `provider_unavailable`.
- **Eval.** Each call is tried four times. Cases that still fail show `error` in the table.

You can wait and retry, use a paid tier, switch to a local model, or run eval with `--judge=off` to cut the model calls in half.

### Answers are slow

On a CPU, larger local models are slow. Try `llama3.2:1b` or another small model. With `make up-observe`, a `query.stream` trace in Jaeger shows whether the time went to embedding, vector search, or the answer. See [High latency](runbooks/high-latency.md).

### Every answer is "I do not have enough information…"

The bot refused to answer. The model was never called. Check:

- that the documents are `ready`, on the admin documents page;
- that they were indexed with the current `EMBEDDING_MODEL`. Vectors from a different model do not match questions. Re-upload or retry after changing models.
- `meta.abstain_reason` on the stream. `no_context` means nothing was found. `low_coverage` or `low_score` means the matches were weak. `ANSWERABILITY_MIN_COVERAGE` and `ANSWERABILITY_MIN_TOP_SCORE` set those cutoffs.

## Documents

### A document is stuck in `indexing`

Either the worker is still retrying a provider error, or every attempt failed and the job is `dead`. Check the worker log for `job failed`. When the job is dead, fix the cause and use **Retry** on the admin page. See [Stuck queue](runbooks/stuck-queue.md) and [Dead job](runbooks/dead-job.md).

### Upload returns 409

The same content already exists in this organization. The response includes the existing `document_id`.

### Upload returns 415 or 413

Only `.md`, `.markdown`, and `.txt` are accepted, up to `MAX_UPLOAD_BYTES` (default 2 MiB).

### A document stays `deleting`

The worker runs deletes. If it was down, the cleanup pass queues the delete again after `RECONCILE_STUCK_DELETING_MIN` minutes once the worker is back.

## Eval

### `database error` near the end of a long run

The run's time limit ran out, and the next database write reported that as a generic database error. The limit is 60 minutes. Slow providers, or providers that keep rate-limiting, can exceed it. Run with `--judge=off`, or use a faster provider.

### `dataset version already loaded with a different content hash`

`cases.json` or `manifest.json` changed after that version was first run. Copy the directory to a new version (for example `v3`), set its manifest `version`, and point `--dataset` at it.

### Cases fail with `doc … not found` or `heading … not found`

The sample documents are not indexed in the eval organization, or a heading in the question set no longer matches the document. Run `make seed`, wait for the worker, and check `--org`.
