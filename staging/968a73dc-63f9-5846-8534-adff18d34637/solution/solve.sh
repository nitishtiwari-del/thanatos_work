#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: a8e61a7f37325669e54da9afc8ab83cae3a7ca78
# FORGE-CANARY-SLOT-1: 3a050a67dbc4d8bf78b3b6c9b28918d04b5d21cf
# FORGE-CANARY-SLOT-2: 0f633a3a43a0f81b532c029f56d55b7325024790
# FORGE-CANARY-SLOT-3: 20ae5f535f4e1644b5d4fa6a10dcac3d120ed177
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/go.mod"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/lib"
cp "$ORACLE_DIR/lib/routekit.js" "$WORKSPACE/lib/routekit.js"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
rm -rf "$WORKSPACE/go.mod" "$WORKSPACE/cmd" "$WORKSPACE/internal"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' \
  'exec node /workspace/dist/routekit.js "$@"' > "$WORKSPACE/run_routekit.sh"
chmod 755 "$WORKSPACE/run_routekit.sh"
cd "$WORKSPACE" && npm --prefix /workspace run build
