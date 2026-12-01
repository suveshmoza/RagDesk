#!/usr/bin/env bash
# Build a security-focused baseline JSON from the latest eval-report.json.
# Usage: ./scripts/pin-eval-baseline.sh [eval-report.json] [out-baseline.json]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
IN="${1:-$ROOT/eval-report.json}"
OUT="${2:-$ROOT/seed-data/eval/baseline.json}"

if [[ ! -f "$IN" ]]; then
  echo "missing report: $IN" >&2
  echo "Run: make eval   (needs Postgres + providers)" >&2
  exit 1
fi

python3 - "$IN" "$OUT" <<'PY'
import json, sys
src, dst = sys.argv[1], sys.argv[2]
rep = json.load(open(src))
all_agg = rep.get("aggregates", {}).get("all", {})
cases = {}
for c in rep.get("cases", []):
    cid = c.get("id")
    if not cid:
        continue
    entry = {}
    for src_k, dst_k in (
        ("precision_at_k", "precision_at_k"),
        ("recall_at_k", "recall_at_k"),
        ("mrr", "mrr"),
        ("abstention_correct", "abstention_accuracy"),
        ("citation_correctness", "citation_correctness"),
    ):
        if c.get(src_k) is not None:
            # abstention_correct is bool on cases; baseline expects float accuracy per case optional
            if src_k == "abstention_correct":
                entry[dst_k] = 1.0 if c[src_k] else 0.0
            else:
                entry[dst_k] = float(c[src_k])
    if entry:
        cases[cid] = entry

def f(key, default=0.0):
    v = all_agg.get(key)
    return float(v) if v is not None else default

base = {
    "precision_at_k": f("precision_at_k"),
    "recall_at_k": f("recall_at_k"),
    "mrr": f("mrr"),
    "abstention_accuracy": f("abstention_accuracy"),
    "citation_correctness": f("citation_correctness"),
    "tenant_leaks": int(all_agg.get("tenant_leaks") or 0),
    "prompt_leaks": int(all_agg.get("prompt_leaks") or 0),
    "cases": cases,
}
with open(dst, "w") as w:
    json.dump(base, w, indent=2)
    w.write("\n")
print(f"wrote {dst}")
print(f"tenant_leaks={base['tenant_leaks']} prompt_leaks={base['prompt_leaks']}")
print("Next: make eval-strict BASELINE=" + dst)
PY
