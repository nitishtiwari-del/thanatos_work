#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# The Go source needs no bytecode suppression; the entrypoint stays a thin shim
# so the TypeScript port can re-point it at the built artifact.
set -eu
cd /workspace
exec /workspace/bin/routekit "$@"
