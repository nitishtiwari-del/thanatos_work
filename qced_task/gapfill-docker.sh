#!/usr/bin/env bash
# Re-run any bundle/lane whose JSON is missing after the main chain.
# Transient ECR pull failures (Docker Desktop proxy timeouts) leave gaps that
# are retryable; this finds them and retries only those, never a whole sweep.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
cd "$HERE"

LOG="$HERE/logs/docker-gapfill.log"
mkdir -p "$HERE/logs"
log() { echo "[$(date -u +%H:%M:%S)] $*" | tee -a "$LOG"; }

declare -a LANE_FILE=("2:container" "2.5:oracle" "3:dynamic")

find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs \
  -exec basename {} \; | sort > /tmp/gapfill_bundles.txt

PASSES="${1:-2}"   # retry rounds
for round in $(seq 1 "$PASSES"); do
  gaps=0
  log "===== gap-fill round $round ====="
  while IFS= read -r uuid; do
    [ -n "$uuid" ] || continue
    missing=""
    for pair in "${LANE_FILE[@]}"; do
      lane="${pair%%:*}"; file="${pair##*:}"
      json="$HERE/runs/$uuid/$file.json"
      if [ ! -s "$json" ]; then
        missing="${missing:+$missing,}$lane"
      fi
    done
    if [ -n "$missing" ]; then
      gaps=$((gaps + 1))
      log "$uuid missing lanes: $missing -> retrying"
      start=$(date +%s)
      ./run-docker-lanes.sh "$uuid" "$missing" >/dev/null 2>&1
      rc=$?
      log "$uuid rc=$rc in $(( $(date +%s) - start ))s"
    fi
  done < /tmp/gapfill_bundles.txt
  log "round $round: $gaps bundle(s) had gaps"
  [ "$gaps" -eq 0 ] && break
done

log "gap-fill done"
