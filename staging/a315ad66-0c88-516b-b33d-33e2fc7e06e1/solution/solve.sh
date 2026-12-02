#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: faf72ed6ce33fc9d6c07724d98cf2022b3c1a182
# FORGE-CANARY-SLOT-1: 153081084b4fc8fb6e7c4cb2c6b7c2f827f164fb
# FORGE-CANARY-SLOT-2: 2d8e2da9bc3d41cf2ff563da3488d94b6e18557f
# FORGE-CANARY-SLOT-3: 415a7de6ee15296542ff0fda3afdc4ddd6f71b55
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/aggregate.rs"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/main/java/bufkit"
cp "$ORACLE_DIR/pom.xml" "$WORKSPACE/pom.xml"
cp "$ORACLE_DIR/src/main/java/bufkit/Aggregate.java" "$WORKSPACE/src/main/java/bufkit/Aggregate.java"
cp "$ORACLE_DIR/src/main/java/bufkit/Json.java" "$WORKSPACE/src/main/java/bufkit/Json.java"
cp "$ORACLE_DIR/src/main/java/bufkit/Cli.java" "$WORKSPACE/src/main/java/bufkit/Cli.java"
rm -rf "$WORKSPACE/src/aggregate.rs" "$WORKSPACE/src/json.rs" "$WORKSPACE/src/main.rs" "$WORKSPACE/Cargo.toml" "$WORKSPACE/Cargo.lock" "$WORKSPACE/target"
mkdir -p "$WORKSPACE/classes"
javac -d "$WORKSPACE/classes" "$WORKSPACE/src/main/java/bufkit/Aggregate.java" "$WORKSPACE/src/main/java/bufkit/Json.java" "$WORKSPACE/src/main/java/bufkit/Cli.java"
mkdir -p "$WORKSPACE/target"
jar --create --file "$WORKSPACE/target/bufkit.jar" --main-class bufkit.Cli -C "$WORKSPACE/classes" .
printf '%s\n' '#!/bin/sh' 'exec java -jar /workspace/target/bufkit.jar "$@"' > "$WORKSPACE/run_bufkit.sh"
chmod 755 "$WORKSPACE/run_bufkit.sh"
