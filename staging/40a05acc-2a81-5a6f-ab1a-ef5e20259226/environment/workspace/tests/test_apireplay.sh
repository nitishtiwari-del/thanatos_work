#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/apireplay.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Spring Boot 2 tree.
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

STDIN='{"method":"POST","path":"/articles","article":{"title":"Hello World","body":"b","taglist":["x"]}}
{"method":"GET","path":"/articles"}'
check create-then-list 0 '201 {"article":{"id":1,"slug":"hello-world","title":"Hello World","body":"b","taglist":["x"],"createdAt":"2025-01-01T00:00:00.000Z"}}
200 {"articles":[{"id":1,"slug":"hello-world","title":"Hello World","body":"b","taglist":["x"],"createdAt":"2025-01-01T00:00:00.000Z"}]}
persisted=1 rolledback=0' --token t replay

STDIN='{"method":"POST","path":"/articles","article":{"body":"b"}}'
check field-order 0 '422 {"errors":{"title":["can'"'"'t be blank"],"taglist":["can'"'"'t be blank"]}}
persisted=0 rolledback=0' --token t replay

STDIN='not json'
check malformed 3 '' replay

STDIN=''
check empty 0 'persisted=0 rolledback=0' replay

STDIN='{"method":"GET","path":"/articles"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
