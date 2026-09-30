# Providers

RagDesk calls three external services through small Go interfaces. The API, worker, and eval runner depend only on those interfaces. `internal/wiring` builds the concrete client from `.env`.

## Interfaces

### Embedding

`backend/internal/embedding/client.go`

```go
type Client interface {
 ModelInfo() ModelInfo // provider, model, dimensions, max batch
 Embed(ctx context.Context, texts []string) ([][]float32, error)
}
```

`Embed` returns one vector per input, in input order. Empty input or an empty string is an invalid-request error. A batch larger than `MaxBatch` (8 for both adapters) is also rejected. Any returned vector whose length differs from the configured dimension fails with `embedding dimension mismatch`.

### Generation

`backend/internal/llm/client.go`

```go
type Client interface {
 ModelInfo() ModelInfo
 Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error)
 Stream(ctx context.Context, req GenerateRequest) (<-chan StreamEvent, error)
}
```

A request has a system prompt, a user prompt, and a max token count. `Stream` sends token events, then one `Done` event with token usage, or an `Err` event. The query endpoint uses `Stream`. The eval runner and the judge use `Generate`.

### Vector store

`backend/internal/store/vector/store.go`

```go
type Store interface {
 Provider() string
 Upsert(ctx context.Context, records []Record) error
 Query(ctx context.Context, req QueryRequest) ([]QueryHit, error)
 Delete(ctx context.Context, orgID uuid.UUID, vectorIDs []uuid.UUID) error
 Health(ctx context.Context) error
}
```

`QueryRequest.OrgID` is required. A zero org id is an invalid-request error, so an adapter cannot silently search across tenants. Delete is scoped by org as well.

Each interface has a `Traced` wrapper that adds a span and Prometheus call metrics. Tests use in-memory fakes. None of them need a running model.

## What is wired today

| Setting              | Values that start  | Values that validate but do not start |
| -------------------- | ------------------ | ------------------------------------- |
| `VECTOR_PROVIDER`    | `pgvector`         | `qdrant`, `pinecone`                  |
| `EMBEDDING_PROVIDER` | `ollama`, `openai` | none                                  |
| `LLM_PROVIDER`       | `ollama`, `openai` | `anthropic`                           |

A value in the right-hand column passes config validation, but the process exits with `unsupported … provider`. Those adapters are planned and not built.

`openai` means any server that speaks the OpenAI HTTP API: OpenAI, LM Studio, OpenRouter, vLLM, and similar. The embedding and generation clients share `OPENAI_BASE_URL` and `OPENAI_API_KEY`. You cannot point embeddings and generation at two different OpenAI-compatible hosts at the same time.

| Adapter                      | Endpoint                                                                | Client timeout |
| ---------------------------- | ----------------------------------------------------------------------- | -------------- |
| Ollama embedding             | `POST {OLLAMA_BASE_URL}/api/embed`                                      | 60 s           |
| Ollama generation            | `POST {OLLAMA_BASE_URL}/api/generate` (NDJSON when streaming)           | 120 s          |
| OpenAI-compatible embedding  | `POST {OPENAI_BASE_URL}/embeddings` with `model`, `input`, `dimensions` | 60 s           |
| OpenAI-compatible generation | `POST {OPENAI_BASE_URL}/chat/completions`                               | 120 s          |

## The 768-dimension rule

The pgvector column is `vector(768)`, fixed by migration `000012`. `EMBEDDING_DIMENSION` defaults to 768 under pgvector, and any other value is rejected. The chosen embedding model must return 768 floats.

- `nomic-embed-text` on Ollama returns 768.
- The OpenAI-compatible client sends `"dimensions": 768`. Models that support shortened output honour it, such as OpenAI `text-embedding-3-*` and some OpenRouter models. Models with a fixed larger size ignore it, and indexing then fails with `embedding dimension mismatch`.

Changing the embedding model means re-embedding every chunk. Vectors from two models are not comparable even at the same size. Each chunk and vector row records its model, and the eval snapshot records the model too.

## Configuration recipes

The recipes below are `.env` fragments. Host-run processes use `localhost`. Containers need `host.docker.internal` or a Compose service name. Compose substitutes `OLLAMA_BASE_URL` and `OPENAI_BASE_URL` from `.env` into the API and worker containers, so set these values for where the processes run.

### Ollama (default)

```text
EMBEDDING_PROVIDER=ollama
EMBEDDING_MODEL=nomic-embed-text
LLM_PROVIDER=ollama
LLM_MODEL=llama3.2
OLLAMA_BASE_URL=http://ollama:11434        # Compose with make up-ollama
# OLLAMA_BASE_URL=http://localhost:11434   # host-run processes, or Ollama installed on the host
```

Pull models into the Compose container with `docker compose exec ollama ollama pull <model>`. Smaller chat models such as `llama3.2:1b` or `phi3:mini` fit in about 4–6 GB.

### LM Studio

```text
EMBEDDING_PROVIDER=openai
LLM_PROVIDER=openai
OPENAI_BASE_URL=http://localhost:1234/v1                 # host-run
# OPENAI_BASE_URL=http://host.docker.internal:1234/v1    # API and worker in Compose
OPENAI_API_KEY=lm-studio                                 # any non-empty value
EMBEDDING_MODEL=<a 768-dimension embedding model id from GET /v1/models>
LLM_MODEL=<chat model id from GET /v1/models>
```

Load both models in LM Studio before starting the worker. A model that is not loaded returns `404`, which RagDesk reports as `unavailable`.

### OpenAI

```text
EMBEDDING_PROVIDER=openai
EMBEDDING_MODEL=text-embedding-3-small
LLM_PROVIDER=openai
LLM_MODEL=<chat model id>
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_API_KEY=<your key>
```

### OpenRouter

```text
EMBEDDING_PROVIDER=openai
EMBEDDING_MODEL=<an embedding model that accepts dimensions=768>
LLM_PROVIDER=openai
LLM_MODEL=<chat model id>
OPENAI_BASE_URL=https://openrouter.ai/api/v1
OPENAI_API_KEY=<your OpenRouter key>
```

Free-tier models have low request limits. Indexing a knowledge base or running the eval set can hit `429` repeatedly. RagDesk retries these, but a sustained limit still fails the job or eval case. See [Troubleshooting](troubleshooting.md#provider-rate-limit-429).

### Cost estimates

Set `DASHBOARD_COST_PROMPT_USD_PER_1M` and `DASHBOARD_COST_COMPLETION_USD_PER_1M` to your provider's per-million-token prices. The dashboard, the Prometheus cost metric, and eval reports use them. Leave them at 0 for local models.

## Errors and retries

Adapters return typed provider errors. HTTP statuses map as follows:

| Condition                                                    | Kind              | Retryable |
| ------------------------------------------------------------ | ----------------- | --------- |
| Client timeout or context deadline                           | `timeout`         | yes       |
| `429`                                                        | `rate_limit`      | yes       |
| `404` (usually a model that is not loaded or does not exist) | `unavailable`     | yes       |
| Other non-2xx, connection failures, unreadable bodies        | `unavailable`     | yes       |
| `401`, `403`                                                 | `auth`            | no        |
| Bad input, dimension mismatch                                | `invalid_request` | no        |

Where retries happen:

- **Ingest embedding.** Each batch is tried up to four times, waiting 5 s, 15 s, and 45 s between attempts. If the batch still fails, the job goes back to the queue with backoff. See [Consistency model](consistency.md).
- **Eval.** Every retrieve, generate, and judge call gets the same four attempts.
- **Live queries.** No retry. The user sees `provider_timeout` or `provider_unavailable` on the stream at once.

Error messages never include the provider's response body.

## Readiness

`/health/ready` checks Postgres and the pgvector extension only. It does not call the embedding or LLM provider. A wrong model name or an unreachable provider shows up on the first upload or question, not at startup.

`READY_REQUIRE_PROVIDERS` and `compat.CheckCompatibility` exist, but the API and worker do not call them at startup yet.

## Adding a provider

1. Implement the interface in a new package, such as `internal/llm/<name>`. Map HTTP statuses and transport errors to `providers` kinds as in the table above.
2. Add the config constant and validation in `internal/config`.
3. Add a `case` in `internal/wiring/clients.go` and wrap the client with `Traced`.
4. Test against an `httptest` server. Unit tests should not need a live model.
