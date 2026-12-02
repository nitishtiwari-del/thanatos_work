#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# The source leg compiles the Rust sources once into a release binary and then
# runs the CLI through it. The migration re-points this same path at the built
# Java artifact.
set -eu
cd /workspace
if [ ! -x /workspace/target/release/bufkit ]; then
    cargo build --release --manifest-path /workspace/Cargo.toml >/dev/null 2>&1
fi
exec /workspace/target/release/bufkit "$@"
