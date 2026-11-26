#!/usr/bin/env bash
# Re-run THANATOS QC over the 23 bundles in this folder.
#   ./run-qc.sh [workers]      (default 4)
#
# Lane 1   qc_static.py  QC-01..QC-28   -> runs/<uuid>/static.json
# Lane 1.5 qc_images.py  QC-I3 + QC-I4  -> runs/<uuid>/images.json   (--no-pull --no-build)
#
# --corpus points at THIS folder, so QC-20's cross-bundle originality scan compares each
# bundle against the other 22. Never point --corpus at a tree that also holds a copy of the
# same bundle: QC-20 would compare a bundle against itself and report a false "duplicate task".
#
# Each bundle carries its own tests/alignment.json, so QC-12 resolves it with no extra flags.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
WORKERS="${1:-4}"

mkdir -p "$HERE/runs" "$HERE/logs"
UUID_LIST=$(find "$HERE" -maxdepth 1 -mindepth 1 -type d ! -name runs ! -name logs -exec basename {} \; | sort)
TOTAL=$(printf '%s\n' "$UUID_LIST" | grep -c .)

echo "[qc] $TOTAL bundles | $WORKERS workers | $(date -u +%Y-%m-%dT%H:%M:%SZ)"

one() {
  u="$1"; b="$HERE/$u"; o="$HERE/runs/$u"; mkdir -p "$o"
  uv run --quiet --with harbor==0.24.0 "$TOOLS/qc_static.py" "$b" \
      --corpus "$HERE" --json "$o/static.json" > "$HERE/logs/$u.log" 2>&1
  uv run --quiet "$TOOLS/qc_images.py" "$b" --no-pull --no-build \
      --json "$o/images.json" >> "$HERE/logs/$u.log" 2>&1
  s=$(python3 -c "import json;d=json.load(open('$o/static.json'));c=d['counts'];print(d['verdict'],'F%d W%d'%(c.get('FAIL',0),c.get('WARN',0)))" 2>/dev/null || echo "ERROR")
  i=$(python3 -c "import json;d=json.load(open('$o/images.json'));c=d['counts'];print(d['verdict'],'F%d W%d'%(c.get('FAIL',0),c.get('WARN',0)))" 2>/dev/null || echo "ERROR")
  printf '  %s  static:%-14s images:%s\n' "${u:0:8}" "$s" "$i"
}
export -f one; export HERE TOOLS

printf '%s\n' "$UUID_LIST" | xargs -P "$WORKERS" -I{} bash -c 'one "$@"' _ {}

echo "[qc] done $(date -u +%Y-%m-%dT%H:%M:%SZ) -> $HERE/runs"
echo "[qc] html: uv run $TOOLS/qc_report.py $HERE/runs -o $HERE/qc-report.html --title 'QCed bundles'"
