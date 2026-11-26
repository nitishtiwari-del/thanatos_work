#!/bin/bash
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${TASK_WORKSPACE:-/workspace}"
git apply --binary --whitespace=nowarn "$here/fix.patch"
grep -q 'github.com/gin-gonic/gin v1.10.1' dyndns/go.mod
! grep -q 'github.com/labstack/' dyndns/go.mod
(cd dyndns && go build ./...)
