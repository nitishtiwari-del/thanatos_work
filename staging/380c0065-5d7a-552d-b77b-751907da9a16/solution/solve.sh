#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 96db5206ad4aa2515b6ecf2977433cf9173d0e60
# FORGE-CANARY-SLOT-1: 72bb91960135806da8cdc6ec7e14546f8cc6c6ac
# FORGE-CANARY-SLOT-2: 05d71a219d7ac9a1706fa88d9325ac1bb330d0e0
# FORGE-CANARY-SLOT-3: 257003d6240b8ffb7c5da46a908269af80938408
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/pgchain/links.py"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/pgchain"
cp "$ORACLE_DIR/pyproject.toml" "$WORKSPACE/pyproject.toml"
cp "$ORACLE_DIR/pgchain/__init__.py" "$WORKSPACE/pgchain/__init__.py"
cp "$ORACLE_DIR/pgchain/chain.py" "$WORKSPACE/pgchain/chain.py"
cp "$ORACLE_DIR/pgchain/cli.py" "$WORKSPACE/pgchain/cli.py"
rm -rf "$WORKSPACE/pgchain/links.py" "$WORKSPACE/pgchain/replay.py" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m pgchain.cli "$@"' > "$WORKSPACE/run_pgchain.sh"
chmod 755 "$WORKSPACE/run_pgchain.sh"
cd "$WORKSPACE" && python3 -m pip wheel --no-deps --no-build-isolation --wheel-dir /workspace/dist /workspace
