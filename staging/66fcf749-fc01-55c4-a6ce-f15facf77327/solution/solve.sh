#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 48f2ab696d847ff79d3c20c691293ae52a37ca58
# FORGE-CANARY-SLOT-1: 710fc4e50d47122c631466e44d115301e3ba88fd
# FORGE-CANARY-SLOT-2: 78de72f5f42ca153e42703ba759b069d2f1366c2
# FORGE-CANARY-SLOT-3: 22342bd8dae0bd4b65aa358301065ee2044f7690
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/package.json"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/styles" "$WORKSPACE/internal/render" "$WORKSPACE/cmd/ansikit"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/styles/styles.go" "$WORKSPACE/internal/styles/styles.go"
cp "$ORACLE_DIR/internal/render/render.go" "$WORKSPACE/internal/render/render.go"
cp "$ORACLE_DIR/cmd/ansikit/main.go" "$WORKSPACE/cmd/ansikit/main.go"
rm -rf "$WORKSPACE/package.json" "$WORKSPACE/bin/ansikit.js" "$WORKSPACE/lib/styles.js" "$WORKSPACE/lib/render.js"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/ansikit "$@"' > "$WORKSPACE/run_ansikit.sh"
chmod 755 "$WORKSPACE/run_ansikit.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/ansikit ./cmd/ansikit
