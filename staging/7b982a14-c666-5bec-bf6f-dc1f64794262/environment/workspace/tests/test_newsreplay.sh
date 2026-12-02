#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_newsreplay.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the actix source tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_newsreplay.sh "$@" 2>/dev/null)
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

STDIN='{"method":"POST","path":"/subscriptions","body":{"name":"ok","email":"a@b.c"}}'
check subscribe-commit 0 '200 
effect subs=1 tokens=1 queue=0 idem=0 flash=0 session=0' replay

STDIN='{"method":"POST","path":"/subscriptions","body":{"name":"ok","email":"a@b.c","email_ok":false}}'
check subscribe-rollback 0 '500 
effect subs=0 tokens=0 queue=0 idem=0 flash=0 session=0' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'effect subs=0 tokens=0 queue=0 idem=0 flash=0 session=0' replay

STDIN='{"method":"GET","path":"/health_check"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
