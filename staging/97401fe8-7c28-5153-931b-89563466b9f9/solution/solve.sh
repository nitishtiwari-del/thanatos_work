#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: a77c556634e06b6f9caba8dc4a12bf9d0c943c50
# FORGE-CANARY-SLOT-1: e2657fa8e4d0a101fb992ef40ec3428b8da06031
# FORGE-CANARY-SLOT-2: 4a6662ce9746b88337618bbec92eebd736e59c02
# FORGE-CANARY-SLOT-3: 2cb06bfef3d07ed32e3c6da1093af20107513430
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main/java/numfmt/Links.java"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/main/java/numfmt"
cp "$ORACLE_DIR/pom.xml" "$WORKSPACE/pom.xml"
cp "$ORACLE_DIR/src/main/java/numfmt/Chain.java" "$WORKSPACE/src/main/java/numfmt/Chain.java"
cp "$ORACLE_DIR/src/main/java/numfmt/Json.java" "$WORKSPACE/src/main/java/numfmt/Json.java"
cp "$ORACLE_DIR/src/main/java/numfmt/Cli.java" "$WORKSPACE/src/main/java/numfmt/Cli.java"
rm -rf "$WORKSPACE/src/main/java/numfmt/Links.java" "$WORKSPACE/src/main/java/numfmt/Replay.java"
printf '%s\n' '#!/bin/sh' 'exec java -jar /workspace/target/numfmt.jar "$@"' > "$WORKSPACE/numfmt.sh"
chmod 755 "$WORKSPACE/numfmt.sh"
cd "$WORKSPACE" && mvn -q -B -f /workspace/pom.xml -DskipTests package
