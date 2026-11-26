#!/usr/bin/env bash
# Lane 3 (dynamic) sweep for all 18 bundles, routed through the Codex bridge.
#
# Judge transport: harbor-bridge.sh injects OPENAI_BASE_URL etc. into the
# verifier via --verifier-env. harbor's egress sidecar resets plain-HTTP egress
# to a custom port even when allowlisted, so the judge cannot reach the bridge
# from inside the verifier; QC_DISABLE_JUDGE=1 selects the bundle authors'
# behaviour-only mode (tests/test.sh:3) which the kit scores as WARN, not
# INCOMPLETE. No bundle is modified.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE="${QC_DISABLE_JUDGE:-1}"

TRIAL_TIMEOUT="${TRIAL_TIMEOUT:-2400}"
MIN_FREE_GIB="${MIN_FREE_GIB:-12}"
LOG="$HERE/logs/lane3-sweep.log"
mkdir -p "$HERE/runs" "$HERE/logs"

log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }
free_gib() { df -g /System/Volumes/Data 2>/dev/null | awk 'NR==2{print $4}'; }

cd "$HERE"
find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs \
  -exec basename {} \; | sort > /tmp/lane3_bundles.txt

total=$(wc -l < /tmp/lane3_bundles.txt | tr -d ' ')
log "lane3 sweep start: $total bundles, judge_disabled=$QC_DISABLE_JUDGE"

n=0
while IFS= read -r uuid; do
  [ -n "$uuid" ] || continue
  n=$((n + 1))
  out="$HERE/runs/$uuid/dynamic.json"

  if [ -s "$out" ] && grep -q 'JUDGE-FREE run' "$out" 2>/dev/null; then
    log "[$n/$total] $uuid already swept; skipping"
    continue
  fi

  avail=$(free_gib)
  if [ -n "$avail" ] && [ "$avail" -lt "$MIN_FREE_GIB" ]; then
    log "[$n/$total] ABORT: only ${avail}GiB free (< ${MIN_FREE_GIB})"
    break
  fi

  log "[$n/$total] $uuid start (${avail}GiB free)"
  start=$(date +%s)
  mkdir -p "$HERE/runs/$uuid"
  uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$uuid" \
    --harbor-cmd "$HERE/harbor-bridge.sh" \
    --trial-timeout "$TRIAL_TIMEOUT" \
    --json "$out" >> "$HERE/logs/$uuid-lane3.log" 2>&1
  rc=$?
  log "[$n/$total] $uuid rc=$rc in $(( $(date +%s) - start ))s"
done < /tmp/lane3_bundles.txt

log "lane3 sweep done"
