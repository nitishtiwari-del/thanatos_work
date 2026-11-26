#!/usr/bin/env bash
# Re-run Lane 1 (static) with the agent-produced Lane 4 alignment.json, per SKILL.md.
# Overwrites qc_runs/<uuid>/static.json so the aggregate report carries QC-12 results.
# MUST run only after the scripted workers have finished (they write static.json first
# for each bundle and would otherwise clobber the alignment-aware run).
set -uo pipefail

ROOT=/home/ec2-user/nitish_trj
TOOLS="$ROOT/ThanatosCurrentQC/thanatos-qc/tools"
CORPUS="$ROOT/qcinprogress"
RUNS="$ROOT/qc_runs"

rc_all=0
for d in "$RUNS"/*/; do
  uuid=$(basename "$d")
  [ -d "$CORPUS/$uuid" ] || continue
  align="$d/alignment.json"
  if [ ! -f "$align" ]; then
    echo "[relane1] $uuid MISSING alignment.json - skipped (Lane 4 incomplete)"
    rc_all=1
    continue
  fi
  echo "[relane1] $uuid re-running Lane 1 with --alignment"
  uv run --quiet --with harbor==0.24.0 "$TOOLS/qc_static.py" "$CORPUS/$uuid" \
    --corpus "$CORPUS" \
    --alignment "$align" \
    --json "$d/static.json" > "$d/lane1-alignment.log" 2>&1
  rc=$?
  verdict=$(uv run --quiet python -c "import json,sys;print(json.load(open(sys.argv[1]))['verdict'])" "$d/static.json" 2>/dev/null || echo UNKNOWN)
  echo "[relane1] $uuid EXIT=$rc verdict=$verdict"
done
exit $rc_all
