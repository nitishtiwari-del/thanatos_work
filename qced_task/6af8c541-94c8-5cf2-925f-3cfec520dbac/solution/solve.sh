#!/bin/bash
set -euo pipefail
patch="$(cd "$(dirname "$0")" && pwd)/fix.patch"
cd "${TASK_WORKSPACE:-/workspace}"
# cmd/expr is the task's Go command (it is not part of the base commit, so fix.patch does not list it); the rewrite
# replaces it with the Rust binary.
rm -rf cmd
git apply --binary "$patch"
