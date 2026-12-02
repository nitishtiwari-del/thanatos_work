#!/bin/sh
# Harbor verifier entry point. Terminates by writing reward bytes at the fixed Harbor path.
set -eu

LOGDIR="${FORGE_LOGDIR:-/logs}"
mkdir -p "$LOGDIR/verifier"
HERE="$(cd "$(dirname "$0")" && pwd)"

export FORGE_EVIDENCE="$LOGDIR/verifier/evidence.json"

. "$HERE/setup_trace.sh"
export FORGE_BUILD_TRACE="${FORGE_BUILD_TRACE:-$LOGDIR/verifier/build.trace}"

"$FORGE_REAL_PYTHON" "$HERE/capture.py"
"$FORGE_REAL_PYTHON" "$HERE/run_checkers.py" --logdir "$LOGDIR"
"$FORGE_REAL_PYTHON" "$HERE/suite_runner.py" "$HERE/test_output.py"
