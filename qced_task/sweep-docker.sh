#!/usr/bin/env bash
# Sequentially runs the given docker lanes over every bundle in this directory.
# Sequential by design: each image is ~3 GiB against ~47 GiB free, so the
# per-bundle image removal in run-docker-lanes.sh is what keeps disk bounded.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
cd "$HERE"

LANES="${1:-2}"
SWEEP_LOG="$HERE/logs/docker-sweep-${LANES}.log"
mkdir -p logs runs

stamp() { date -u +%H:%M:%S; }

echo "[$(stamp)] sweep start lanes=$LANES" | tee -a "$SWEEP_LOG"

n=0
find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs -exec basename {} \; | sort > /tmp/sweep_bundles.txt
while IFS= read -r uuid; do
  [ -n "$uuid" ] || continue
  n=$((n + 1))
  t0=$(date +%s)
  echo "[$(stamp)] [$n] $uuid start" | tee -a "$SWEEP_LOG"
  ./run-docker-lanes.sh "$uuid" "$LANES"
  rc=$?
  t1=$(date +%s)
  echo "[$(stamp)] [$n] $uuid rc=$rc in $((t1 - t0))s" | tee -a "$SWEEP_LOG"
done < /tmp/sweep_bundles.txt

echo "[$(stamp)] sweep done lanes=$LANES bundles=$n" | tee -a "$SWEEP_LOG"
