.PHONY: test test-backend test-frontend lint fmt check build-frontend

test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && pnpm test

lint:
	cd backend && go vet ./...
	cd frontend && pnpm lint && pnpm typecheck

fmt:
	cd backend && gofmt -w .
	cd frontend && pnpm format

check: test lint
	cd backend && go build -o /tmp/ragdesk-api ./cmd/api
	cd frontend && pnpm build

build-frontend:
	cd frontend && pnpm build
