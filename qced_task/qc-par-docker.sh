#!/usr/bin/env bash
# Parallel docker lanes for every bundle still missing 2 / 2.5 / 3, then regenerate the report.
# Usage: ./qc-par-docker.sh [workers]
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
cd "$HERE"

export PATH="$HOME/.local/bin:$PATH"
export OPENAI_API_KEY="${OPENAI_API_KEY:-codex-bridge}"
export ANTHROPIC_API_KEY="${ANTHROPIC_API_KEY:-codex-bridge}"
export QC_DISABLE_JUDGE=1
export TRIAL_TIMEOUT="${TRIAL_TIMEOUT:-2400}"

WORKERS="${1:-3}"
LOG="$HERE/logs/qc-par-docker.log"
mkdir -p logs runs
log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

free_gib() { df -g /System/Volumes/Data 2>/dev/null | awk 'NR==2{print $4}'; }

find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs -exec basename {} \; \
  | sort > /tmp/par_all.txt

: > /tmp/par_pending.txt
while IFS= read -r u; do
  [ -s "runs/$u/container.json" ] && [ -s "runs/$u/oracle.json" ] && [ -s "runs/$u/dynamic.json" ] && continue
  echo "$u" >> /tmp/par_pending.txt
done < /tmp/par_all.txt

n=$(wc -l < /tmp/par_pending.txt | tr -d ' ')
log "=== parallel docker lanes: $n pending, $WORKERS workers, $(free_gib) GiB free ==="
[ "$n" = "0" ] || xargs -P "$WORKERS" -I{} "$HERE/qc-one-docker.sh" {} < /tmp/par_pending.txt

log "=== lanes done, $(free_gib) GiB free; regenerating report ==="
uv run --offline "$TOOLS/qc_report.py" runs -o report.html \
  --title "qced_task full QC (current folder)" >>"$LOG" 2>&1
log "qc_report rc=$?"

uv run --offline python - <<'EOF' 2>&1 | tee -a "$LOG"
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
EOF

log "=== PAR-DOCKER DONE ==="
