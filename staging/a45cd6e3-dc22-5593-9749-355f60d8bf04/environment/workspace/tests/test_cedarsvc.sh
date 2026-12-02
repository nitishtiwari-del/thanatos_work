#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_cedarsvc.sh,
# never through a declared source marker, so it keeps meaning after the
# migration swaps Rocket for axum under the same entrypoint.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_cedarsvc.sh "$@" 2>/dev/null)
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

# A create of a new id lands the write; the response reports the post-create count.
STDIN='{"method":"POST","path":"/policies","body":{"id":"p1"}}'
check create-new 0 '[{"status":200,"body":"{\"id\":\"p1\",\"stored\":1}"}]' replay

# A duplicate create returns 409 and the store count does not move.
STDIN='{"method":"POST","path":"/policies","body":{"id":"p1"}}
{"method":"POST","path":"/policies","body":{"id":"p1"}}'
check create-dup 0 '[{"status":200,"body":"{\"id\":\"p1\",\"stored\":1}"},{"status":409,"body":"{\"reason\":\"The requested resource already exists\",\"description\":\"policy with the given id(p1) already exists\",\"code\":409}"}]' replay

# A method mismatch on a GET-only path is 404, not 405.
STDIN='{"method":"PUT","path":"/policies/p1"}'
check method-mismatch 0 '[{"status":404,"body":"{\"reason\":\"The requested resource was not found\",\"description\":\"The requested resource /policies/p1 was not found\",\"code\":404}"}]' replay

STDIN='{"method":"POST","path":"/policies"}'
check empty-body 0 '[{"status":400,"body":"{\"reason\":\"The request content is not valid\",\"description\":\"The request could not be understood by the server due to malformed syntax.\",\"code\":400}"}]' replay

STDIN=''
check empty-log 0 '[]' replay

STDIN='{"method":"POST","path":"/policies","body":{"id":"p1"}}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
