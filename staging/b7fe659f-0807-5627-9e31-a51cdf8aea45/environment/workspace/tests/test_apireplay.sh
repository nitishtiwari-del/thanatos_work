#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_apireplay.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Django tree.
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

STDIN='{"method":"POST","path":"/items/","body":{"title":"a","amount":5,"tags":["x"]}}
{"method":"GET","path":"/items/"}'
check create-then-list 0 '201 {"id":1,"title":"a","amount":5,"tags":["x"]}
200 [{"id":1,"title":"a","amount":5,"tags":["x"]}]
persisted=1' replay

STDIN='{"method":"POST","path":"/items/","body":{"amount":-1}}'
check field-order 0 '400 {"title":["This field is required."],"amount":["Ensure this value is greater than or equal to 0."],"tags":["This field is required."]}
persisted=0' replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'persisted=0' replay

STDIN='{"method":"GET","path":"/items/"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
