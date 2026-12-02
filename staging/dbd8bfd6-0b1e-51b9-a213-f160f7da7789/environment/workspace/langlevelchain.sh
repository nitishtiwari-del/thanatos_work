#!/bin/sh
# Stable front door. The migration must keep this path and this contract.
# PYTHONDONTWRITEBYTECODE is irrelevant to a JVM but is exported for parity with
# the other stacks; the JVM writes no .class into the graded tree because the
# compiled classes live under /workspace/classes, which the migration removes
# with the rest of the source language-level tree.
set -eu
PYTHONDONTWRITEBYTECODE=1
export PYTHONDONTWRITEBYTECODE
cd /workspace
exec java -cp /workspace/classes langlevelchain.Cli "$@"
