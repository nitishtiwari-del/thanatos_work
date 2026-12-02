#!/bin/sh
# Stable front door. The migration must keep this path and this contract. The
# source stack is a Rust crate, so this execs the built source binary; the
# migration re-points it at the edition-2024 terminal-link artifact without
# changing the path or the invocation contract. Bytecode is suppressed for any
# Python the migration might introduce so the graded tree never grows a cache
# that C1-MIGRATION-ABSENCE would then have to reason about.
set -eu
cd /workspace
PYTHONDONTWRITEBYTECODE=1 exec /workspace/target/release/clapchain "$@"
