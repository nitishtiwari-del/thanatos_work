#!/bin/sh
# Stable front door. The migration must keep this path and this contract. The
# source stack is a Rust crate, so this execs the built source binary; the
# migration re-points it at the terminal-edition-built artifact without changing
# the path or the invocation contract.
set -eu
cd /workspace
exec /workspace/target/release/jsonchain "$@"
