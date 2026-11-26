#!/bin/bash
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${TASK_WORKSPACE:-/workspace}"
git apply --binary --whitespace=nowarn "$here/fix.patch"
python3 -m pip install -q -r requirements.txt -r test-requirements.txt
