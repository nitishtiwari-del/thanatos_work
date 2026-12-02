#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/numfmt.sh, never
# through a declared source marker, so it keeps meaning after the migration
# removes the source language-level-chain tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/numfmt.sh "$@" 2>/dev/null)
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

STDIN='{"key":"a","digits":"42","weight":3}'
check terminal-render 0 'a {"value":42,"lane":3}
overrides={}
fold=108' format

STDIN=''
check empty 0 'overrides={}
fold=1' format

STDIN='not json'
check malformed 3 '' format

STDIN='{"key":"a","digits":"1","weight":1}'
check out-of-order 5 '' format --apply 11 --apply 8

STDIN='{"key":"a","digits":"1","weight":1}'
check unknown-flag 2 '' --bogus format

exit $FAILED
