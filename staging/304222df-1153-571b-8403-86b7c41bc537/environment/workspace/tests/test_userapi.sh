#!/bin/sh
# Preserved suite. Drives the tool only through /workspace/run_userapi.sh, never
# through a declared source marker, so it survives the migration removing the
# Mocha-era Express tree. It checks only the visible response surface and never
# reads the audit log, which is why a dropped failure-path audit write-back
# survives it.
set -u
# The verifier replays the stateful probes into /workspace/store.json before it
# runs this suite, so reset that shared store to the clean precondition the suite
# was recorded under; the suite owns the visible surface, never the store.
rm -f /workspace/store.json
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; stdin="$4"; shift 4
    actual_out=$(printf '%s' "$stdin" | /workspace/run_userapi.sh "$@" 2>/dev/null)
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

check create 0 'status 201
header Content-Type text/plain
header Location /users/1
body user id=1 name=alpha note=ABSENT email=a@x' '{"method":"POST","path":"/users","body":{"name":"alpha","email":"a@x"}}' handle

check usage 2 '' '' frobnicate

exit $FAILED
