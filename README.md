# RagDesk

A self-hostable RAG support bot with grounded citations and a built-in eval harness to measure answer quality.

## Repository layout

| Path | Purpose |
| --- | --- |
| `backend/` | Go API, worker, migrations |
| `frontend/` | Next.js App Router UI |
| `api/` | OpenAPI contract (coming soon) |
| `seed-data/` | Sample knowledge base and eval fixtures |
| `infra/` | Observability and local provider config |

## Quickstart (local development)

Prerequisites: Docker + Compose. Optional for host-run: Go 1.26+, Node/pnpm (see `.tool-versions`).

```bash
make doctor          # tools, ports, compose config
make setup           # .env once (never overwrite), build & start core, wait for ready
make smoke           # /health/live + /health/ready

make up-observe      # Grafana :3001, Jaeger :16686, Prometheus :9090 (localhost)
make up-ollama       # optional local model runtime
make down            # stop without deleting volumes
# RESET_CONFIRM=yes make reset
```

- Frontend: [http://localhost:3000](http://localhost:3000)
- API: [http://localhost:8080/health/live](http://localhost:8080/health/live) · `/health/ready`
- Grafana: [http://127.0.0.1:3001](http://127.0.0.1:3001) (see `GRAFANA_ADMIN_*` in `.env`)
- Jaeger: [http://127.0.0.1:16686](http://127.0.0.1:16686)
- Prometheus: [http://127.0.0.1:9090](http://127.0.0.1:9090)

`make up-observe` exports traces to the collector and scrapes API and worker metrics on container port 9091. That port is not published on the host. See [docs/observability.md](docs/observability.md) and [docs/runbooks/README.md](docs/runbooks/README.md).

Host-run API/UI against Compose Postgres:

```bash
cp -n .env.example .env
docker compose up -d postgres
cd backend && go run ./cmd/api
cd frontend && pnpm install && pnpm dev
```

Document deletes are eventually consistent (`deleting` until the worker finishes). See planning docs `document-lifecycle.md` in the Work tree.

```bash
make migrate && make bootstrap && make seed   # enqueue sample docs (idempotent)
# ensure worker is running so seed documents reach ready
```

## License

MIT — see [LICENSE](./LICENSE)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md)
