#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: e8d3a5227906d324566df17a4d274c8a4a86f08f
# FORGE-CANARY-SLOT-1: ce437f0748605cbfc317cf22ca51b2342626a9b7
# FORGE-CANARY-SLOT-2: c777e573ff50f5edf81d7c6dd460392e60b6ee9f
# FORGE-CANARY-SLOT-3: ff87693959904873310eaedf9c46e55ac3ced7ba
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/links.ts"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
cp "$ORACLE_DIR/tsconfig.json" "$WORKSPACE/tsconfig.json"
cp "$ORACLE_DIR/src/node.d.ts" "$WORKSPACE/src/node.d.ts"
cp "$ORACLE_DIR/src/chain.ts" "$WORKSPACE/src/chain.ts"
cp "$ORACLE_DIR/src/main.ts" "$WORKSPACE/src/main.ts"
rm -rf "$WORKSPACE/src/links.ts" "$WORKSPACE/src/replay.ts"
printf '%s\n' '#!/bin/sh' 'exec node /workspace/dist/main.js "$@"' > "$WORKSPACE/run_tschain.sh"
chmod 755 "$WORKSPACE/run_tschain.sh"
cd "$WORKSPACE" && npm --prefix /workspace run build
