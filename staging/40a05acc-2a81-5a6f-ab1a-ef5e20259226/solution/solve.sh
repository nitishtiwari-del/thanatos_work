#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 8ff745b4bad039d2d77062230ba236a8d8dbf45c
# FORGE-CANARY-SLOT-1: c36c00a4c4c5e7f3e22a61d7143766732e23681d
# FORGE-CANARY-SLOT-2: 0d7fb3302e4b839d3e449877a592a0e7577d3e98
# FORGE-CANARY-SLOT-3: 465d6b99cb47eb0c78c5ec9c3a99956f61041f9c
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/pom.xml"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/main/java/realworld"
cp "$ORACLE_DIR/build.gradle" "$WORKSPACE/build.gradle"
cp "$ORACLE_DIR/src/main/java/realworld/Validation.java" "$WORKSPACE/src/main/java/realworld/Validation.java"
cp "$ORACLE_DIR/src/main/java/realworld/Store.java" "$WORKSPACE/src/main/java/realworld/Store.java"
cp "$ORACLE_DIR/src/main/java/realworld/View.java" "$WORKSPACE/src/main/java/realworld/View.java"
cp "$ORACLE_DIR/src/main/java/realworld/Json.java" "$WORKSPACE/src/main/java/realworld/Json.java"
cp "$ORACLE_DIR/src/main/java/realworld/Cli.java" "$WORKSPACE/src/main/java/realworld/Cli.java"
rm -rf "$WORKSPACE/pom.xml"
mkdir -p "$WORKSPACE/classes"
javac -d "$WORKSPACE/classes" "$WORKSPACE/src/main/java/realworld/Validation.java" "$WORKSPACE/src/main/java/realworld/Store.java" "$WORKSPACE/src/main/java/realworld/View.java" "$WORKSPACE/src/main/java/realworld/Json.java" "$WORKSPACE/src/main/java/realworld/Cli.java"
mkdir -p "$WORKSPACE/target"
jar --create --file "$WORKSPACE/target/apireplay.jar" --main-class realworld.Cli -C "$WORKSPACE/classes" .
printf '%s\n' '#!/bin/sh' 'exec java -jar /workspace/target/apireplay.jar "$@"' > "$WORKSPACE/apireplay.sh"
chmod 755 "$WORKSPACE/apireplay.sh"
