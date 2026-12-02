#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_agatechain.sh,
# never through a declared source marker, so it keeps meaning after the migration
# removes the source interpreter-chain tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_agatechain.sh "$@" 2>/dev/null)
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

STDIN='{"value":3,"stamp":"2022-01-01T00:00:00","weight":4,"label":"b"}
{"value":4,"stamp":"2022-01-02T00:00:00","weight":5,"label":"a"}'
check banker-mean 0 'rows=2
mean=3.50
labels=["a","b"]
order=3.8
fold=40625' fold

STDIN='{"value":5,"stamp":"2022-10-26 08:57:57"}'
check space-survives-to-terminal 0 'rows=1
mean=5.00
labels=[]
order=3.12
fold=1' fold

STDIN='not json'
check malformed 3 '' fold

STDIN=''
check empty 0 'rows=0
mean=0
labels=[]
order=floor
fold=1' fold

STDIN='{"value":1,"stamp":"2022-01-01T00:00:00"}'
check out-of-order 5 '' fold --apply 3.10 --apply 3.8

STDIN='{"value":1,"stamp":"2022-01-01T00:00:00"}'
check unknown-flag 2 '' --bogus fold

exit $FAILED
