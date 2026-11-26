#!/bin/bash
set -euo pipefail
patch="$(cd "$(dirname "$0")" && pwd)/fix.patch"
cd "${TASK_WORKSPACE:-/workspace}"
git apply --binary "$patch"
