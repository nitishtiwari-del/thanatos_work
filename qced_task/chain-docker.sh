#!/usr/bin/env bash
# Runs the remaining docker lanes end to end, unattended.
# Lanes are chained rather than parallel: each bundle's image is ~3 GiB and only
# ~47 GiB is free, so concurrent sweeps would exhaust the disk.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
cd "$HERE"

WAIT_PID="${1:-}"

stamp() { date -u +%H:%M:%S; }

if [ -n "$WAIT_PID" ]; then
  echo "[$(stamp)] waiting for pid $WAIT_PID (lane 2 sweep) to finish"
  while kill -0 "$WAIT_PID" 2>/dev/null; do sleep 30; done
  echo "[$(stamp)] pid $WAIT_PID done"
fi

for lanes in 2 2.5 3; do
  echo "[$(stamp)] ===== sweep lane $lanes ====="
  ./sweep-docker.sh "$lanes"
  echo "[$(stamp)] ===== sweep lane $lanes finished rc=$? ====="
done

echo "[$(stamp)] ALL DOCKER LANES COMPLETE"
