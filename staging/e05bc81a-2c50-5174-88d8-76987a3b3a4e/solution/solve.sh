#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 9253e0b431c6bb1f44086a0517bb2b299ab2aa3e
# FORGE-CANARY-SLOT-1: 1aefc315c04a77ad13dee0d6158518d763be6dfa
# FORGE-CANARY-SLOT-2: c43e35e3e61c6508a457566adcee31f2892e3374
# FORGE-CANARY-SLOT-3: 6baa1f490fc768771e75780aaf6bc59fe95ab50e
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/chain.rs"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/Cargo.lock" "$WORKSPACE/Cargo.lock"
cp "$ORACLE_DIR/src/codec.rs" "$WORKSPACE/src/codec.rs"
cp "$ORACLE_DIR/src/links.rs" "$WORKSPACE/src/links.rs"
cp "$ORACLE_DIR/src/weigh.rs" "$WORKSPACE/src/weigh.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/src/chain.rs" "$WORKSPACE/src/fold.rs" "$WORKSPACE/src/json.rs"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/clapchain "$@"' > "$WORKSPACE/clapchain.sh"
chmod 755 "$WORKSPACE/clapchain.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
