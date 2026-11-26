#!/usr/bin/env bash
# Oracle entry point: upstream's own migration, base commit -> reference commit.
set -euo pipefail
cd "${TASK_WORKSPACE:-/workspace}"
# A few upstream files (a Windows Zone.Identifier sidecar among them) differ from the recorded
# diff context by trailing whitespace alone. Ignore whitespace when matching context; the patch
# content itself is applied verbatim.
git apply --binary --ignore-whitespace "$(dirname "$0")/fix.patch"
