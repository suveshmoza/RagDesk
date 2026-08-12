#!/usr/bin/env bash
set -euo pipefail

URL="${1:?usage: wait-for-http.sh URL [timeout_sec]}"
TIMEOUT="${2:-120}"
START=$(date +%s)

echo "waiting for ${URL} (timeout ${TIMEOUT}s)"
while true; do
  if curl -fsS "$URL" >/dev/null 2>&1; then
    echo "ready: ${URL}"
    exit 0
  fi
  NOW=$(date +%s)
  if (( NOW - START >= TIMEOUT )); then
    echo "timeout waiting for ${URL}" >&2
    exit 1
  fi
  sleep 2
done
