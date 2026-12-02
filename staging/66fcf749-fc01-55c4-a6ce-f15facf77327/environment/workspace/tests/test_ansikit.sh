#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_ansikit.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the JavaScript tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(/workspace/run_ansikit.sh "$@" 2>/dev/null)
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

check style-compose 0 '{"output":"\033[1m\033[31mhi\033[0m"}' style bold,red hi
check ansi256-grey 0 '233' ansi256 15 15 15
check unknown-style 3 '' style bold,plaid hi
check usage 2 '' --nope style bold

exit $FAILED
