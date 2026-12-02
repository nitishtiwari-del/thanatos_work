#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 7aebe830a2e2b3d79e1cec9e0eb9ac58e2d3f155
# FORGE-CANARY-SLOT-1: afca31592d1eb9434a757601ce318c41abe26dce
# FORGE-CANARY-SLOT-2: 5603e7c57adb3b851a6a9d4ddc367925cb7adc44
# FORGE-CANARY-SLOT-3: 7ded99cfa1e8a665355d8e458f9414488bbc8744
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main/java/domstat/Stats.java"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/stats" "$WORKSPACE/cmd/domstat"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/stats/stats.go" "$WORKSPACE/internal/stats/stats.go"
cp "$ORACLE_DIR/cmd/domstat/main.go" "$WORKSPACE/cmd/domstat/main.go"
rm -rf "$WORKSPACE/src/main/java/domstat/Stats.java" "$WORKSPACE/src/main/java/domstat/Record.java" "$WORKSPACE/src/main/java/domstat/Json.java" "$WORKSPACE/src/main/java/domstat/Cli.java" "$WORKSPACE/pom.xml"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/domstat "$@"' > "$WORKSPACE/domstat.sh"
chmod 755 "$WORKSPACE/domstat.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/domstat ./cmd/domstat
