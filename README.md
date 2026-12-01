# RagDesk

<p align="center">
  <img src="frontend/public/logo.png" alt="RagDesk logo" width="128" height="128" />
</p>

RagDesk is a complete RAG application with grounded citations, an admin dashboard, and a built-in eval harness to measure answer quality.

https://github.com/user-attachments/assets/d1d81085-6842-44af-b701-b1da739a7f2b

## Architecture

```mermaid
flowchart LR
    browser["Browser"] --> frontend["Frontend :3000"] --> api["API :8080"]
    api -->|"stores documents and searches them"| postgres[("Postgres :5432")]
    worker["Worker"] -->|"takes jobs and saves chunks"| postgres
    worker -->|"turns chunks into vectors"| embed["Embedding model<br/>(OpenAI-compatible or Ollama)"]
    api -->|"turns the question into a vector"| embed
    api -->|"writes the answer"| gen["Generation model<br/>(OpenAI-compatible or Ollama)"]
    api -.-> observe["Logs and metrics"]
    worker -.-> observe
```

The API stores an upload and queues a job. The worker splits the file into short chunks, turns them into search vectors, and marks the document `ready`. A question is searched only inside the signed-in organization, then answered from the chunks that were found, with sources attached. `make eval` runs that same path without HTTP and saves the run in Postgres. The logs and metrics stack is optional. It starts only with `make up-observe`.

## Requirements

- Docker, and Go 1.27+ for `make migrate`, `bootstrap`, `seed`, and `eval`.
- No API keys when using Ollama. An OpenAI-compatible provider needs `OPENAI_API_KEY`.

Details: [Getting started](docs/getting-started.md#requirements).

## Quickstart

```bash
make setup        # create .env once, build and start Postgres, API, worker, frontend
make migrate      # apply database migrations
make bootstrap    # create the first org and admin from BOOTSTRAP_* in .env
make seed         # queue the sample documents; the worker indexes them
```

`make up-ollama` is optional. Use it when you want to run the models on your own machine. Set `OLLAMA_BASE_URL=http://ollama:11434` in `.env`, then:

```bash
make up-ollama
docker compose exec ollama ollama pull nomic-embed-text
docker compose exec ollama ollama pull llama3.2
```

Open <http://localhost:3000> and sign in with org `local` and the `BOOTSTRAP_ADMIN_*` credentials. Running on the host, other model providers, and everyday commands are in [Getting started](docs/getting-started.md).

## Embed on any website

Admins create a token under **Embed**, then customers paste one script tag (no npm install):

```html
<script
  src="https://your-ragdesk.example/embed.js"
  data-token="rdk_…"
  data-mode="bubble"
  async
></script>
```

That mounts a floating chat bubble. Full options and security notes: [docs/embed.md](docs/embed.md).

All pages: [docs/](docs/README.md).

## Repository layout

| Path         | Purpose                                |
| ------------ | -------------------------------------- |
| `backend/`   | API, worker, and database migrations   |
| `frontend/`  | Web app                                |
| `api/`       | HTTP API spec                          |
| `docs/`      | Setup and operations guides            |
| `seed-data/` | Sample documents and test questions    |
| `infra/`     | Grafana, Prometheus, and Jaeger config |

## License

MIT — see [LICENSE](./LICENSE)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md)
