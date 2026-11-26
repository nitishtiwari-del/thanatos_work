#!/usr/bin/env bash
# Re-run Lane 3 for one bundle with the reverted 6-key wrapper.
# ANTHROPIC_API_KEY is exported (not --verifier-env injected) so harbor resolves
# the bundle's own ${ANTHROPIC_API_KEY} template from the host env.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; cd "$HERE"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1
u="$1"; LOG="$HERE/logs/relane3.log"
[ -s "runs/$u/dynamic.json" ] && cp "runs/$u/dynamic.json" "logs/$u-dynamic.prev2.json"
printf '[%s] [%s] start\n' "$(date -u +%H:%M:%S)" "${u:0:8}" >>"$LOG"
s=$(date +%s)
uv run --quiet --offline --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$HERE/$u" \
  --harbor-cmd "$HERE/harbor-bridge.sh" --trial-timeout 2400 \
  --json "runs/$u/dynamic.json" >>"$HERE/logs/$u-relane3.log" 2>&1
printf '[%s] [%s] rc=%s in %ss\n' "$(date -u +%H:%M:%S)" "${u:0:8}" "$?" "$(( $(date +%s)-s ))" >>"$LOG"
