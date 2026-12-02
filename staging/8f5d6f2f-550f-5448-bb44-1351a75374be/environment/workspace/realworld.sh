#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# The binary is built once and then exec'd directly rather than run through
# `go run`, because `go run` collapses a non-zero child exit onto its own exit
# 1 and would destroy the 2/3/4 exit contract this tool promises. Exec'ing the
# built binary passes the child's exit code through unchanged.
set -eu
cd /workspace
if [ ! -x /workspace/bin/realworld ]; then
    go build -o /workspace/bin/realworld ./cmd/realworld 1>&2
fi
exec /workspace/bin/realworld "$@"
