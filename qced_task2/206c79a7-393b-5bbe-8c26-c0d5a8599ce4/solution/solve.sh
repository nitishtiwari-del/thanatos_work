#!/bin/bash
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${TASK_WORKSPACE:-/workspace}"
if git apply --binary --whitespace=nowarn "$here/fix.patch" 2>/dev/null; then
  exit 0
fi
# Fallback: the delivered workspace drops some paths that exist at the base commit (e.g. .github/),
# so the gold patch cannot modify or delete them. Skip diff sections whose source file is absent,
# then apply the remainder (additions keep their /dev/null source and are preserved).
filtered="$(mktemp)"
awk '
function flush() { if (nblock>0 && keep) printf "%s", block; block=""; nblock=0 }
/^diff --git / { flush(); block=$0 "\n"; nblock=1; keep=1; next }
{
  if (nblock==0) { print; next }
  block=block $0 "\n"
  if ($0 ~ /^--- a\//) { src=substr($0,7); if (system("test -e \"" src "\"")!=0) keep=0 }
}
END { flush() }
' "$here/fix.patch" > "$filtered"
git apply --binary --whitespace=nowarn "$filtered"
