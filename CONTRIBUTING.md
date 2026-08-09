# Contributing to RagDesk

Contributions welcome. Please follow the code conventions and pull request process.

## Development setup

1. Install Go (see `.tool-versions`), Node, and pnpm.
2. Run the API from `backend/` with `go run ./cmd/api`.
3. Run the UI from `frontend/` with `pnpm install && pnpm dev`.
4. Prefer small vertical slices that leave `make check` (once added) green.

## Code conventions

- **Go:** standard layout under `backend/internal`, interfaces for LLM, embedding, and vector stores, no secrets in logs or errors.
- **TypeScript:** App Router, strict TypeScript, typed API client once OpenAPI exists.
- **Migrations:** ordered SQL in `backend/migrations`, never race migrations from multiple replicas.
- **Tests:** unit tests next to packages, integration tests under `backend/tests/integration` and frontend test dirs.
- **Generated code:** do not hand-edit generated OpenAPI clients or sqlc output, regenerate instead.
- **Secrets:** never commit `.env`, API keys, session secrets, or real customer documents.

## Pull requests

- Describe the why, link any issues if you fix a bug.
- Include tests for new behavior.
- Keep PRs focused, prefer multiple small PRs over one mixed change.
