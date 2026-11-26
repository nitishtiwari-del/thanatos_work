#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (frozen behaviour groups) + judge.toml (LLM
# rubric), blended by reward.toml. REWARDKIT_DISABLE_JUDGE=1 scores behaviour only, for runs
# without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric
# credit. Three legs matter: no source at all is an empty delivery; a surviving v2 module
# path is the old stack still in place; and a module that never declares the v3 path has not
# been migrated, so the target path is required positively rather than inferred from the
# absence of the old one.
if ! find "$workspace" -name '*.go' -print -quit 2>/dev/null | grep -q . \
   || grep -q 'github.com/gofiber/fiber/v2' "$workspace/go.mod" 2>/dev/null \
   || ! grep -q 'github.com/gofiber/fiber/v3' "$workspace/go.mod" 2>/dev/null; then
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
    tar -C "$src" --exclude=.git --exclude=bin --exclude=dist --exclude=build --exclude=vendor -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final \
    > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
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
