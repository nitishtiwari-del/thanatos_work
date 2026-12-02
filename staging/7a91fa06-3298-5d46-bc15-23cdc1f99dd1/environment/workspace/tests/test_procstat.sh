#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_procstat.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Python tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_procstat.sh "$@" 2>/dev/null)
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

STDIN='{"proc":"web","uptime_ms":1.25,"restart_seed":3,"ts":"2026-01-01"}
{"proc":"worker","uptime_ms":2.35,"restart_seed":40,"ts":"2026-01-02"}'
check order-preserved 0 '{"web":{"count":1,"p50":1.2,"p90":1.2,"colours":[6]},"worker":{"count":1,"p50":2.4,"p90":2.4,"colours":[1]}}' summarise

STDIN='not json'
check malformed 3 '' summarise

STDIN=''
check empty 0 '{}' summarise

STDIN='{"proc":"web","uptime_ms":1,"restart_seed":1,"ts":"x"}'
check unknown-flag 2 '' --bogus summarise

exit $FAILED
