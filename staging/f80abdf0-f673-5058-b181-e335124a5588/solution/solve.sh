#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 7abe60fdab3a3338963a687384d9d36c4acbc98b
# FORGE-CANARY-SLOT-1: 76205b074c8adc3d0be923d278da58ccca0901a3
# FORGE-CANARY-SLOT-2: b606167cb207af48007f7d6a18eb734e54d62cd0
# FORGE-CANARY-SLOT-3: a7dc1d2a1db1485ca40847a23dee772005cf9655
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/go.mod"
rm -rf "$FORGE_ORACLE_WORKSPACE/cmd"
rm -rf "$FORGE_ORACLE_WORKSPACE/cmdtree/__pycache__"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/cmdtree"
for relpath in pyproject.toml cmdtree/__init__.py cmdtree/tree.py \
    cmdtree/cli.py cmdtree/__main__.py; do
  cp "$ORACLE_DIR/$relpath" "$WORKSPACE/$relpath"
done
rm -rf "$WORKSPACE/go.mod" "$WORKSPACE/go.sum" \
  "$WORKSPACE/cmd/cmdtree/main.go" "$WORKSPACE/internal/command/tree.go"
rm -rf "$WORKSPACE/cmd" "$WORKSPACE/internal" "$WORKSPACE/bin"
rm -rf "$WORKSPACE/cmdtree/__pycache__"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' \
  'PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m cmdtree "$@"' \
  > "$WORKSPACE/run_cmdtree.sh"
chmod 755 "$WORKSPACE/run_cmdtree.sh"
cd "$WORKSPACE" && PYTHONDONTWRITEBYTECODE=1 python3 -m compileall cmdtree >/dev/null
cd "$WORKSPACE" && python3 -m pip wheel --no-deps --no-build-isolation --wheel-dir /workspace/dist /workspace
