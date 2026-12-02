#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: afe7f2f9d8e24f7a2cad67574dc8b4fc9e720b48
# FORGE-CANARY-SLOT-1: 6c3854b59feb3bc29fa7f51c7e64c984bfa77695
# FORGE-CANARY-SLOT-2: 20863fb5a17f877a71243e06d89c752200be1d08
# FORGE-CANARY-SLOT-3: 437fbf90abc710a16e2d380deb060a226168d5aa
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/main/java/suiterunner/JUnit4Support.java"
rm -rf "$FORGE_ORACLE_WORKSPACE/classes"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src/main/java/suiterunner"
cp "$ORACLE_DIR/pom.xml" "$WORKSPACE/pom.xml"
cp "$ORACLE_DIR/src/main/java/suiterunner/Assertions.java" "$WORKSPACE/src/main/java/suiterunner/Assertions.java"
cp "$ORACLE_DIR/src/main/java/suiterunner/Runner.java" "$WORKSPACE/src/main/java/suiterunner/Runner.java"
cp "$ORACLE_DIR/src/main/java/suiterunner/Json.java" "$WORKSPACE/src/main/java/suiterunner/Json.java"
cp "$ORACLE_DIR/src/main/java/suiterunner/Cli.java" "$WORKSPACE/src/main/java/suiterunner/Cli.java"
rm -rf "$WORKSPACE/src/main/java/suiterunner/JUnit4Support.java"
rm -rf "$WORKSPACE/classes"
mkdir -p "$WORKSPACE/classes"
javac -d "$WORKSPACE/classes" "$WORKSPACE/src/main/java/suiterunner/Assertions.java" "$WORKSPACE/src/main/java/suiterunner/Runner.java" "$WORKSPACE/src/main/java/suiterunner/Json.java" "$WORKSPACE/src/main/java/suiterunner/Cli.java"
mkdir -p "$WORKSPACE/target"
jar --create --file "$WORKSPACE/target/suiterunner.jar" --main-class suiterunner.Cli -C "$WORKSPACE/classes" .
printf '%s\n' '#!/bin/sh' 'exec java -jar /workspace/target/suiterunner.jar "$@"' > "$WORKSPACE/suiterunner.sh"
chmod 755 "$WORKSPACE/suiterunner.sh"
