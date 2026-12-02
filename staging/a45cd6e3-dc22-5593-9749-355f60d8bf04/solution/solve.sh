#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 588cdc260231c1bc84ad0c9d3fbd6faaa47d3a36
# FORGE-CANARY-SLOT-1: 5b707f193eb1013f6f991d54914d92fbb25dcc94
# FORGE-CANARY-SLOT-2: 57b6966c50cbf3cdf081d87894dee628be7ff41e
# FORGE-CANARY-SLOT-3: 17fb9a7c79d3885b050315009fd9acdb1e9ad96d
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/agent"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/service"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
cp "$ORACLE_DIR/src/service/mod.rs" "$WORKSPACE/src/service/mod.rs"
cp "$ORACLE_DIR/src/service/error.rs" "$WORKSPACE/src/service/error.rs"
cp "$ORACLE_DIR/src/service/store.rs" "$WORKSPACE/src/service/store.rs"
cp "$ORACLE_DIR/src/service/router.rs" "$WORKSPACE/src/service/router.rs"
rm -rf "$WORKSPACE/src/agent"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/cedarsvc "$@"' > "$WORKSPACE/run_cedarsvc.sh"
chmod 755 "$WORKSPACE/run_cedarsvc.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
