#!/usr/bin/env bash
# Run the docker lanes (2, 2.5, 3) for every bundle still missing them, then
# regenerate the combined report over all present bundles.
#
# Lane 3 goes through harbor-bridge.sh with QC_DISABLE_JUDGE=1: harbor's egress
# sidecar resets plain-HTTP egress to a custom port, so the in-verifier judge
# cannot reach the Codex bridge. Judge-free trials are the team's standing
# practice (WAIVERS.md QC-D1, all 45 tasks).
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
cd "$HERE"

export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1

TRIAL_TIMEOUT="${TRIAL_TIMEOUT:-2400}"
MIN_FREE_GIB="${MIN_FREE_GIB:-12}"
LOG="$HERE/logs/qc-missing-docker.log"
mkdir -p "$HERE/logs"

log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }
free_gib() { df -g /System/Volumes/Data 2>/dev/null | awk 'NR==2{print $4}'; }

find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs \
  -exec basename {} \; | sort > /tmp/all_bundles.txt

PENDING=()
while IFS= read -r u; do
  [ -s "runs/$u/container.json" ] && [ -s "runs/$u/oracle.json" ] \
    && [ -s "runs/$u/dynamic.json" ] && continue
  PENDING+=("$u")
done < /tmp/all_bundles.txt

log "=== docker lanes for ${#PENDING[@]} bundle(s), $(free_gib) GiB free ==="

n=0
for u in "${PENDING[@]}"; do
  n=$((n + 1))
  fg="$(free_gib)"
  if [ "${fg:-0}" -lt "$MIN_FREE_GIB" ]; then
    log "ABORT: only ${fg} GiB free (< $MIN_FREE_GIB)"
    break
  fi
  log "[$n/${#PENDING[@]}] $u start (${fg}GiB free)"

  if [ ! -s "runs/$u/container.json" ] || [ ! -s "runs/$u/oracle.json" ]; then
    t0=$(date +%s)
    ./run-docker-lanes.sh "$u" 2,2.5 >>"$LOG" 2>&1
    log "[$n] $u lanes 2+2.5 rc=$? in $(( $(date +%s) - t0 ))s"
  fi

  if [ ! -s "runs/$u/dynamic.json" ]; then
    t0=$(date +%s)
    uv run --quiet --offline --with harbor==0.24.0 \
      "$TOOLS/qc_dynamic.py" "$HERE/$u" \
      --harbor-cmd "$HERE/harbor-bridge.sh" \
      --trial-timeout "$TRIAL_TIMEOUT" \
      --json "runs/$u/dynamic.json" >>"$HERE/logs/$u-lane3.log" 2>&1
    log "[$n] $u lane 3 rc=$? in $(( $(date +%s) - t0 ))s"
  fi
done

log "regenerating report over all present bundles"
uv run --offline "$TOOLS/qc_report.py" runs \
  -o report.html --title "qced_task re-verification (current folder)" >>"$LOG" 2>&1
log "qc_report rc=$?"

uv run --offline python - <<'PY' 2>&1 | tee -a "$LOG"
import json, collections, pathlib
s = json.loads(pathlib.Path("qc_state.json").read_text())
b = s.get("bundles", s)
rows = {k: (v.get("verdict") if isinstance(v, dict) else v) for k, v in b.items()}
print("--- final verdict tally ---")
for k in sorted(rows):
    print(f"{k[:8]}  {rows[k]}")
print("---")
for verdict, count in sorted(collections.Counter(rows.values()).items()):
    print(f"{verdict}: {count}")
PY

log "=== MISSING-DOCKER DONE ==="
