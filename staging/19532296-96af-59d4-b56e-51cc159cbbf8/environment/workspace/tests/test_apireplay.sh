#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/apireplay.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Express tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/apireplay.sh "$@" 2>/dev/null)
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

STDIN='{"method":"POST","path":"/v1/users","body":{"name":"a","email":"a@x.io","password":"abcdefgh"}}
{"method":"GET","path":"/v1/users"}'
check create-then-list 0 '201 {"id":1,"name":"a","email":"a@x.io","role":"user"}
200 {"results":[{"id":1,"name":"a","email":"a@x.io","role":"user"}],"page":1,"limit":10,"totalPages":1,"totalResults":1}
persisted=1' replay

STDIN='{"method":"POST","path":"/v1/users","body":{"email":"bad"}}'
check joi-join 0 '400 {"code":400,"message":"\"name\" is required, \"email\" must be a valid email, \"password\" is required"}
persisted=0' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'persisted=0' replay

STDIN='{"method":"GET","path":"/v1/users"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
