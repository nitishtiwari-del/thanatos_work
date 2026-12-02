#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 8f4126a1c855b6fabed24057e7e3c619fbfb75c4
# FORGE-CANARY-SLOT-1: 5921ba647df86134efc176ba8f09eda70aa37317
# FORGE-CANARY-SLOT-2: 69cbda8df941f9c44fdaed8175007c9acc7c6920
# FORGE-CANARY-SLOT-3: d683be9e0ae41754e073caff7a39779394f38f2b
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/agatechain/links.py"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/agatechain"
cp "$ORACLE_DIR/pyproject.toml" "$WORKSPACE/pyproject.toml"
cp "$ORACLE_DIR/agatechain/__init__.py" "$WORKSPACE/agatechain/__init__.py"
cp "$ORACLE_DIR/agatechain/chain.py" "$WORKSPACE/agatechain/chain.py"
cp "$ORACLE_DIR/agatechain/cli.py" "$WORKSPACE/agatechain/cli.py"
rm -rf "$WORKSPACE/agatechain/links.py" "$WORKSPACE/agatechain/fold.py" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'set -eu' 'cd /workspace' 'PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=/workspace exec python3 -m agatechain.cli "$@"' > "$WORKSPACE/run_agatechain.sh"
chmod 755 "$WORKSPACE/run_agatechain.sh"
cd "$WORKSPACE" && python3 -m pip wheel --no-deps --no-build-isolation --wheel-dir /workspace/dist /workspace
