#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_apireplay.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Flask tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_apireplay.sh "$@" 2>/dev/null)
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

STDIN='{"method":"POST","path":"/tokens","headers":{"Authorization":"Basic ab"}}
{"method":"DELETE","path":"/tokens","headers":{"Authorization":"Bearer ab"}}'
check issue-then-revoke 0 '200 {"access_token":"ab"}
204
persisted users=0 posts=0 tokens=0' replay

STDIN='{"method":"POST","path":"/users","body":{"email":"x","username":"a"}}'
check field-order 0 '400 {"code":400,"message":"Validation Error","description":"The server found one or more errors in the information that you sent.","errors":{"json":{"username":["Length must be between 3 and 64."],"email":["Not a valid email address."],"password":["Missing data for required field."]}}}
persisted users=0 posts=0 tokens=0' replay

STDIN='{"method":"POST","path":"/posts","body":{"text":"hi"}}'
check token-challenge 0 '401 {"code":401,"message":"Unauthorized","description":"The server could not verify that you are authorized to access the URL requested. You either supplied the wrong credentials (e.g. a bad password), or your browser doesn'"'"'t understand how to supply the credentials required."}
persisted users=0 posts=0 tokens=0' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'persisted users=0 posts=0 tokens=0' replay

STDIN='{"method":"GET","path":"/health"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
