#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 32ae3f8af573807be0029e2cd4b8fe308f282f3c
# FORGE-CANARY-SLOT-1: ed496eaa341a50a5121e8932a646f8ffbe219ff9
# FORGE-CANARY-SLOT-2: f7d70e3a173401846f76fca1dc3e353618e50721
# FORGE-CANARY-SLOT-3: 63a67ec405e690c82afc22871d7db51854b14da3
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/internal/router"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/serve" "$WORKSPACE/internal/metricstore" "$WORKSPACE/cmd/muxroute"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/serve/route.go" "$WORKSPACE/internal/serve/route.go"
cp "$ORACLE_DIR/internal/metricstore/store.go" "$WORKSPACE/internal/metricstore/store.go"
cp "$ORACLE_DIR/cmd/muxroute/main.go" "$WORKSPACE/cmd/muxroute/main.go"
rm -rf "$WORKSPACE/internal/router" "$WORKSPACE/internal/metric"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/muxroute "$@"' > "$WORKSPACE/run_muxroute.sh"
chmod 755 "$WORKSPACE/run_muxroute.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/muxroute ./cmd/muxroute
