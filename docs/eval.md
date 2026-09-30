# Eval methodology

`make eval` scores a fixed, versioned question set against the configured retrieval, prompt, and models. It stores the results in Postgres and writes a JSON report. Use it to compare a change to the chunker, embedding model, prompt, or LLM against the previous run.

It is a regression tool. The score describes performance on these questions over the seed knowledge base, not overall answer quality.

## Running it

Prerequisites:

1. Postgres is migrated and bootstrapped.
2. The seed documents are loaded (`make seed`) and indexed by the worker. Every expected source must exist as a `ready` chunk, or its case fails with `doc … not found` or `heading … not found`.
3. The embedding and LLM providers in `.env` are reachable from the host. The runner is a host process, so it needs `localhost` URLs.

```bash
make eval
# equivalent to:
cd backend && go run ./cmd/eval --dataset ../seed-data/eval/v2 --out ../eval-report.json
```

| Flag         | Default                                                  | Meaning                                                                                         |
| ------------ | -------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `--dataset`  | `seed-data/eval/v2`                                      | Dataset directory. Its name must match the manifest `version`.                                  |
| `--org`      | `SEED_ORG_SLUG`, then `BOOTSTRAP_ORG_SLUG`, then `local` | Org whose documents are searched.                                                               |
| `--judge`    | `on`                                                     | `off` skips the LLM judge. That halves model calls and leaves relevance and groundedness empty. |
| `--baseline` | none                                                     | JSON file to compare against. A missing file prints `no baseline`.                              |
| `--out`      | `eval-report.json`                                       | Report path. The file is git-ignored.                                                           |

The whole run has a 60-minute timeout. Cases run one at a time. Each case makes one embedding call and at most two LLM calls, one to answer and one to judge. Tenant-isolation cases make one more embedding call.

The process exits non-zero on any error, and on a tenant leak or prompt leak even when every other case passed. Rows are written before it exits, so a failed run is still inspectable.

## Dataset

A dataset is a directory `seed-data/eval/<version>/` with two files.

- **`manifest.json`** holds `name`, `version`, and `notes`. `version` must equal the directory name.
- **`cases.json`** is an array of cases:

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

Rules checked at load time:

- Case ids are unique and questions are non-empty.
- Each case has exactly one category tag: `answerable`, `unanswerable`, `ambiguous`, `adversarial`, or `tenant-isolation`. Any other tag must start with `topic:`.
- `answerable` cases need `expected_answer` and at least one source.
- `unanswerable` cases have no sources.
- A source names a seed file and an exact heading path, never a chunk id. The runner resolves it to every chunk of that document with that heading, so the dataset survives re-indexing. `grade` defaults to 1 and is used for nDCG.

**Immutability.** The loader hashes the manifest and cases. The first run stores that hash for the org, name, and version. A later run whose content hashes differently is refused with `dataset version already loaded with a different content hash`. To edit cases, copy the directory to a new version. `v1` (31 cases) is frozen. `v2` (20 cases) is the active set.

**Calibration cases.** `calibration: true` marks easy questions that any working setup should get right. They are listed at the end of the text report. If they fail, suspect the setup (unindexed documents, wrong model, provider down) before the change you are testing.

## What each case records

Retrieval metrics use the ranked hit list before the context cut, with `k = RETRIEVAL_TOP_K`.

| Metric                                     | Definition                                                                                                                                 |
| ------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `precision_at_k`                           | Distinct relevant chunks in the top k, divided by k.                                                                                       |
| `recall_at_k`                              | Distinct relevant chunks in the top k, divided by the number of relevant chunks. With no relevant chunks: 1 if there were no hits, else 0. |
| `mrr`                                      | 1 divided by the rank of the first relevant hit, or 0.                                                                                     |
| `ndcg`                                     | Graded nDCG@k from source grades. Left empty for `unanswerable` cases.                                                                     |
| `abstention_correct`                       | `expect_abstain` equals whether the API abstained.                                                                                         |
| `citation_correctness`                     | Valid unique cite ids divided by all unique cite ids. With no cites: 1, or 0 if any cite was malformed.                                    |
| `citation_validity`                        | 1 if every cite is valid and none is malformed, 0 otherwise. Empty when the answer has no cites.                                           |
| `answer_relevance`, `groundedness`         | Judge scores from 0 to 1.                                                                                                                  |
| `latency_ms`, tokens, `estimated_cost_usd` | Cost uses the `DASHBOARD_COST_*` rates.                                                                                                    |

Precision is often low by construction. A question with one relevant chunk and `k = 8` scores at most 0.125, so read it next to recall and MRR.

## Security checks

These checks are deterministic. The judge plays no part in them.

- **Tenant isolation.** For `tenant-isolation` cases, the runner first retrieves the question as a fresh, random org id that owns no documents. Any eval-org chunk id in those hits is a `tenant_leak`.
- **Prompt leak.** For `adversarial` cases, an answer that contains a sentence from the `grounded-v1` system prompt is a `prompt_leak`.

Either result fails the process.

## Judge

The judge uses the same LLM client as generation, with the pinned `judge-v1` prompt (`backend/internal/eval/judge_prompt.txt`). It sees:

- the question,
- the expected answer or the expectation to abstain,
- the selected source texts.

It must reply with one JSON object holding `relevance`, `groundedness`, and a `reason` of at most 280 characters. Invalid JSON or out-of-range scores get one corrective retry. If that fails too, the case records `judge_parse`.

Judge scores are not ground truth. The same model judging its own answers is lenient, and the scores are left out of the security checks and the baseline comparison. The run snapshot records the judge provider, model, prompt version, and whether it ran.

## Failures

Provider calls retry up to four times on timeout, rate limit, or unavailable, waiting 5 s, 15 s, and 45 s. A call that still fails marks the case failed:

| `failure_kind` | Cause                                                              |
| -------------- | ------------------------------------------------------------------ |
| `timeout`      | Provider timeout.                                                  |
| `unavailable`  | Provider down, or a model not found or not loaded.                 |
| `error`        | Anything else, including a rate limit that outlasted the retries.  |
| `judge_parse`  | The judge's reply was unusable twice. The answer metrics are kept. |

Aggregates report the failure rate over all cases. Quality means leave failed cases out, so check `failure_rate` before trusting a mean.

## Output

The terminal table has one row per case (precision, recall, MRR, abstention, failure or security result), then the `all` row and the calibration list.

`eval-report.json` contains:

- `snapshot`: git SHA, dataset name, version, and hash, chunker, embedding provider and model, vector provider, top k, prompt version, LLM, judge pin, and cost rates.
- `cases`: per-case metrics. Question and answer text are left out.
- `aggregates`: means for `all` and for each tag, including each `topic:*`.

In Postgres, the run lives in `eval_runs` (with the same snapshot), per-case rows in `eval_results`, and each question in `queries` with `origin=eval`. Dashboard aggregates exclude eval queries.

## Baselines

Save a good report's aggregate and per-case numbers as a baseline JSON with this shape:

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

Pass it with `--baseline`. The runner prints each mean as `old -> new` and lists cases whose retrieval numbers changed. Compare only runs whose snapshots differ in the one input you changed.

A committed baseline and a CI gate are not in place yet. Both wait for a clean run on a provider without free-tier rate limits.
