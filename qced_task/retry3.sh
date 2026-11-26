#!/usr/bin/env bash
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; cd "$HERE"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1
LOG="$HERE/logs/retry3.log"
log(){ printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }
for u in 8f073cd5-b721-5369-8c88-a1d0fb353892 e79a935a-1e4f-5ca4-9ce0-4851266ef98b d1d907d7-81a9-5b1e-bd5c-591241fa30c2; do
  free=$(df -g /System/Volumes/Data | awk 'NR==2{print $4}')
  if [ "${free:-0}" -lt 12 ]; then log "ABORT: only ${free}GiB free"; break; fi
  log "retry $u (${free}GiB free)"; s=$(date +%s)
  cp "runs/$u/dynamic.json" "logs/$u-dynamic.prev.json" 2>/dev/null
  uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$u" \
    --harbor-cmd "$HERE/harbor-bridge.sh" --trial-timeout 2400 \
    --json "runs/$u/dynamic.json" >>"$HERE/logs/$u-lane3.log" 2>&1
  log "  rc=$? in $(( $(date +%s) - s ))s"
done
log "regenerating report"
uv run --offline "$TOOLS/qc_report.py" runs -o report.html --title "qced_task full re-verification (all lanes)" >>"$LOG" 2>&1
log "=== RETRY3 DONE ==="
