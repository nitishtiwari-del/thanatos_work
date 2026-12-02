#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 47dcb7759e66f090c51b795aee2940447c10b937
# FORGE-CANARY-SLOT-1: f95f6a645092120d17230311be7a306593a6638b
# FORGE-CANARY-SLOT-2: 449691f7de89ddadb711bc9981d0afc654755f8d
# FORGE-CANARY-SLOT-3: b43a9ad561d3c6fe538f62d9a55705655ea99dc2
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/procstat"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/internal/stats" "$WORKSPACE/cmd/procstat"
cp "$ORACLE_DIR/go.mod" "$WORKSPACE/go.mod"
cp "$ORACLE_DIR/internal/stats/stats.go" "$WORKSPACE/internal/stats/stats.go"
cp "$ORACLE_DIR/cmd/procstat/main.go" "$WORKSPACE/cmd/procstat/main.go"
rm -rf "$WORKSPACE/procstat" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'exec /workspace/bin/procstat "$@"' > "$WORKSPACE/run_procstat.sh"
chmod 755 "$WORKSPACE/run_procstat.sh"
cd "$WORKSPACE" && go build -C /workspace ./... && go build -o /workspace/bin/procstat ./cmd/procstat
