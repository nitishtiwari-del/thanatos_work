#!/bin/bash
# Re-run Lane 3 only, for bundles whose first Lane 3 recorded an INVALID TRIAL
# (harbor refusing network_mode='allowlist' under 4-way parallel load).
# Runs the given uuids SEQUENTIALLY to remove that contention. Overwrites
# qc_runs/<uuid>/dynamic.json. Never writes inside a bundle.
set -uo pipefail
export CI=true DEBIAN_FRONTEND=noninteractive GIT_TERMINAL_PROMPT=0 GIT_PAGER=cat PAGER=cat
export GIT_EDITOR=: EDITOR=: PIP_NO_INPUT=1

ROOT=/home/ec2-user/nitish_trj
CORPUS="$ROOT/qcinprogress"
T="$ROOT/ThanatosCurrentQC/thanatos-qc/tools"

for UUID in "$@"; do
  B="$CORPUS/$UUID"
  OUT="$ROOT/qc_runs/$UUID"
  JF="$OUT/jf/$UUID"
  log() { echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] $UUID $*"; }

  [ -d "$B" ] || { log "NO SUCH BUNDLE"; continue; }
  cp -a "$OUT/dynamic.json" "$OUT/dynamic.invalidtrial.json" 2>/dev/null

  rm -rf "$OUT/jf"; mkdir -p "$OUT/jf"
  cp -a "$B" "$OUT/jf/"
  python3 "$ROOT/qc_runs/mk_judgefree.py" "$JF" >>"$OUT/lane3-prep.log" 2>&1

  t0=$SECONDS
  log "lane3-dynamic RERUN START"
  uv run --quiet "$T/qc_dynamic.py" "$JF" \
    --oracle 3 --nop --adversarial --known-wrong --mutants 3 --variant \
    --harbor-cmd "uvx harbor==0.24.0" --json "$OUT/dynamic.json" \
    >"$OUT/lane3-rerun.log" 2>&1
  rc=$?
  log "lane3-dynamic RERUN EXIT=$rc ($((SECONDS - t0))s)"
  rm -rf "$OUT/jf"
done
echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] rerun ALL DONE"
