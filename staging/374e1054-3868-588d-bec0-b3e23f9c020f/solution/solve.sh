#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 0f7c6a96c4c795ba147a2b1d976171ba8732e83c
# FORGE-CANARY-SLOT-1: edf6717670e9376d5fe94654e1a8ba0aecd456cd
# FORGE-CANARY-SLOT-2: 7c70677c366d9d2f4d2aced2b1cf0256fb4786de
# FORGE-CANARY-SLOT-3: eaf1cbcba3fd50f327030fe3c0b2ea966a466d38
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/chain.js"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
cp "$ORACLE_DIR/tsconfig.json" "$WORKSPACE/tsconfig.json"
cp "$ORACLE_DIR/src/node.d.ts" "$WORKSPACE/src/node.d.ts"
cp "$ORACLE_DIR/src/chain.ts" "$WORKSPACE/src/chain.ts"
cp "$ORACLE_DIR/src/resolve.ts" "$WORKSPACE/src/resolve.ts"
cp "$ORACLE_DIR/src/headers.ts" "$WORKSPACE/src/headers.ts"
cp "$ORACLE_DIR/src/retry.ts" "$WORKSPACE/src/retry.ts"
cp "$ORACLE_DIR/src/app.ts" "$WORKSPACE/src/app.ts"
cp "$ORACLE_DIR/src/main.ts" "$WORKSPACE/src/main.ts"
rm -rf "$WORKSPACE/src/chain.js" "$WORKSPACE/src/resolve.js" "$WORKSPACE/src/headers.js" "$WORKSPACE/src/retry.js" "$WORKSPACE/bin"
printf '%s\n' '#!/bin/sh' 'exec node /workspace/dist/main.js "$@"' > "$WORKSPACE/gotchain.sh"
chmod 755 "$WORKSPACE/gotchain.sh"
cd "$WORKSPACE" && npm --prefix /workspace run build
