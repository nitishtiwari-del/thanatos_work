#!/usr/bin/env bash
# Waits for the docker-lane chain, fills any gaps left by transient pull
# failures, then regenerates the HTML report and writes a final verdict table.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
cd "$HERE"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
LOG="$HERE/logs/finalize.log"
WAIT_PID="${1:-}"

log() { echo "[$(date -u +%H:%M:%S)] $*" | tee -a "$LOG"; }

log "=== finalize start ==="

if [ -n "$WAIT_PID" ]; then
  log "waiting for chain pid $WAIT_PID"
  while kill -0 "$WAIT_PID" 2>/dev/null; do sleep 60; done
  log "chain pid $WAIT_PID exited"
fi

log "--- gap-fill pass ---"
./gapfill-docker.sh 3 >>"$LOG" 2>&1
log "gap-fill rc=$?"

log "--- lane inventory ---"
for lane in static images container oracle dynamic; do
  n=$(ls runs/*/"$lane".json 2>/dev/null | wc -l | tr -d ' ')
  log "  $lane: $n/18"
done

log "--- regenerating HTML report ---"
uv run "$TOOLS/qc_report.py" runs -o report.html --title "qced_task full re-verification (all lanes)" >>"$LOG" 2>&1
log "qc_report rc=$?"

log "--- final verdict tally ---"
python3 - <<'PY' 2>&1 | tee -a "$LOG"
import json, pathlib, collections
state = pathlib.Path("qc_state.json")
if not state.is_file():
    print("qc_state.json missing")
    raise SystemExit(1)
data = json.loads(state.read_text())
bundles = data.get("bundles", data) if isinstance(data, dict) else data
tally = collections.Counter()
rows = []
for key, val in (bundles.items() if isinstance(bundles, dict) else []):
    v = val.get("verdict", "?") if isinstance(val, dict) else str(val)
    tally[v] += 1
    rows.append((key[:8], v))
for uuid, v in sorted(rows):
    print(f"{uuid}  {v}")
print("---")
for v, n in sorted(tally.items()):
    print(f"{v}: {n}")
PY

log "=== finalize done ==="
