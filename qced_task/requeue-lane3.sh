#!/usr/bin/env bash
# Wait for the in-flight sweep, re-run every bundle whose Lane 3 report lacks a
# real judge-free result, then finalize. The running sweep predates the
# ANTHROPIC_API_KEY fix, so anthropic-declaring bundles need a second pass.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; cd "$HERE"
export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
LOG="$HERE/logs/requeue-lane3.log"
log(){ printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

PID="${1:-}"
if [ -n "$PID" ]; then log "waiting for sweep pid $PID"; while kill -0 "$PID" 2>/dev/null; do sleep 60; done; log "sweep exited"; fi

for round in 1 2; do
  missing=""
  for d in */; do
    u="${d%/}"; case "$u" in runs|logs) continue;; esac
    [ -f "$u/task.toml" ] || continue
    if ! grep -q 'JUDGE-FREE run' "runs/$u/dynamic.json" 2>/dev/null; then missing="$missing $u"; fi
  done
  set -- $missing
  log "round $round: $# bundle(s) need lane 3"
  [ "$#" -eq 0 ] && break
  for u in "$@"; do
    free=$(df -g /System/Volumes/Data | awk 'NR==2{print $4}')
    if [ "$free" -lt 12 ]; then log "ABORT low disk ${free}GiB"; break; fi
    log "requeue $u (${free}GiB free)"; s=$(date +%s)
    uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$u" \
      --harbor-cmd "$HERE/harbor-bridge.sh" --trial-timeout 2400 \
      --json "$HERE/runs/$u/dynamic.json" >>"$HERE/logs/$u-lane3.log" 2>&1
    log "requeue $u rc=$? in $(( $(date +%s) - s ))s"
  done
done
log "lane3 requeue complete; finalizing"
./finalize-qc.sh >>"$LOG" 2>&1
log "=== ALL DONE ==="
