#!/bin/sh
# Stable front door. The migration must keep this path and this contract. The
# source stack builds and runs the tool as an executable jar; the migration
# re-points this entrypoint at the terminal-link artifact.
set -eu
cd /workspace
exec java -jar /workspace/target/numfmt.jar "$@"
