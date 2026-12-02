#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 08cb4274e374bdb2165b31752c55d308f5471dea
# FORGE-CANARY-SLOT-1: 382942bcdcf0a124d7897cd1ad0a77ecae14e2a7
# FORGE-CANARY-SLOT-2: 2cd1f2959cdd17bfb01ee07608202c07dbe57591
# FORGE-CANARY-SLOT-3: c39e1816b0a855c78aeb7ad70c98a23facd5ce05
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/jest_app"
cp "$ORACLE_DIR/jest_app/persistence.js" "$WORKSPACE/jest_app/persistence.js"
cp "$ORACLE_DIR/jest_app/routes.js" "$WORKSPACE/jest_app/routes.js"
cp "$ORACLE_DIR/jest_app/server.js" "$WORKSPACE/jest_app/server.js"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
rm -rf "$WORKSPACE/src"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'exec node /workspace/jest_app/server.js "$@"' > "$WORKSPACE/run_userapi.sh"
chmod 755 "$WORKSPACE/run_userapi.sh"
node --check "$WORKSPACE/jest_app/server.js"
cd "$WORKSPACE" && npm run build
