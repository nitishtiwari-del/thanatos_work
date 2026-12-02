#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_gsonkit.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Java tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_gsonkit.sh "$@" 2>/dev/null)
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

STDIN='{"key":"a","weight":3,"score":1.25,"ts":"2026-01-01","note":"x"}
{"key":"b","weight":40,"score":2.35,"ts":"2026-01-02","note":"y"}'
check order-preserved 0 '{"a":{"count":1,"bucket":0,"mean":1.2,"lanes":[3],"note":"set"},"b":{"count":1,"bucket":4,"mean":2.4,"lanes":[4],"note":"set"}}' serialise

STDIN='not json'
check malformed 3 '' serialise

STDIN=''
check empty 0 '{}' serialise

STDIN='{"key":"a","weight":1,"score":1,"ts":"x","note":"x"}'
check unknown-flag 2 '' --bogus serialise

exit $FAILED
