# Providers

RagDesk calls three outside services through small Go interfaces. The API, worker, and eval runner depend only on those interfaces. `internal/wiring` builds the real client from `.env`.

## Interfaces

### Embedding

`backend/internal/embedding/client.go`

```go
type Client interface {
 ModelInfo() ModelInfo // provider, model, dimensions, max batch
 Embed(ctx context.Context, texts []string) ([][]float32, error)
}
```

`Embed` returns one vector per input, in the same order. A vector is the list of numbers used for search. Empty input or an empty string is rejected. A batch larger than `MaxBatch` (8 for both clients) is also rejected. A vector whose length differs from the configured size fails with `embedding dimension mismatch`.

### Answers

`backend/internal/llm/client.go`

```go
type Client interface {
 ModelInfo() ModelInfo
 Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error)
 Stream(ctx context.Context, req GenerateRequest) (<-chan StreamEvent, error)
}
```

A request has a system prompt, a user prompt, and a max token count. `Stream` sends token events, then one `Done` event with token usage, or an `Err` event. The question endpoint uses `Stream`. The eval runner and the judge use `Generate`, which waits for the full reply.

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

`QueryRequest.OrgID` is required. An empty org id is rejected, so a client cannot search across organizations by accident. Delete is limited to one org as well.

Each interface has a wrapper that adds a trace span and Prometheus timings. Tests use in-memory stand-ins. None of them need a running model.

## What works today

| Setting              | Supported values   | Not available today  |
| -------------------- | ------------------ | -------------------- |
| `VECTOR_PROVIDER`    | `pgvector`         | `qdrant`, `pinecone` |
| `EMBEDDING_PROVIDER` | `ollama`, `openai` | none                 |
| `LLM_PROVIDER`       | `ollama`, `openai` | `anthropic`          |

`openai` means any server that speaks the OpenAI HTTP API: OpenAI, LM Studio, OpenRouter, vLLM, and similar. The embedding and answer clients share `OPENAI_BASE_URL` and `OPENAI_API_KEY`. You cannot point embeddings at one OpenAI-compatible host and answers at another at the same time.

| Client                      | Endpoint                                                                        | Client timeout |
| --------------------------- | ------------------------------------------------------------------------------- | -------------- |
| Ollama embedding            | `POST {OLLAMA_BASE_URL}/api/embed`                                              | 60 s           |
| Ollama answers              | `POST {OLLAMA_BASE_URL}/api/generate` (one JSON object per line when streaming) | 120 s          |
| OpenAI-compatible embedding | `POST {OPENAI_BASE_URL}/embeddings` with `model`, `input`, `dimensions`         | 60 s           |
| OpenAI-compatible answers   | `POST {OPENAI_BASE_URL}/chat/completions`                                       | 120 s          |

## Vectors are 768 numbers

The pgvector column is `vector(768)`, fixed by migration `000012`. `EMBEDDING_DIMENSION` defaults to 768 with pgvector, and any other value is rejected. The embedding model must return 768 numbers.

Changing the embedding model means embedding every chunk again. Vectors from two models cannot be compared, even when they are the same length. Each chunk and vector row records its model, and the eval run records the model too.

## Configuration examples

The examples below are `.env` fragments. Processes on the host use `localhost`. Containers need `host.docker.internal` (to reach the host) or a Compose service name. Compose copies `OLLAMA_BASE_URL` and `OPENAI_BASE_URL` from `.env` into the API and worker containers, so set these values for where the processes actually run.

### Ollama (default)

```text
EMBEDDING_PROVIDER=ollama
EMBEDDING_MODEL=nomic-embed-text
LLM_PROVIDER=ollama
LLM_MODEL=llama3.2
OLLAMA_BASE_URL=http://ollama:11434        # Compose with make up-ollama
# OLLAMA_BASE_URL=http://localhost:11434   # processes on the host, or Ollama installed on the host
```

Pull models into the container with `docker compose exec ollama ollama pull <model>`. Smaller chat models such as `llama3.2:1b` or `phi3:mini` fit in about 4–6 GB.

### LM Studio

```text
EMBEDDING_PROVIDER=openai
LLM_PROVIDER=openai
OPENAI_BASE_URL=http://localhost:1234/v1                 # processes on the host
# OPENAI_BASE_URL=http://host.docker.internal:1234/v1    # API and worker in Compose
OPENAI_API_KEY=lm-studio                                 # any non-empty value
EMBEDDING_MODEL=<a 768-number embedding model id from GET /v1/models>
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

Free-tier models allow few requests. Indexing a set of documents or running eval can hit `429` over and over. RagDesk retries these, but a limit that lasts still fails the job or the eval case. See [Troubleshooting](troubleshooting.md#provider-rate-limit-429).

### Cost estimates

Set `DASHBOARD_COST_PROMPT_USD_PER_1M` and `DASHBOARD_COST_COMPLETION_USD_PER_1M` to your provider's price per million tokens. The dashboard, the Prometheus cost metric, and eval reports use them. Leave them at 0 for local models.

## Errors and retries

Clients return typed errors. HTTP statuses map as follows:

| Condition                                                    | Kind              | Tried again |
| ------------------------------------------------------------ | ----------------- | ----------- |
| Client timeout or deadline                                   | `timeout`         | yes         |
| `429`                                                        | `rate_limit`      | yes         |
| `404` (usually a model that is not loaded or does not exist) | `unavailable`     | yes         |
| Other non-2xx, connection failures, unreadable bodies        | `unavailable`     | yes         |
| `401`, `403`                                                 | `auth`            | no          |
| Bad input, wrong vector length                               | `invalid_request` | no          |

Where retries happen:

- **Indexing.** Each embedding batch is tried up to four times, waiting 5 s, 15 s, and 45 s. If the batch still fails, the job goes back on the queue and waits longer each time. See [How data stays in sync](consistency.md).
- **Eval.** Every search, answer, and judge call gets the same four attempts.
- **Live questions.** No retry. The user sees `provider_timeout` or `provider_unavailable` on the stream right away.

Error messages do not include the provider's response body.

## Readiness

`/health/ready` checks Postgres and the pgvector extension. A wrong model name or an unreachable provider shows up on the first upload or question, not at startup.

`READY_REQUIRE_PROVIDERS` and `compat.CheckCompatibility` exist in the code, but the API and worker do not call them at startup yet.

## Adding a provider

1. Implement the interface in a new package, such as `internal/llm/<name>`. Map HTTP statuses and connection errors to the kinds in the table above.
2. Add the config value and its checks in `internal/config`.
3. Add a `case` in `internal/wiring/clients.go` and wrap the client so calls are traced.
4. Test against an `httptest` server. Unit tests should not need a live model.
