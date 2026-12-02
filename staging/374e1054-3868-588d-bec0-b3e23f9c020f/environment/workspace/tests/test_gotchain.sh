#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/gotchain.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Node 10 source tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/gotchain.sh "$@" 2>/dev/null)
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

STDIN='{"scheme":"https:","host":"API.Example.com","port":443,"addresses":["2606:4700::1","93.184.216.34"],"headers":[["Accept","text/plain"],["accept","application/json"]],"attempt":1}'
check terminal-compose 0 'authority=api.example.com resolved=2606:4700::1,93.184.216.34 headers=accept=application/json backoff=1000.0
ledger=10:il|14:il|18:vw|20:vw' replay

STDIN='not json'
check malformed 2 '' replay

STDIN=''
check empty 0 'ledger=none' replay

STDIN='{"scheme":"https:","host":"x.io"}'
check unknown-flag 2 '' --bogus replay

exit $FAILED
