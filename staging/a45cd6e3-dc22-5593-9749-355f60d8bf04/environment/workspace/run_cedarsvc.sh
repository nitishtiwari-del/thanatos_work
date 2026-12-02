#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# The source leg builds the Rocket-model binary once with cargo and then execs
# it; the migration re-points this same path at the built axum binary. For a
# Rust source stack there is no bytecode cache to suppress.
set -eu
cd /workspace
if [ ! -x /workspace/target/release/cedarsvc ]; then
    cargo build --release --manifest-path /workspace/Cargo.toml 1>&2
fi
exec /workspace/target/release/cedarsvc "$@"
