#!/usr/bin/env bash
# Waits for the docker-lane chain, retries the one FAILed oracle lane, finalizes.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
cd "$HERE"

PID="${1:-}"
LOG="$HERE/logs/requeue.log"
mkdir -p "$HERE/logs"

log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

if [ -n "$PID" ]; then
  log "waiting for chain pid $PID"
  while kill -0 "$PID" 2>/dev/null; do sleep 60; done
  log "chain pid $PID exited"
fi

# QC-O3 failed while the oracle sweep saturated the machine. wire.py replays
# socket serve cases, whose timing is load-sensitive, so one quiet-machine retry
# separates a flake from genuine reference non-determinism.
U=e79a935a-1e4f-5ca4-9ce0-4851266ef98b
if [ -s "runs/$U/oracle.json" ] && grep -q '"FAIL"' "runs/$U/oracle.json"; then
  log "oracle FAIL present for $U; preserving first attempt and retrying"
  cp "runs/$U/oracle.json" "logs/$U-oracle.first-attempt.json"
  rm -f "runs/$U/oracle.json"
  ./run-docker-lanes.sh "$U" 2.5 >>"$LOG" 2>&1
  log "retry exit=$?"
  if [ -s "runs/$U/oracle.json" ]; then
    log "retry verdict: $(python3 -c "import json;print(json.load(open('runs/$U/oracle.json'))['verdict'])" 2>/dev/null || echo unreadable)"
  else
    log "retry produced no JSON; restoring first attempt"
    cp "logs/$U-oracle.first-attempt.json" "runs/$U/oracle.json"
  fi
else
  log "no oracle FAIL to retry for $U"
fi

log "running finalize"
./finalize-qc.sh >>"$LOG" 2>&1
log "REQUEUE + FINALIZE COMPLETE"
