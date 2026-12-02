#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/pinolog.sh, never
# through a declared source marker, so it keeps meaning after the migration
# removes the JavaScript tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/pinolog.sh "$@" 2>/dev/null)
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

STDIN='{"level":"info","msg":"up","elapsed":2.0}'
check whole-float 0 '{"level":30,"msg":"up","msglen":2,"elapsed":2}' emit

STDIN='{"level":"warn","msg":"hi"}'
check bind-order 0 '{"level":40,"svc":"api","region":"eu","msg":"hi","msglen":2,"elapsed":0}' --bind svc=api --bind region=eu emit

STDIN='not json'
check malformed 3 '' emit

STDIN=''
check empty 0 '' emit

STDIN='{"level":"info","msg":"x"}'
check unknown-flag 2 '' --bogus emit

exit $FAILED
