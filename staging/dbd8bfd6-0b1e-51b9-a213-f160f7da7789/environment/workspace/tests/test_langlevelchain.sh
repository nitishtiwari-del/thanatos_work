#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/langlevelchain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the source language-level tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/langlevelchain.sh "$@" 2>/dev/null)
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

STDIN='{"key":"a","value":"xy","banner":3,"weight":4}'
check terminal-render 0 'a {"defined":2,"banner":"***"}
overrides={}
fold=16' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'overrides={}
fold=0' replay

STDIN='{"key":"a","value":"x"}'
check out-of-order 5 '' replay --apply 17 --apply 11

STDIN='{"key":"a","value":"x"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
