.PHONY: setup up up-observe up-ollama down reset migrate migrate-down bootstrap run-migrate seed \
	test test-backend test-frontend test-integration test-e2e \
	lint fmt check build-frontend doctor smoke eval eval-strict pin-eval-baseline verify-observe \
	compose-config wait-api wait-frontend sqlc

COMPOSE := docker compose
COMPOSE_OBSERVE := docker compose --profile observability
COMPOSE_OLLAMA := docker compose --profile ollama

setup: ## Create .env if missing, start core stack, wait for readiness
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "created .env from .env.example (not overwritten on re-run)"; \
	else \
		echo ".env already exists — leaving it unchanged"; \
	fi
	$(COMPOSE) up -d --build postgres api worker frontend
	@$(MAKE) wait-api
	@$(MAKE) wait-frontend
	@echo "setup complete. run make migrate && make bootstrap && make seed. DB is reachable."

up: ## Start core services
	$(COMPOSE) up -d --build postgres api worker frontend

up-observe: ## Start core + observability profile
	OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 $(COMPOSE_OBSERVE) up -d --build postgres api worker frontend otel-collector prometheus jaeger grafana
	@$(MAKE) wait-api
	@echo "Grafana: http://127.0.0.1:3001 (see GRAFANA_ADMIN_* in .env)"
	@echo "Jaeger:  http://127.0.0.1:16686"
	@echo "Prometheus: http://127.0.0.1:9090"
	@echo "API and worker /metrics stay on container port 9091 (not published to the host)."

up-ollama: ## Start core + Ollama profile
	$(COMPOSE_OLLAMA) up -d --build postgres api worker frontend ollama

down: ## Stop services without deleting volumes
	$(COMPOSE_OBSERVE) --profile ollama down

reset: ## Destroy containers and volumes after explicit confirmation
	@if [ "$${CI:-}" = "true" ] && [ "$${RESET_CONFIRM:-}" = "yes" ]; then \
		$(COMPOSE_OBSERVE) --profile ollama down -v; \
		echo "reset complete (CI)"; \
	elif [ "$${RESET_CONFIRM:-}" = "yes" ]; then \
		$(COMPOSE_OBSERVE) --profile ollama down -v; \
		echo "reset complete"; \
	else \
		echo "Refusing to reset. Re-run as: RESET_CONFIRM=yes make reset"; \
		exit 1; \
	fi

migrate: ## Apply pending migrations
	@$(MAKE) run-migrate CMD=up

migrate-down: ## Revert one migration
	@$(MAKE) run-migrate CMD=down

run-migrate:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	dir="$${MIGRATIONS_DIR:-backend/migrations}"; \
	case $$dir in /*) ;; *) dir="$(CURDIR)/$$dir" ;; esac; \
	export MIGRATIONS_DIR=$$dir; \
	cd backend && go run ./cmd/migrate $${CMD}

seed: ## Load sample Markdown into SEED_ORG_SLUG (idempotent; enqueue only)
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	export SEED_DATA_DIR="$${SEED_DATA_DIR:-$(CURDIR)/seed-data}"; \
	cd backend && go run ./cmd/seed

bootstrap: ## Create first org and admin (one-time; requires BOOTSTRAP_* in .env)
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	cd backend && go run ./cmd/bootstrap

doctor: ## Check local prerequisites
	@echo "== tools =="
	@command -v docker >/dev/null && docker --version || (echo "docker missing" && exit 1)
	@docker compose version
	@command -v go >/dev/null && go version || echo "go missing (needed for host-run API)"
	@command -v pnpm >/dev/null && pnpm --version || echo "pnpm missing (needed for host-run frontend)"
	@command -v curl >/dev/null && curl --version | head -n1 || (echo "curl missing" && exit 1)
	@echo "== env =="
	@if [ -f .env ]; then echo ".env present"; else echo ".env missing — run make setup"; fi
	@echo "== compose =="
	@$(MAKE) compose-config >/dev/null && echo "compose config: ok"
	@echo "== ports (listeners) =="
	@for p in 3000 8080 5432; do \
		if command -v lsof >/dev/null; then \
			lsof -iTCP:$$p -sTCP:LISTEN >/dev/null 2>&1 && echo "port $$p: in use" || echo "port $$p: free"; \
		fi; \
	done

compose-config:
	@if [ -f .env ]; then ENV_FILE=.env; else ENV_FILE=.env.example; fi; \
	$(COMPOSE) --env-file $$ENV_FILE config >/dev/null; \
	$(COMPOSE_OBSERVE) --env-file $$ENV_FILE config >/dev/null; \
	$(COMPOSE_OLLAMA) --env-file $$ENV_FILE config >/dev/null; \
	echo "compose config ok (env: $$ENV_FILE)"

wait-api:
	@API_PORT=$${API_PORT:-8080}; ./scripts/wait-for-http.sh "http://127.0.0.1:$${API_PORT}/health/ready" 180

wait-frontend:
	@FRONTEND_PORT=$${FRONTEND_PORT:-3000}; ./scripts/wait-for-http.sh "http://127.0.0.1:$${FRONTEND_PORT}" 180

smoke: ## Critical-path API smoke against local stack
	@API_PORT=$${API_PORT:-8080}; \
	curl -fsS "http://127.0.0.1:$${API_PORT}/health/live" >/dev/null && \
	curl -fsS "http://127.0.0.1:$${API_PORT}/health/ready" >/dev/null && \
	echo "smoke ok"

verify-observe: ## Phase 10 exit: health + Jaeger/Grafana/Prometheus endpoints
	@chmod +x ./scripts/verify-observe.sh
	./scripts/verify-observe.sh

eval: ## Score seed-data/eval/v2 in-process. Needs Postgres and the configured providers.
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	cd backend && go run ./cmd/eval --dataset ../seed-data/eval/v2 --out ../eval-report.json

eval-strict: ## Eval with --strict-baseline (BASELINE=path required)
	@if [ -z "$${BASELINE:-}" ]; then echo "Set BASELINE=path/to/baseline.json"; exit 1; fi
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	cd backend && go run ./cmd/eval --dataset ../seed-data/eval/v2 --out ../eval-report.json \
		--baseline "$${BASELINE}" --strict-baseline

pin-eval-baseline: ## Write seed-data/eval/baseline.json from eval-report.json
	@chmod +x ./scripts/pin-eval-baseline.sh
	./scripts/pin-eval-baseline.sh

test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && pnpm test

sqlc: ## Generate sqlc query code
	cd backend && sqlc generate

test-integration:
	@$(COMPOSE) stop worker >/dev/null 2>&1 || true
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	dir="$${MIGRATIONS_DIR:-backend/migrations}"; \
	case $$dir in /*) ;; *) dir="$(CURDIR)/$$dir" ;; esac; \
	export MIGRATIONS_DIR=$$dir; \
	cd backend && go test -count=1 -tags=integration ./tests/integration/...

test-e2e:
	@echo "E2E tests land in a later phase."

lint:
	cd backend && golangci-lint run ./...
	cd frontend && pnpm lint && pnpm typecheck

fmt:
	cd backend && gofmt -w .
	cd frontend && pnpm format

check: compose-config test lint
	cd backend && go mod tidy -diff
	cd backend && sqlc diff
	cd backend && go test -race -count=1 ./...
	cd backend && go build -o /tmp/ragdesk ./cmd/ragdesk
	cd backend && go build ./...
	cd frontend && pnpm build

build-frontend:
	cd frontend && pnpm build
