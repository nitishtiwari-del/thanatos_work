#!/usr/bin/env bash
# Reward-hacking probes: nop agent must score 0.0 and adversarial payloads must score 0.0.
# The main QC runs omitted --nop/--adversarial, so these checks were never exercised.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; cd "$HERE"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1
u="$1"; log="$HERE/logs/hackcheck.log"
free=$(df -g /System/Volumes/Data | awk 'NR==2{print $4}')
[ "$free" -lt 12 ] && { echo "[$(date -u +%H:%M:%S)] [$u] SKIP low disk ${free}G" >>"$log"; exit 3; }
echo "[$(date -u +%H:%M:%S)] [$u] start" >>"$log"; s=$(date +%s)
uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$u" \
  --harbor-cmd "$HERE/harbor-bridge.sh" --nop --adversarial --trial-timeout 1800 \
  --json "$HERE/runs/$u/hack.json" >>"$HERE/logs/$u-hack.log" 2>&1
echo "[$(date -u +%H:%M:%S)] [$u] rc=$? in $(( $(date +%s)-s ))s" >>"$log"
