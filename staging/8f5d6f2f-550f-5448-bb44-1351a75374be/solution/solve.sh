#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: c79464842c3c825f60350ade544db9ab3a0e27ef
# FORGE-CANARY-SLOT-1: e215dfbd054c3281b7c0bde3d0599a24b1dc6815
# FORGE-CANARY-SLOT-2: 3864e7ab2e13c2f7a314d306742ba9beaeea4128
# FORGE-CANARY-SLOT-3: af6c13b6046222bc3457157d7a667c3d00f9a3f2
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/internal/ginapi"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/echoapi" "$WORKSPACE/cmd/realworld"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/echoapi/router.go" "$WORKSPACE/internal/echoapi/router.go"
cp "$ORACLE_DIR/cmd/realworld/main.go" "$WORKSPACE/cmd/realworld/main.go"
rm -rf "$WORKSPACE/internal/ginapi"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/realworld "$@"' > "$WORKSPACE/realworld.sh"
chmod 755 "$WORKSPACE/realworld.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/realworld ./cmd/realworld
