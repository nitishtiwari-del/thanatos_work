#!/bin/bash
cd "${TASK_WORKSPACE:-/workspace}" && git apply --binary "$(dirname "$0")/fix.patch"
