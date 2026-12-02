#!/bin/sh
# Preserved suite. Drives the tool only through /workspace/run_cmdtree.sh, never
# a declared source marker, so it survives the migration that removes the Go
# tree. It checks only the visible surface through the entrypoint.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(/workspace/run_cmdtree.sh "$@" 2>/dev/null)
    actual_exit=$?
    if [ "$actual_exit" != "$expected_exit" ]; then
        echo "FAIL $name: exit $actual_exit want $expected_exit"
        FAILED=1
    elif [ "$actual_out" != "$expected_out" ]; then
        echo "FAIL $name: out [$actual_out] want [$expected_out]"
        FAILED=1
    else
        echo "PASS $name"
    fi
}

check list-order 0 '["serve","auth","db","version"]' list

check unknown 3 '' resolve nope

exit $FAILED
