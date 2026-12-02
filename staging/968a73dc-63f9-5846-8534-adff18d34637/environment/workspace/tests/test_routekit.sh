#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_routekit.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Go tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_routekit.sh "$@" 2>/dev/null)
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

STDIN='/
/user/:name
/src/*filepath'
check named-param 0 '{"pattern":"/user/:name","params":[{"key":"name","value":"gordon"}],"redirect":false}' match /user/gordon
check catch-all 0 '{"pattern":"/src/*filepath","params":[{"key":"filepath","value":"a/b.go"}],"redirect":false}' match /src/a/b.go
check routes-order 0 '["/","/user/:name","/src/*filepath"]' routes

STDIN='/a
/a'
check conflict 3 '' routes

STDIN=''
check empty-routes 0 '[]' routes

STDIN='/
/x'
check no-match 0 'null' match /nope

exit $FAILED
