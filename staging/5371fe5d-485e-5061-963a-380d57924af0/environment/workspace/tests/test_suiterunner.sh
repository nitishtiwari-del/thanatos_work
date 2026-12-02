#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/suiterunner.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the JUnit 4 tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/suiterunner.sh "$@" 2>/dev/null)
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

STDIN='{"name":"only","action":"assume-skip"}'
check assume-counts-as-pass 0 'only PASS
summary passed=1 failed=0 aborted=1 ignored=0' run

STDIN='{"name":"only","action":"fail-eq"}'
check fail-message-shape 1 'only FAIL values must match expected:<3> but was:<4>
summary passed=0 failed=1 aborted=0 ignored=0' run

STDIN='not json'
check malformed 3 '' run

STDIN=''
check empty 0 'summary passed=0 failed=0 aborted=0 ignored=0' run

STDIN='{"name":"x","action":"pass"}'
check unknown-flag 2 '' --bogus run

exit $FAILED
