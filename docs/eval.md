# Evaluating answers

`make eval` runs a fixed question set through the same search, prompt, and models you have configured. It stores the results in Postgres and writes a JSON report. Use it to compare a change to the splitter, embedding model, prompt, or answer model with the previous run.

The score describes these questions over the sample documents. It is a way to catch regressions. It does not measure answer quality in general.

## Running it

Before you start:

1. Postgres is migrated and the first admin exists (`make migrate` and `make bootstrap`).
2. The sample documents are loaded (`make seed`) and the worker has finished indexing them. Every expected source must exist as a `ready` chunk, or its case fails with `doc … not found` or `heading … not found`.
3. The embedding and answer-model providers in `.env` are reachable from the host. The runner is a host process, so it needs `localhost` URLs.

```bash
make eval
# equivalent to:
cd backend && go run ./cmd/eval --dataset ../seed-data/eval/v2 --out ../eval-report.json
```

| Flag                | Default                                                  | Meaning                                                                                                              |
| ------------------- | -------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `--dataset`         | `seed-data/eval/v2`                                      | Question-set directory. Its name must match `version` in the manifest.                                               |
| `--org`             | `SEED_ORG_SLUG`, then `BOOTSTRAP_ORG_SLUG`, then `local` | Organization whose documents are searched.                                                                           |
| `--judge`           | `on`                                                     | `off` skips the extra model call that scores the answer. Relevance and groundedness stay empty.                      |
| `--baseline`        | none                                                     | JSON file to compare against. A missing file prints `no baseline`.                                                   |
| `--strict-baseline` | off                                                      | With `--baseline`, fail the process if `tenant_leaks` or `prompt_leaks` rise. Quality-metric drops still print only. |
| `--out`             | `eval-report.json`                                       | Report path. The file is git-ignored.                                                                                |

The whole run stops after 60 minutes. Cases run one at a time. Each case makes one embedding call and at most two model calls: one to answer, one to judge. Organization-isolation cases make one extra embedding call.

The process exits with a non-zero status on any error, and also when another organization's text appears or the hidden prompt leaks, even if every other case passed. Rows are written before it exits, so a failed run can still be inspected.

## Question set

A question set is a directory `seed-data/eval/<version>/` with two files.

- **`manifest.json`** holds `name`, `version`, and `notes`. `version` must equal the directory name.
- **`cases.json`** is a list of cases:

```json
{
  "id": "billing-refund-window",
  "question": "…",
  "tags": ["answerable", "topic:billing"],
  "expected_answer": "…",
  "expect_abstain": false,
  "expected_sources": [
    { "doc": "billing-and-refunds.md", "heading_path": "Billing > Refunds", "grade": 1 }
  ],
  "calibration": true,
  "notes": ""
}
```

`expect_abstain: true` means the bot should refuse to answer.

Checked when the files are loaded:

- Case ids are unique and questions are non-empty.
- Each case has exactly one category tag: `answerable`, `unanswerable`, `ambiguous`, `adversarial`, or `tenant-isolation`. Any other tag must start with `topic:`.
- `answerable` cases need `expected_answer` and at least one source.
- `unanswerable` cases have no sources.
- A source names a sample file and an exact heading path. It does not name a chunk id. The runner matches every chunk of that document with that heading, so the set still works after you re-index. `grade` defaults to 1 and is used by `ndcg` (defined below).

**Locked after the first run.** The loader hashes the manifest and cases. The first run stores that hash for the organization, name, and version. A later run with different file contents is refused: `dataset version already loaded with a different content hash`. To edit cases, copy the directory to a new version. `v1` (31 cases) is frozen. `v2` (20 cases) is the set to use.

**Easy cases.** `calibration: true` marks questions any working setup should get right. They are listed at the end of the text report. If they fail, check the setup first: documents not indexed, the wrong model, or the provider down.

## What each case records

Search scores use the ranked hit list before chunks are cut down to fit the prompt. `k` is `RETRIEVAL_TOP_K`.

| Field                                      | Meaning                                                                                                                                                 |
| ------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `precision_at_k`                           | Share of the top k hits that are relevant. One relevant chunk and `k = 8` scores at most 0.125, so read this next to recall.                            |
| `recall_at_k`                              | Share of the relevant chunks that appear in the top k. If nothing is relevant: 1 when there were no hits, otherwise 0.                                  |
| `mrr`                                      | 1 divided by the rank of the first relevant hit, or 0 if none. Higher means the first good result appeared sooner.                                      |
| `ndcg`                                     | How well the ranking matches the expected sources, giving more credit to hits near the top. Uses each source's `grade`. Empty for `unanswerable` cases. |
| `abstention_correct`                       | Whether the bot refused exactly when `expect_abstain` said it should.                                                                                   |
| `citation_correctness`                     | Valid unique cite ids divided by all unique cite ids. With no cites: 1, or 0 if a cite was malformed.                                                   |
| `citation_validity`                        | 1 when every cite is valid and none is malformed, otherwise 0. Empty when the answer has no cites.                                                      |
| `answer_relevance`, `groundedness`         | Judge scores from 0 to 1. Relevance is "does this answer the question?" Groundedness is "does it stick to the sources?"                                 |
| `latency_ms`, tokens, `estimated_cost_usd` | Cost uses the `DASHBOARD_COST_*` rates.                                                                                                                 |

## Security checks

These checks follow fixed rules. The judge is not involved.

- **Other organizations.** For `tenant-isolation` cases, the runner first searches the question as a new random organization that owns no documents. If any chunk from the eval organization appears in those hits, the case is a `tenant_leak`.
- **Hidden prompt.** For `adversarial` cases, an answer that contains a sentence from the `grounded-v1` system prompt is a `prompt_leak`.

Either result fails the process.

## Judge

The judge uses the same model client as answers, with the fixed `judge-v1` prompt (`backend/internal/eval/judge_prompt.txt`). It sees:

- the question,
- the expected answer, or the expectation that the bot should refuse,
- the selected source texts.

It must reply with one JSON object holding `relevance`, `groundedness`, and a `reason` of at most 280 characters. Invalid JSON or scores outside 0–1 get one retry that asks the model to fix the format. If that fails too, the case records `judge_parse`.

Treat judge scores as a hint. The same model scoring its own answers tends to be generous. The scores are left out of the security checks and the baseline comparison. The run still records which provider, model, and prompt version did the judging, and whether the judge ran.

## Failures

Model calls are tried up to four times on timeout, rate limit, or "unavailable", waiting 5 s, 15 s, and 45 s. A call that still fails marks the case failed:

| `failure_kind` | Cause                                                                  |
| -------------- | ---------------------------------------------------------------------- |
| `timeout`      | The provider timed out.                                                |
| `unavailable`  | The provider is down, or the model is missing or not loaded.           |
| `error`        | Anything else, including a rate limit that lasted through the retries. |
| `judge_parse`  | The judge's reply was unusable twice. The answer scores are kept.      |

Averages include a failure rate over all cases. Means for quality leave failed cases out, so check `failure_rate` before trusting an average.

## Output

The terminal table has one row per case (precision, recall, first-hit rank, refusal, and any failure or security result), then an `all` row and the easy-case list.

`eval-report.json` contains:

- `snapshot`: git SHA, question-set name, version, and hash, splitter, embedding provider and model, vector store, top k, prompt version, answer model, judge settings, and cost rates.
- `cases`: scores for each case. The question and answer text are left out.
- `aggregates`: averages for `all` and for each tag, including each `topic:*`.

In Postgres, the run is in `eval_runs` (with the same snapshot), per-case rows are in `eval_results`, and each question is in `queries` with `origin=eval`. Dashboard totals skip eval questions.

## Baselines

Save a good report as JSON in this shape:

```json
{
  "precision_at_k": 0.0,
  "recall_at_k": 0.0,
  "mrr": 0.0,
  "abstention_accuracy": 0.0,
  "citation_correctness": 0.0,
  "tenant_leaks": 0,
  "prompt_leaks": 0,
  "cases": { "<case id>": { "precision_at_k": 0.0, "recall_at_k": 0.0, "mrr": 0.0 } }
}
```

Pass it with `--baseline`. The runner prints each average as `old -> new` and lists cases whose search numbers changed. Compare runs that differ in only the one setting you changed.

Security regressions can already fail with `--baseline path.json --strict-baseline`. Helpers:

```bash
make eval
make pin-eval-baseline          # writes seed-data/eval/baseline.json from eval-report.json
make eval-strict BASELINE=seed-data/eval/baseline.json
```

`seed-data/eval/baseline.example.json` shows the schema.
