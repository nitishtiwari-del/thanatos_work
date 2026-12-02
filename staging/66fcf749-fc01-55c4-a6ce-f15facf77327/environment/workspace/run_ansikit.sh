#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# PYTHONDONTWRITEBYTECODE is not needed for a Node source stack, but the
# entrypoint stays a thin shim so the Go port can re-point it at a built binary.
set -eu
cd /workspace
exec node /workspace/bin/ansikit.js "$@"
