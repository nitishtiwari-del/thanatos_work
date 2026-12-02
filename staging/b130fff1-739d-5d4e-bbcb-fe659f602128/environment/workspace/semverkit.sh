#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# PYTHONDONTWRITEBYTECODE has no effect for a Rust source stack, but the tree
# still carries exactly one top-level entrypoint so the migration has one
# interface to re-point at the built TypeScript artifact.
set -eu
cd /workspace
exec /workspace/target/release/semverkit "$@"
