#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: dfa435dbc2b71a20f50cd9b4c9ca8acc1a101ba4
# FORGE-CANARY-SLOT-1: 065aea51c8ab9d8057c9468d11e7819c2a8cdee8
# FORGE-CANARY-SLOT-2: 42d370aa325a6f9e02a50eb65885cd0f5512500b
# FORGE-CANARY-SLOT-3: 9433a998cb22aac72daa175aad52b764c778c2c8
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/internal/chain"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/fold" "$WORKSPACE/cmd/gochain"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/fold/fold.go" "$WORKSPACE/internal/fold/fold.go"
cp "$ORACLE_DIR/cmd/gochain/main.go" "$WORKSPACE/cmd/gochain/main.go"
rm -rf "$WORKSPACE/internal/chain"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/gochain "$@"' > "$WORKSPACE/run_gochain.sh"
chmod 755 "$WORKSPACE/run_gochain.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/gochain ./cmd/gochain
