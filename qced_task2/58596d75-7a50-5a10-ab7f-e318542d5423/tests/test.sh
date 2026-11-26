#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (conformance groups) + judge.toml (LLM rubric),
# blended by reward.toml into reward = 0.8 * test_outputs + 0.2 * judge.
#
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for local
# oracle and nop checks without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# Absent-migration gate. An untouched repository scores 0 here, before the judge runs, so
# a no-op earns no rubric credit. Two independent signs of an absent migration:
#   * no JavaScript or TypeScript source at all (an emptied workspace), or
#   * webpack build configuration still present, which means the bundler never moved.
# Deliberately NOT a search for the string "webpack": at the reference commit the root
# package.json still carries a stale `lint:fix` naming webpack.*.js, so a string test
# would gate out the reference solution itself.
#
# The extension test must be parenthesised. Written as
#   find "$workspace" -name '*.js' -o -name '*.ts' -print -quit
# find parses it as `-name '*.js' OR (-name '*.ts' AND -print AND -quit)`, so -print only
# ever applies to .ts files; a correct delivery holding only .js printed nothing, the
# negation turned that into "no source", and the gate scored a working migration 0.
if ! find "$workspace" \( -name '*.js' -o -name '*.ts' \) -print -quit 2>/dev/null | grep -q . \
   || compgen -G "$workspace/packages/*/webpack*.js" > /dev/null; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"

if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  for side in original final; do
    src="$original"; [ "$side" = final ] && src="$workspace"
    mkdir -p "$diff_root/$side"
    tar -C "$src" --exclude=node_modules --exclude=dist --exclude=.tarballs \
        --exclude=coverage --exclude=.git --exclude=install-state.gz -cf - . \
      | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final \
     > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  # The judge crashes without a trajectory file, so a stub is always written.
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
