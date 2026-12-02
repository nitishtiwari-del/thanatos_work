#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_tschain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the source compiler-chain tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_tschain.sh "$@" 2>/dev/null)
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

STDIN='{"field":"a","hasInitializer":false,"scale":0.35,"constraints":[{"name":"isString","priority":1},{"name":"isDefined","priority":1}]}'
check terminal-define-and-scale 0 'a {"defined":true,"scale":0.3,"messages":["isString","isDefined"]}
overrides={}' replay

STDIN='{"field":"a","hasInitializer":true,"scale":1.0,"constraints":[],"over":{"g":"x"}}'
check override-stamped-49 0 'a {"defined":true,"scale":1.0,"messages":[]}
overrides={"g":"4.9"}' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'overrides={}' replay

STDIN='{"field":"a","hasInitializer":true,"scale":1.0,"constraints":[]}'
check out-of-order 5 '' replay --apply 5.4 --apply 4.9

STDIN='{"field":"a","hasInitializer":true,"scale":1.0,"constraints":[]}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
