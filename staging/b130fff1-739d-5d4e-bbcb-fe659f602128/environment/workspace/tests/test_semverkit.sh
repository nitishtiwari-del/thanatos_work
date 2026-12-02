#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/semverkit.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Rust tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/semverkit.sh "$@" 2>/dev/null)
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

STDIN='1.0.0-pre.8
1.0.0-pre.12'
check numeric-pre -1 '-1' compare

STDIN='1.0.0+a
1.0.0+b'
check build-ignored 0 '0' compare

STDIN='1.2.3-alpha.1'
check pre-not-admitted 0 'false' match '>=1.2.3'

STDIN='not a version'
check malformed 3 '' parse

STDIN=''
check empty 0 '' parse

STDIN='1.0.0'
check unknown-flag 2 '' --bogus parse

exit $FAILED
