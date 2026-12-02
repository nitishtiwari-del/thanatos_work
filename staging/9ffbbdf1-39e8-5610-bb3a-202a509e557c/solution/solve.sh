#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: a0a1c04eab5df9cc501cb652d54e588a9c914f57
# FORGE-CANARY-SLOT-1: 3dba483b661b0a1463aacf6cf01107fdcf60cbca
# FORGE-CANARY-SLOT-2: ae78e4739e7658c5b5d1806c0494c0c9672a4579
# FORGE-CANARY-SLOT-3: 7cbccd195063b1a2ddc5b86dd26a6e040dcf6f24
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/links.rs"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/src/json.rs" "$WORKSPACE/src/json.rs"
cp "$ORACLE_DIR/src/chain.rs" "$WORKSPACE/src/chain.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/src/links.rs" "$WORKSPACE/src/fold.rs"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'exec /workspace/target/release/jsonchain "$@"' > "$WORKSPACE/run_jsonchain.sh"
chmod 755 "$WORKSPACE/run_jsonchain.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
