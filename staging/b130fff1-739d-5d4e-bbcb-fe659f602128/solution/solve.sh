#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 3528ef3768d3aed8d37a05356345f18be64ced02
# FORGE-CANARY-SLOT-1: e1b18c44f252d29123c8efc8dae078c2ab132342
# FORGE-CANARY-SLOT-2: a63c27a1bfada3a46beee80c1425eb2865839f28
# FORGE-CANARY-SLOT-3: ba578f7fec5d5bce074fa179e220c83fbd22058f
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main.rs"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
cp "$ORACLE_DIR/tsconfig.json" "$WORKSPACE/tsconfig.json"
cp "$ORACLE_DIR/src/node.d.ts" "$WORKSPACE/src/node.d.ts"
cp "$ORACLE_DIR/src/identifier.ts" "$WORKSPACE/src/identifier.ts"
cp "$ORACLE_DIR/src/version.ts" "$WORKSPACE/src/version.ts"
cp "$ORACLE_DIR/src/req.ts" "$WORKSPACE/src/req.ts"
cp "$ORACLE_DIR/src/main.ts" "$WORKSPACE/src/main.ts"
rm -rf "$WORKSPACE/src/main.rs" "$WORKSPACE/src/version.rs" "$WORKSPACE/src/req.rs" "$WORKSPACE/src/identifier.rs" "$WORKSPACE/Cargo.toml" "$WORKSPACE/Cargo.lock"
printf '%s\n' '#!/bin/sh' 'exec node /workspace/dist/main.js "$@"' > "$WORKSPACE/semverkit.sh"
chmod 755 "$WORKSPACE/semverkit.sh"
cd "$WORKSPACE" && npm --prefix /workspace run build
