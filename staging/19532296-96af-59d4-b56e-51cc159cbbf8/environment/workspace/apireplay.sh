#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
set -eu
cd /workspace
exec node /workspace/bin/apireplay.js "$@"
