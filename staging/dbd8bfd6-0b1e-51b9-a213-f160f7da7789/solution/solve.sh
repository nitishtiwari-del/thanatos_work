#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 9466f985124236c72b253505d384fc738d23173a
# FORGE-CANARY-SLOT-1: 72d47cd519723300dff818b77eca7128bebff2d0
# FORGE-CANARY-SLOT-2: d8a685862f46431eb09a9d6579b9b65bd66437c8
# FORGE-CANARY-SLOT-3: 42f7294bf3a599103da57c68a70358864003e443
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main/java/langlevelchain/Links.java"
rm -rf "$FORGE_ORACLE_WORKSPACE/classes"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/main/java/langlevelchain"
cp "$ORACLE_DIR/pom.xml" "$WORKSPACE/pom.xml"
cp "$ORACLE_DIR/src/main/java/langlevelchain/Chain.java" "$WORKSPACE/src/main/java/langlevelchain/Chain.java"
cp "$ORACLE_DIR/src/main/java/langlevelchain/Codec.java" "$WORKSPACE/src/main/java/langlevelchain/Codec.java"
cp "$ORACLE_DIR/src/main/java/langlevelchain/Cli.java" "$WORKSPACE/src/main/java/langlevelchain/Cli.java"
rm -rf "$WORKSPACE/src/main/java/langlevelchain/Links.java" "$WORKSPACE/src/main/java/langlevelchain/Replay.java" "$WORKSPACE/src/main/java/langlevelchain/Json.java"
rm -rf "$WORKSPACE/classes"
mkdir -p "$WORKSPACE/classes"
javac -d "$WORKSPACE/classes" "$WORKSPACE/src/main/java/langlevelchain/Chain.java" "$WORKSPACE/src/main/java/langlevelchain/Codec.java" "$WORKSPACE/src/main/java/langlevelchain/Cli.java"
mkdir -p "$WORKSPACE/target"
jar --create --file "$WORKSPACE/target/langlevelchain.jar" --main-class langlevelchain.Cli -C "$WORKSPACE/classes" .
printf '%s\n' '#!/bin/sh' 'exec java -jar /workspace/target/langlevelchain.jar "$@"' > "$WORKSPACE/langlevelchain.sh"
chmod 755 "$WORKSPACE/langlevelchain.sh"
