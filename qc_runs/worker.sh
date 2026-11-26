#!/bin/bash
# One QC worker: runs its bundles sequentially through run_bundle.sh.
# usage: worker.sh <worker-id> <uuid> [<uuid> ...]
set -uo pipefail
WID="$1"; shift
ROOT=/home/ec2-user/nitish_trj
echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] worker $WID starting with $# bundle(s): $*"
for u in "$@"; do
  bash "$ROOT/qc_runs/run_bundle.sh" "$u"
  echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] worker $WID finished $u"
done
echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] worker $WID ALL DONE"
