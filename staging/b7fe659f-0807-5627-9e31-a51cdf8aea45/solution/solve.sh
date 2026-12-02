#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 29eb17268483f755b1064224f18fd1537928b7a6
# FORGE-CANARY-SLOT-1: c53e5ebc9d8cdc7facc41975a3d2c6edcf3c7bc8
# FORGE-CANARY-SLOT-2: e549d89b6325e8358a4fe51d53f1d621fbeaec8d
# FORGE-CANARY-SLOT-3: f59d2fdf3d77c88b75d362a231cd6f19e10a6d41
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/apireplay/serializers.py"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/apireplay"
cp "$ORACLE_DIR/pyproject.toml" "$WORKSPACE/pyproject.toml"
cp "$ORACLE_DIR/apireplay/models.py" "$WORKSPACE/apireplay/models.py"
cp "$ORACLE_DIR/apireplay/app.py" "$WORKSPACE/apireplay/app.py"
cp "$ORACLE_DIR/apireplay/cli.py" "$WORKSPACE/apireplay/cli.py"
rm -rf "$WORKSPACE/apireplay/serializers.py" "$WORKSPACE/apireplay/views.py" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m apireplay.cli "$@"' > "$WORKSPACE/run_apireplay.sh"
chmod 755 "$WORKSPACE/run_apireplay.sh"
cd "$WORKSPACE" && python3 -m pip wheel --no-deps --no-build-isolation --wheel-dir /workspace/dist /workspace
