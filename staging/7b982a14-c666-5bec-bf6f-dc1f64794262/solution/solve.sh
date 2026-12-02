#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: fede4000a667023bb32119e0abf708c4af3b0a8c
# FORGE-CANARY-SLOT-1: 90aca316a62fa07f5e32eee2a65bdeb227a91aff
# FORGE-CANARY-SLOT-2: 2fac581ca86256967170b772e984165615b2c375
# FORGE-CANARY-SLOT-3: 2aee8738c7bbfe0b7a03c7891e325cd9104dd97d
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/actix_app.rs"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/Cargo.lock" "$WORKSPACE/Cargo.lock"
cp "$ORACLE_DIR/src/json.rs" "$WORKSPACE/src/json.rs"
cp "$ORACLE_DIR/src/axum_app.rs" "$WORKSPACE/src/axum_app.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/src/actix_app.rs"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/newsreplay "$@"' > "$WORKSPACE/run_newsreplay.sh"
chmod 755 "$WORKSPACE/run_newsreplay.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
