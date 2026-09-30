# Getting started

## Requirements

### Software

| Tool                   | Needed for                                                                                    |
| ---------------------- | --------------------------------------------------------------------------------------------- |
| Docker with Compose v2 | Every setup. Runs Postgres, the API, the worker, and the frontend.                            |
| Go 1.26+               | `make migrate`, `make bootstrap`, `make seed`, and `make eval` run on the host with `go run`. |
| Node 26 and pnpm       | Only when running the frontend outside Docker.                                                |
| curl                   | `make doctor`, `make smoke`, and the runbooks.                                                |

`make doctor` checks these and reports whether ports 3000, 8080, and 5432 are free.

### Hardware

Compose sets memory limits per container. The totals below are those limits, not measured usage.

| Profile                                  | Memory limit total              | Notes                                                                                                                                             |
| ---------------------------------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Core (`make up`)                         | about 2.5 GB                    | Postgres 1 GB; API, worker, and frontend 512 MB each.                                                                                             |
| Core + Ollama (`make up-ollama`)         | about 6.5 GB, plus model memory | The Ollama container is capped at 4 GB. `nomic-embed-text` with `llama3.2` wants roughly 8 GB of RAM in practice. A 16 GB machine is comfortable. |
| Core + observability (`make up-observe`) | about 5 GB                      | Adds collector, Prometheus, Jaeger, and Grafana at 512 MB each.                                                                                   |

For disk, plan on a few GB for images, about 2.3 GB for the default Ollama models, and the Postgres volume. The volume grows with document text, chunks, and one 768-float vector per chunk.

A GPU is optional. Without one, Ollama runs on the CPU and answers stream slowly.

### API keys

| Setup                                                       | Keys                                                                                                                        |
| ----------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| Local Ollama (default)                                      | None.                                                                                                                       |
| LM Studio or another local OpenAI-compatible server         | `OPENAI_API_KEY` must be non-empty because config validation requires it. Any placeholder works if the server ignores it.   |
| OpenAI, OpenRouter, or another hosted OpenAI-compatible API | `OPENAI_API_KEY` from that provider.                                                                                        |
| Anthropic                                                   | Not usable yet. `LLM_PROVIDER=anthropic` passes config validation, but the API refuses to start because no client is wired. |

Keys live only in `.env`, which is git-ignored. The process logs a redacted config at startup and never logs key values.

## Quickstart

The quickstart uses the default local profile: Postgres + pgvector with Ollama for embeddings and generation.

```bash
make setup                 # creates .env from .env.example once, builds and starts the core stack
make migrate               # applies backend/migrations
make bootstrap             # creates the first org and admin from BOOTSTRAP_* in .env
make up-ollama             # adds the Ollama container
docker compose exec ollama ollama pull nomic-embed-text
docker compose exec ollama ollama pull llama3.2
make seed                  # enqueues the sample documents; the worker indexes them
```

Before `make up-ollama`, set `OLLAMA_BASE_URL=http://ollama:11434` in `.env`. Compose reads `.env` for variable substitution, so the `.env.example` value `http://localhost:11434` would reach the containers, and inside a container that address points at the container itself. See [Troubleshooting](troubleshooting.md#the-worker-cannot-reach-ollama).

Once the containers are up, the first run is mostly model download time. A later `make setup` takes seconds.

Open <http://localhost:3000> and sign in with:

- the org slug `BOOTSTRAP_ORG_SLUG` (default `local`)
- `BOOTSTRAP_ADMIN_EMAIL`
- `BOOTSTRAP_ADMIN_PASSWORD`

Change the password and every `*_change_me` value in `.env` before exposing the stack to anyone.

Check that the seed documents finished indexing:

```bash
docker compose logs --since 5m worker | grep "completed job"
```

The admin documents page shows each document's status. Questions only use documents in `ready`.

## Everyday commands

```bash
make up            # start core services
make up-observe    # core + Grafana :3001, Jaeger :16686, Prometheus :9090
make up-ollama     # core + Ollama
make down          # stop, keep volumes
RESET_CONFIRM=yes make reset   # stop and delete all volumes, including the database
make smoke         # /health/live and /health/ready
make test          # backend and frontend unit tests
make eval          # score the eval dataset; see eval.md
```

## Running the API and frontend on the host

Keep Postgres in Docker and run the Go and Node processes directly. This is the faster loop while changing code.

```bash
docker compose up -d postgres
make migrate && make bootstrap

# terminal 1
set -a; . ./.env; set +a; cd backend && go run ./cmd/api
# terminal 2
set -a; . ./.env; set +a; cd backend && METRICS_ADDR=:9092 go run ./cmd/ingest-worker
# terminal 3
cd frontend && pnpm install && pnpm dev
```

The Go processes read configuration from the environment only. They do not load `.env` themselves, so source it in each terminal.

Host processes use `localhost` URLs (`DATABASE_URL`, `OLLAMA_BASE_URL`, `OPENAI_BASE_URL`). Containers use service names or `host.docker.internal`.

Leave `NEXT_PUBLIC_API_BASE_URL` empty. The browser calls same-origin `/api` and Next.js proxies it to the API. Setting it to `http://localhost:8080` causes CORS failures.

## Using a different model provider

See [Providers](providers.md) for LM Studio, OpenAI, and OpenRouter settings. The embedding model must return 768-dimension vectors while the vector store is pgvector.

## Hosted deployment

Hosted setup is deferred until after v1. The Compose file is the supported deployment today. For anything beyond a single trusted machine, read [Security](security.md) first.
