#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_jsonchain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the source edition-chain tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_jsonchain.sh "$@" 2>/dev/null)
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

STDIN='{"key":"a","elems":2,"arity":3,"weight":4}'
check terminal-fold 0 'a {"owned":6,"render":"never"}
drops=6
fold=16
total=4' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'drops=0
fold=0
total=0' replay

STDIN='{"key":"a","elems":1}'
check out-of-order 5 '' replay --apply 1.75 --apply 1.56

STDIN='{"key":"a","elems":1}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
