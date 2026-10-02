# Getting started

## Requirements

- Docker
- Go 1.26+
- Node 24
- pnpm

### API keys

Put keys in `.env`. That file is git-ignored.

| Setup                                                       | Available | Key                                              |
| ----------------------------------------------------------- | --------- | ------------------------------------------------ |
| Ollama                                                      | Yes       | None                                             |
| LM Studio or another local OpenAI-compatible server         | Yes       | `OPENAI_API_KEY`. Any non-empty value is enough. |
| OpenAI, OpenRouter, or another hosted OpenAI-compatible API | Yes       | `OPENAI_API_KEY`                                 |
| Anthropic                                                   | No        | —                                                |

## Quickstart

```bash
make setup                 # creates .env from .env.example once, builds and starts the core stack
make migrate               # applies backend/migrations
make bootstrap             # creates the first org and admin from BOOTSTRAP_* in .env
make seed                  # queues the sample documents; the worker indexes them
```

`make up-ollama` is optional. Use it when you want to run the models on your own machine. Set `OLLAMA_BASE_URL=http://ollama:11434` in `.env` first. The example value `http://localhost:11434` points at the container itself. See [Troubleshooting](troubleshooting.md#the-worker-cannot-reach-ollama).

```bash
make up-ollama
docker compose exec ollama ollama pull nomic-embed-text
docker compose exec ollama ollama pull llama3.2
```

A later `make setup` takes seconds.

Open <http://localhost:3000> and sign in with:

- the org slug `BOOTSTRAP_ORG_SLUG` (default `local`)
- `BOOTSTRAP_ADMIN_EMAIL`
- `BOOTSTRAP_ADMIN_PASSWORD`

Change the password and every `*_change_me` value in `.env` before anyone else can reach the stack.

Check that the sample documents finished indexing:

```bash
docker compose logs --since 5m worker | grep "completed job"
```

The admin documents page shows each document's status. Questions use only documents in `ready`.

## Everyday commands

| Command                        | What it does                                                                       |
| ------------------------------ | ---------------------------------------------------------------------------------- |
| `make up`                      | Start core services                                                                |
| `make up-observe`              | Core, plus Grafana on port 3001, Jaeger on port 16686, and Prometheus on port 9090 |
| `make up-ollama`               | Core, plus Ollama                                                                  |
| `make down`                    | Stop services and keep volumes                                                     |
| `RESET_CONFIRM=yes make reset` | Stop services and delete all volumes, including the database                       |
| `make smoke`                   | Check `/health/live` and `/health/ready`                                           |
| `make test`                    | Run backend and frontend unit tests                                                |
| `make eval`                    | Score the question set. See [eval.md](eval.md).                                    |

## Using a different model provider

See [Providers](providers.md) for LM Studio, OpenAI, and OpenRouter settings. The embedding model must return `768`-number vectors while the vector store is `pgvector`.
