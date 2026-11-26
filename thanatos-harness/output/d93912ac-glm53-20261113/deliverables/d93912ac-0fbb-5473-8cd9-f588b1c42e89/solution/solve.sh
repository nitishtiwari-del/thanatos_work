#!/usr/bin/env bash
# Applies the reference migration to the delivered workspace.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${TASK_WORKSPACE:-/workspace}"
git apply --binary --whitespace=nowarn "$here/fix.patch"
