#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# Bytecode write-out is suppressed for parity with the other stacks; the JVM
# writes no .class into the graded tree because the compiled classes live under
# /workspace/classes, which the migration removes with the rest of the Java tree.
set -eu
PYTHONDONTWRITEBYTECODE=1
export PYTHONDONTWRITEBYTECODE
cd /workspace
exec java -cp /workspace/classes domstat.Cli "$@"
