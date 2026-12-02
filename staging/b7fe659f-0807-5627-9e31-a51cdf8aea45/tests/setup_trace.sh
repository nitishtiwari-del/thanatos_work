#!/bin/sh
# Installs execve logging wrappers for every declared source interpreter.
# The wrapper must be installed at EVERY prefix on PATH. A wrapper at
# /usr/bin alone is bypassed by an interpreter at /usr/local/bin, and that
# bypass silently passes a toolchain shim through C3-MECHANISM-DIVERGENCE.
# The real binary stays inside its own prefix so sys.prefix still resolves
# its stdlib and C extensions.
set -eu

FORGE_REAL_PYTHON=/usr/local/bin/python3.real
if [ ! -x "$FORGE_REAL_PYTHON" ]; then
    cp "$(command -v python3)" "$FORGE_REAL_PYTHON"
fi
export FORGE_REAL_PYTHON

for prefix in /usr/local/bin /usr/bin; do
    [ -d "$prefix" ] || continue
    for name in python python3; do
        printf '%s\n' '#!/bin/sh' \
            'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_TRACE:-/dev/null}"' \
            'exec /usr/local/bin/python3.real "$@"' > "$prefix/$name"
        chmod 755 "$prefix/$name"
    done
done
