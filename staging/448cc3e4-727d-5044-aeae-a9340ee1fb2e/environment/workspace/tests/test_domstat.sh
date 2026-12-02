#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/domstat.sh, never
# through a declared source marker, so it keeps meaning after the migration
# removes the Java tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/domstat.sh "$@" 2>/dev/null)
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

STDIN='{"tag":"div","text":"ab","order_seed":3,"ts":"2026-01-01"}
{"tag":"span","text":"x","order_seed":40,"ts":"2026-01-02"}'
check order-preserved 0 '{"div":{"count":1,"width":2,"mean":2.0,"colours":[6]},"span":{"count":1,"width":1,"mean":1.0,"colours":[1]}}' summarise

STDIN='not json'
check malformed 3 '' summarise

STDIN=''
check empty 0 '{}' summarise

STDIN='{"tag":"div","text":"x","order_seed":1,"ts":"x"}'
check unknown-flag 2 '' --bogus summarise

exit $FAILED
