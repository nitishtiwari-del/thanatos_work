#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 925c47b6bfebf2854bda0edc131a78106982601f
# FORGE-CANARY-SLOT-1: 7bff36f589b674216cb5dfc01ff3e771b810098a
# FORGE-CANARY-SLOT-2: e1fa9789bbb73d72c53b9ea89ba01e3d54609eac
# FORGE-CANARY-SLOT-3: 469c3b957f82ee09f862304788d9368cf2b2bab7
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/dotplan"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/Cargo.lock" "$WORKSPACE/Cargo.lock"
cp "$ORACLE_DIR/src/json.rs" "$WORKSPACE/src/json.rs"
cp "$ORACLE_DIR/src/directives.rs" "$WORKSPACE/src/directives.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/dotplan" "$WORKSPACE/setup.py" "$WORKSPACE/requirements.txt"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/dotplan "$@"' > "$WORKSPACE/run_dotplan.sh"
chmod 755 "$WORKSPACE/run_dotplan.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
