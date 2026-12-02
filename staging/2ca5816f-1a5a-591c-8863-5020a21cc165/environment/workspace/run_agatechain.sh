#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# Bytecode is suppressed so the graded tree never grows a __pycache__ that
# C1-MIGRATION-ABSENCE would then have to reason about.
set -eu
cd /workspace
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m agatechain.cli "$@"
