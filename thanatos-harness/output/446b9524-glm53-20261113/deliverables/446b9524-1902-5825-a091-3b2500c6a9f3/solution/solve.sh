#!/bin/bash
# Oracle entry point: apply the reference Python-to-JavaScript migration to /workspace.
cd "${TASK_WORKSPACE:-/workspace}" && git apply --binary "$(dirname "$0")/fix.patch"
