#!/usr/bin/env bash
# Docker lanes (2, 2.5, 3) for ONE bundle. Invoked by qc-par-docker.sh via xargs -P.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
cd "$HERE"

export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE="${QC_DISABLE_JUDGE:-1}"

TRIAL_TIMEOUT="${TRIAL_TIMEOUT:-2400}"
u="${1:?usage: qc-one-docker.sh <uuid>}"
LOG="$HERE/logs/qc-par-docker.log"
log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" >>"$LOG"; }

start=$(date +%s)
log "[$u] start"

if [ ! -s "runs/$u/container.json" ] || [ ! -s "runs/$u/oracle.json" ]; then
  ./run-docker-lanes.sh "$u" 2,2.5 >/dev/null 2>&1
  log "[$u] lanes 2,2.5 rc=$?"
fi

if [ ! -s "runs/$u/dynamic.json" ]; then
  mkdir -p "runs/$u"
  uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$u" \
    --harbor-cmd "$HERE/harbor-bridge.sh" \
    --trial-timeout "$TRIAL_TIMEOUT" \
    --json "runs/$u/dynamic.json" >>"$HERE/logs/$u-lane3.log" 2>&1
  log "[$u] lane 3 rc=$?"
fi

log "[$u] done in $(( $(date +%s) - start ))s"
