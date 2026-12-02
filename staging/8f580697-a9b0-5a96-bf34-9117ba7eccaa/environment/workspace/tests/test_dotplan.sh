#!/bin/sh
# Preserved suite. It drives the tool only through /workspace/run_dotplan.sh,
# never through a declared source marker, so it keeps meaning after the
# migration removes the Python tree.
set -u
FAILED=0

check() {
    name="$1"; expected_exit="$2"; expected_out="$3"; shift 3
    actual_out=$(printf '%s' "$STDIN" | /workspace/run_dotplan.sh "$@" 2>/dev/null)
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

STDIN='{"target":"~/.vimrc","weight":3,"score":1.0,"ts":"2026-01-01"}
{"target":"~/.bashrc","weight":40,"score":2.0,"ts":"2026-01-02"}'
check order-preserved 0 '{"~/.vimrc":{"count":1,"bucket":0,"mean":1.0,"lanes":[3]},"~/.bashrc":{"count":1,"bucket":4,"mean":2.0,"lanes":[4]}}' plan

STDIN='not json'
check malformed 3 '' plan

STDIN=''
check empty 0 '{}' plan

STDIN='{"target":"~/.vimrc","weight":1,"score":1.0,"ts":"x"}'
check unknown-flag 2 '' --bogus plan

exit $FAILED
