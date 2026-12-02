#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
set -eu
exec /workspace/bin/cmdtree "$@"
