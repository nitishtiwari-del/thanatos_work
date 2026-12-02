#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_bufkit.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Rust tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_bufkit.sh "$@" 2>/dev/null)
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

STDIN='{"label":"head","offset":3,"content":"ab","ts":"2026-01-01"}
{"label":"tail","offset":40,"content":"xyz","ts":"2026-01-02"}'
check order-preserved 0 '{"head":{"count":1,"bucket":0,"mean":2,"lanes":[3]},"tail":{"count":1,"bucket":4,"mean":3,"lanes":[4]}}' summarise

STDIN='not json'
check malformed 3 '' summarise

STDIN=''
check empty 0 '{}' summarise

STDIN='{"label":"head","offset":1,"content":"a","ts":"x"}'
check unknown-flag 2 '' --bogus summarise

exit $FAILED
