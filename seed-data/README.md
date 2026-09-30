# Seed data

Sample knowledge base and eval fixtures for local demos and eval.

## Layout

| Path | Purpose |
| --- | --- |
| `docs/*.md` | Seed documents (`source_type=seed`) |
| `eval/v1/` | Frozen 31-case dataset. Already loaded runs keep this hash. |
| `eval/v2/manifest.json` | Active dataset name and version. A content change requires a new version directory. |
| `eval/v2/cases.json` | Twenty question fixtures. Tags include a category plus `topic:*`. Sources are a doc filename and heading path, not chunk ids. |

## Loading

```bash
make migrate
make bootstrap   # once
make seed        # enqueue only; run the ingest worker to index
make seed        # second run: skips existing content hashes, exit 0
```

Target org: `SEED_ORG_SLUG` (default: `BOOTSTRAP_ORG_SLUG` or `local`).
Seed directory: `SEED_DATA_DIR` (default: `./seed-data` from the repo root when using `make seed`).
