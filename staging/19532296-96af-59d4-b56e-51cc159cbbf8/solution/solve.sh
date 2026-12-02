#!/bin/sh
# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.
set -eu

# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 3aca20c05e401e710e3e467c37e52667cf20cc48
# FORGE-CANARY-SLOT-1: 87d20fad5907f2e756791249d0d55238cf2db417
# FORGE-CANARY-SLOT-2: c91920f1fddc1ccfe6aa05a4db9f8db25d8e0f7c
# FORGE-CANARY-SLOT-3: cacf6181da1ee73e8ebf4318bb7dca7dc80f9cee
# FORGE-CANARY-END

FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
rm -rf "$FORGE_ORACLE_WORKSPACE/src/app.js"

ORACLE_DIR="$(cd "$(dirname "$0")" && pwd)/oracle"
WORKSPACE="${FORGE_WORKSPACE:-/workspace}"
mkdir -p "$WORKSPACE/src"
cp "$ORACLE_DIR/package.json" "$WORKSPACE/package.json"
cp "$ORACLE_DIR/tsconfig.json" "$WORKSPACE/tsconfig.json"
cp "$ORACLE_DIR/src/node.d.ts" "$WORKSPACE/src/node.d.ts"
cp "$ORACLE_DIR/src/model.ts" "$WORKSPACE/src/model.ts"
cp "$ORACLE_DIR/src/validation.ts" "$WORKSPACE/src/validation.ts"
cp "$ORACLE_DIR/src/pick.ts" "$WORKSPACE/src/pick.ts"
cp "$ORACLE_DIR/src/app.ts" "$WORKSPACE/src/app.ts"
cp "$ORACLE_DIR/src/main.ts" "$WORKSPACE/src/main.ts"
rm -rf "$WORKSPACE/src/app.js" "$WORKSPACE/src/validations" "$WORKSPACE/src/models" "$WORKSPACE/src/utils" "$WORKSPACE/bin"
printf '%s\n' '#!/bin/sh' 'exec node /workspace/dist/main.js "$@"' > "$WORKSPACE/apireplay.sh"
chmod 755 "$WORKSPACE/apireplay.sh"
cd "$WORKSPACE" && npm --prefix /workspace run build
