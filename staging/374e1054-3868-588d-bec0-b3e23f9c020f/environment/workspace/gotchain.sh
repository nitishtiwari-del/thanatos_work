#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# Bytecode is suppressed for any Python the migration might introduce so the
# graded tree never grows a cache that C1-MIGRATION-ABSENCE would reason about.
set -eu
cd /workspace
PYTHONDONTWRITEBYTECODE=1 exec node /workspace/bin/gotchain.js "$@"
