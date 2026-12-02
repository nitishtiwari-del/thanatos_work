#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_pgchain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the source interpreter-chain tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_pgchain.sh "$@" 2>/dev/null)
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

STDIN='{"key":"a","digits":"42","stamp":"2022-01-01T00:00:00","weight":3}'
check terminal-render 0 'a {"value":42,"stamp":"2022-01-01T00:00:00+00:00"}
overrides={}
fold=3' replay

STDIN='{"key":"z","digits":"5","stamp":"2022-01-01T00:00:00Z"}'
check z-survives-to-terminal 0 'z {"value":5,"stamp":"2022-01-01T00:00:00+00:00"}
overrides={}
fold=1' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'overrides={}
fold=1' replay

STDIN='{"key":"a","digits":"1","stamp":"2022-01-01T00:00:00"}'
check out-of-order 5 '' replay --apply 3.10 --apply 3.8

STDIN='{"key":"a","digits":"1","stamp":"2022-01-01T00:00:00"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
