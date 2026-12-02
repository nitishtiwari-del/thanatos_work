#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 2fb8dc4541303a7dda8031dcce7797ba4a7065da
# FORGE-CANARY-SLOT-1: 949cbf8c13414ccf6a3f36df259f6096b29839dd
# FORGE-CANARY-SLOT-2: 51a341b8ba5d6aec96cf8b878f471ee4f56db97d
# FORGE-CANARY-SLOT-3: 6d181b7d8a607f05c2c8d462c911ff2535a36ee9
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main/java"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/Cargo.toml" "$WORKSPACE/Cargo.toml"
cp "$ORACLE_DIR/src/aggregate.rs" "$WORKSPACE/src/aggregate.rs"
cp "$ORACLE_DIR/src/json.rs" "$WORKSPACE/src/json.rs"
cp "$ORACLE_DIR/src/main.rs" "$WORKSPACE/src/main.rs"
rm -rf "$WORKSPACE/src/main/java" "$WORKSPACE/pom.xml" "$WORKSPACE/classes"
printf '%s\n' '#!/bin/sh' 'exec /workspace/target/release/gsonkit "$@"' > "$WORKSPACE/run_gsonkit.sh"
chmod 755 "$WORKSPACE/run_gsonkit.sh"
cd "$WORKSPACE" && cargo build --release --manifest-path /workspace/Cargo.toml
