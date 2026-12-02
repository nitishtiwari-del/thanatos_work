#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 3687cc3dac4e1746f13da9013d071693ab68440b
# FORGE-CANARY-SLOT-1: 267205dea0c1ee5fc2fd3d6c44f560ac11779b61
# FORGE-CANARY-SLOT-2: e68670c71d33113aed6259f84405de33f80b82cc
# FORGE-CANARY-SLOT-3: ec2010414a35214ec80696fb92a6e1c60892efe3
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/apireplay/schemas.py"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/apireplay"
cp "$ORACLE_DIR/pyproject.toml" "$WORKSPACE/pyproject.toml"
cp "$ORACLE_DIR/apireplay/models.py" "$WORKSPACE/apireplay/models.py"
cp "$ORACLE_DIR/apireplay/guards.py" "$WORKSPACE/apireplay/guards.py"
cp "$ORACLE_DIR/apireplay/app.py" "$WORKSPACE/apireplay/app.py"
cp "$ORACLE_DIR/apireplay/cli.py" "$WORKSPACE/apireplay/cli.py"
rm -rf "$WORKSPACE/apireplay/schemas.py" "$WORKSPACE/apireplay/views.py" "$WORKSPACE/apireplay/auth.py" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m apireplay.cli "$@"' > "$WORKSPACE/run_apireplay.sh"
chmod 755 "$WORKSPACE/run_apireplay.sh"
cd "$WORKSPACE" && python3 -m pip wheel --no-deps --no-build-isolation --wheel-dir /workspace/dist /workspace
