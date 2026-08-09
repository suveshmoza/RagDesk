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

Prerequisites: Go 1.26+, Node 26 (see `.tool-versions`), pnpm 11+, Docker (later phases).

```bash
# API
cd backend
cp ../.env.example .env   # once .env.example exists
go run ./cmd/api

# Frontend
cd frontend
pnpm install
pnpm dev
```

- API live check: `http://localhost:8080/health/live`
- Frontend: `http://localhost:3000`

## License

MIT — see [LICENSE](./LICENSE)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md)
