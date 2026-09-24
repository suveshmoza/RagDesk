# Seed data

Sample knowledge base and eval fixtures for local demos and eval.

## Layout

| Path | Purpose |
| --- | --- |
| `docs/*.md` | Seed documents (`source_type=seed`) |
| `eval/cases.json` | Initial question fixtures (`answerable` / `unanswerable` / `ambiguous`) |

## Loading

```bash
make migrate
make bootstrap   # once
make seed        # enqueue only; run the ingest worker to index
make seed        # second run: skips existing content hashes, exit 0
```

Target org: `SEED_ORG_SLUG` (default: `BOOTSTRAP_ORG_SLUG` or `local`).
Seed directory: `SEED_DATA_DIR` (default: `./seed-data` from the repo root when using `make seed`).
