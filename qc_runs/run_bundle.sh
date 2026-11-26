#!/bin/bash
# QC one bundle: lanes 1, 1.5, 2, 2.5, 3. Lane 4 is agent-performed and lands in
# qc_runs/<uuid>/alignment.json; lane 1 is re-run with --alignment afterwards by
# relane1.sh. All output goes under qc_runs/<uuid>/ -- never into the bundle.
set -uo pipefail
export CI=true DEBIAN_FRONTEND=noninteractive GIT_TERMINAL_PROMPT=0 GIT_PAGER=cat PAGER=cat
export GIT_EDITOR=: EDITOR=: PIP_NO_INPUT=1

UUID="$1"
ROOT=/home/ec2-user/nitish_trj
CORPUS="$ROOT/qcinprogress"
B="$CORPUS/$UUID"
OUT="$ROOT/qc_runs/$UUID"
T="$ROOT/ThanatosCurrentQC/thanatos-qc/tools"
mkdir -p "$OUT"

log() { echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] $UUID $*"; }

lane() {           # lane <name> <logfile> -- <cmd...>
  local name="$1" logf="$2"; shift 3
  local t0=$SECONDS
  log "$name START"
  "$@" >"$OUT/$logf" 2>&1
  local rc=$?
  log "$name EXIT=$rc ($((SECONDS - t0))s)"
  return $rc
}

lane "lane1-static" lane1.log -- \
  uv run --quiet --with harbor==0.24.0 "$T/qc_static.py" "$B" \
    --corpus "$CORPUS" --json "$OUT/static.json"

lane "lane1.5-images" lane15.log -- \
  uv run --quiet "$T/qc_images.py" "$B" --json "$OUT/images.json"

lane "lane2-container" lane2.log -- \
  uv run --quiet "$T/qc_container.py" "$B" --json "$OUT/container.json"

lane "lane2.5-oracle" lane25.log -- \
  uv run --quiet "$T/qc_oracle.py" "$B" --json "$OUT/oracle.json"

# Lane 3 runs on a judge-free copy (no judge key on this host).
JF="$OUT/jf/$UUID"
rm -rf "$OUT/jf"
mkdir -p "$OUT/jf"
cp -a "$B" "$OUT/jf/"
python3 "$ROOT/qc_runs/mk_judgefree.py" "$JF" >>"$OUT/lane3-prep.log" 2>&1

lane "lane3-dynamic" lane3.log -- \
  uv run --quiet "$T/qc_dynamic.py" "$JF" \
    --oracle 3 --nop --adversarial --known-wrong --mutants 3 --variant \
    --harbor-cmd "uvx harbor==0.24.0" --json "$OUT/dynamic.json"

rm -rf "$OUT/jf"
log "ALL LANES DONE"
