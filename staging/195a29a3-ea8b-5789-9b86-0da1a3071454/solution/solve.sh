#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 388441ac1e478a4f78608d90b80c757cada12e29
# FORGE-CANARY-SLOT-1: 3555335f757ead42d80c397bd21a7a43695a5995
# FORGE-CANARY-SLOT-2: 445f49eaad5df96a25e28b5e009ad33e538a0cfb
# FORGE-CANARY-SLOT-3: 3bcf712640940545f51f8d7e274f0a24a26dab5c
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/bin"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/src/levels.rs" "$WORKSPACE/src/levels.rs"
cp "$ORACLE_DIR/src/json.rs" "$WORKSPACE/src/json.rs"
cp "$ORACLE_DIR/src/record.rs" "$WORKSPACE/src/record.rs"
cp "$ORACLE_DIR/src/parse.rs" "$WORKSPACE/src/parse.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/bin" "$WORKSPACE/lib" "$WORKSPACE/package.json"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/pinolog "$@"' > "$WORKSPACE/pinolog.sh"
chmod 755 "$WORKSPACE/pinolog.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
