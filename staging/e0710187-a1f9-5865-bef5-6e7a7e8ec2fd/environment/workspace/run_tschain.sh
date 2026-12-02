#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
set -eu
cd /workspace
exec node /workspace/dist/main.js "$@"
