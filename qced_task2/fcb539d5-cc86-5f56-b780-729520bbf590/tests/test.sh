#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit.
if [ ! -f "$workspace/package.json" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no package.json at the repository root): reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Red line stated in instruction.md: no Java source file or Maven build file may remain anywhere in the repository.
leftover="$(find "$workspace" \( -path "$workspace/.git" -o -name node_modules \) -prune -o -type f \( -name '*.java' -o -name 'pom.xml' \) -print 2>/dev/null | head -5)"
if [ -n "$leftover" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  { echo "red line: Java source or Maven build files remain:"; echo "$leftover"; } | tee "$logs/verifier-output.txt"
  exit 0
fi

# Agent-written files can be mode 0600; the graders run delivered code as an unprivileged user.
if ! chmod -R a+rX "$workspace"; then
  echo "warning: some workspace files could not be made readable; checks that need them will fail" | tee -a "$logs/verifier-output.txt"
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
    tar -C "$src" --exclude=node_modules --exclude=.git -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# The constraints are the hash-verified closure tests/Dockerfile cached (/opt/rewardkit-lock.txt).
uvx --offline -c /opt/rewardkit-lock.txt --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
