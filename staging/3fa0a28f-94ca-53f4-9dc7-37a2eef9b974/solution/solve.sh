#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: ac3cc764da0b635249eaff30dfc131f205297d54
# FORGE-CANARY-SLOT-1: 0b83b1697023468144a2ef018345349f4f169ee2
# FORGE-CANARY-SLOT-2: 39a247a3161b955c7106d2237a1a09c42cf4dab6
# FORGE-CANARY-SLOT-3: 466b2b7cef4bc0d239548bec83ea9cb08d799601
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/internal/links"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/chain" "$WORKSPACE/cmd/logchain"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/chain/chain.go" "$WORKSPACE/internal/chain/chain.go"
cp "$ORACLE_DIR/cmd/logchain/main.go" "$WORKSPACE/cmd/logchain/main.go"
rm -rf "$WORKSPACE/internal/links" "$WORKSPACE/internal/fold"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/logchain "$@"' > "$WORKSPACE/run_logchain.sh"
chmod 755 "$WORKSPACE/run_logchain.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/logchain ./cmd/logchain
