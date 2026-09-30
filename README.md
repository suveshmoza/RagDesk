# RagDesk

A self-hostable RAG support bot with grounded citations and a built-in eval harness to measure answer quality.

## Architecture

```mermaid
flowchart LR
    browser["Browser"]

    subgraph core["Core services (make up)"]
        frontend["Frontend<br/>Next.js :3000"]
        api["API<br/>Go :8080"]
        worker["Ingest worker<br/>Go"]
        postgres[("Postgres + pgvector<br/>documents, chunks, embeddings,<br/>jobs, queries, evals")]
    end

    subgraph models["Model providers (configured in .env)"]
        embed["Embedding<br/>Ollama or OpenAI-compatible"]
        llm["Generation<br/>Ollama or OpenAI-compatible"]
    end

    subgraph observe["Observability (make up-observe)"]
        otel["OTel collector"]
        jaeger["Jaeger"]
        prometheus["Prometheus"]
        grafana["Grafana"]
    end

    evalcli["make eval<br/>cmd/eval"]

    browser -->|"session cookie"| frontend
    frontend -->|"/api/v1, typed SSE"| api
    api -->|"store upload, enqueue index job"| postgres
    worker -->|"claim job, write chunks and vectors"| postgres
    worker -->|"embed chunks"| embed
    api -->|"embed question, vector search"| embed
    api -->|"stream grounded answer"| llm
    api -->|"org-scoped retrieval"| postgres
    evalcli -->|"retrieve and generate in-process"| postgres
    evalcli --> embed
    evalcli --> llm

    api -.->|"traces"| otel
    worker -.->|"traces"| otel
    otel -.-> jaeger
    prometheus -.->|"scrape :9091"| api
    prometheus -.->|"scrape :9091"| worker
    grafana -.-> prometheus
    grafana -.-> jaeger
```

Uploads are stored and enqueued by the API. The worker chunks, embeds, and writes vectors, then marks the document `ready`. A question is embedded, searched only within the caller's organization, and answered from the selected chunks with citations. `make eval` runs the same retrieval and generation code without HTTP and records its runs in Postgres. Observability services are optional and run only under `make up-observe`.

## Requirements

- Docker with Compose v2, and Go 1.26+ for the `make migrate`, `bootstrap`, `seed`, and `eval` helpers.
- About 8 GB of free RAM for the default local models. 16 GB is comfortable. Hosted models need far less.
- No API keys for the default Ollama setup. An OpenAI-compatible provider needs `OPENAI_API_KEY`.

Details: [Getting started](docs/getting-started.md#requirements).

## Quickstart

```bash
make setup        # create .env once, build and start Postgres, API, worker, frontend
make migrate      # apply database migrations
make bootstrap    # create the first org and admin from BOOTSTRAP_* in .env
# set OLLAMA_BASE_URL=http://ollama:11434 in .env, then:
make up-ollama
docker compose exec ollama ollama pull nomic-embed-text
docker compose exec ollama ollama pull llama3.2
make seed         # enqueue the sample documents; the worker indexes them
```

Open <http://localhost:3000> and sign in with org `local` and the `BOOTSTRAP_ADMIN_*` credentials. Host-run setup, other providers, and everyday commands are in [Getting started](docs/getting-started.md).

## Models and providers

Embedding, generation, and vector search sit behind small Go interfaces. Ollama and any OpenAI-compatible server (OpenAI, LM Studio, OpenRouter) work for both embedding and generation. pgvector is the vector store, and the embedding model must return 768 dimensions. See [Providers](docs/providers.md).

## How it stays consistent

Postgres holds documents, chunks, vectors, and the job queue. Uploads and deletes commit together with their job. Workers claim jobs with leases and retry with backoff. A reconciler repairs stale leases and stuck deletes. Deletes are eventually consistent: a document leaves search immediately and its rows go shortly after. See [Consistency model](docs/consistency.md).

## Auth and API

Local accounts with Argon2id passwords, an HttpOnly session cookie, and a double-submit CSRF token. Roles are `admin` and `member`. The organization always comes from the session, never from the request. Answers stream as typed Server-Sent Events: `meta`, `token`, `citation`, `done`, `error`. See [Authentication](docs/auth.md), [HTTP API](docs/api.md), and [`api/openapi.yml`](api/openapi.yml).

## Evaluation

`make eval` scores a versioned, hash-locked question set. It reports:

- retrieval quality: precision@k, recall@k, MRR, nDCG
- abstention accuracy and citation correctness
- latency and cost
- tenant-isolation and prompt-leak checks, which fail the run
- judge scores, marked as not ground truth

See [Eval methodology](docs/eval.md).

## Operations

- **Observability.** `make up-observe` adds Grafana, Jaeger, and Prometheus on localhost. Questions, answers, and document text are kept out of telemetry. See [Observability](docs/observability.md).
- **Security.** See [Security](docs/security.md) for trust boundaries, prompt-injection defenses, and a checklist before exposing the stack.
- **Data.** See [Data retention and deletion](docs/data-retention.md) for what is stored, what a delete removes, and backups.
- **When something breaks.** See [Troubleshooting](docs/troubleshooting.md) and the [runbooks](docs/runbooks/README.md), which include backup and restore.

All pages: [docs/](docs/README.md).

## Repository layout

| Path         | Purpose                                 |
| ------------ | --------------------------------------- |
| `backend/`   | Go API, ingest worker, CLIs, migrations |
| `frontend/`  | Next.js App Router UI                   |
| `api/`       | OpenAPI contract                        |
| `docs/`      | Architecture, operations, and runbooks  |
| `seed-data/` | Sample knowledge base and eval datasets |
| `infra/`     | Observability and local provider config |

## License

MIT — see [LICENSE](./LICENSE)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md)
