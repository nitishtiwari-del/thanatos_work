#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# The source leg compiles the Java sources into /workspace/classes once and
# then runs the CLI through the JDK launcher. The migration re-points this same
# path at the built Rust binary.
set -eu
cd /workspace
if [ ! -f /workspace/classes/gsonkit/Cli.class ]; then
    mkdir -p /workspace/classes
    javac -d /workspace/classes \
        src/main/java/gsonkit/Aggregate.java \
        src/main/java/gsonkit/Json.java \
        src/main/java/gsonkit/Cli.java
fi
exec java -cp /workspace/classes gsonkit.Cli "$@"
