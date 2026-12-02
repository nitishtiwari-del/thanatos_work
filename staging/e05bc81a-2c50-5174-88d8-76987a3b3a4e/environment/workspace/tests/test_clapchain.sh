#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/clapchain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Rust 1.56.1/edition-2021 source tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/clapchain.sh "$@" 2>/dev/null)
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

STDIN='{"weights":[1,2,3],"numer":1.0,"denom":4.0,"value":"abc","bad_escapes":1}'
check terminal-compose 0 'sum=6 iter=owned ratio=0.2 overflow=none width=4
ledger=1.56.1:rp|1.65:rv|1.75:rv|1.85:ov' replay

STDIN='not json'
check malformed 2 '' replay

STDIN=''
check empty 0 'ledger=none' replay

STDIN='{"weights":[1]}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
