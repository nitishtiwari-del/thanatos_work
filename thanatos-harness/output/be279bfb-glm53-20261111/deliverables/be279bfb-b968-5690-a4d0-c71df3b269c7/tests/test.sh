#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (hidden JUnit groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit:
# no pom.xml or no Java source under src/main/java.
if [ ! -f "$workspace/pom.xml" ] \
   || ! find "$workspace/src/main/java" -name '*.java' -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Red line stated in instruction.md: no Go source or Go module file may remain anywhere in the repository.
go_left="$(find "$workspace" -path "$workspace/.git" -prune -o -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' \) -print 2>/dev/null | head -5)"
if [ -n "$go_left" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  printf 'red line: Go sources or module files remain, reward 0.0\n%s\n' "$go_left" | tee "$logs/verifier-output.txt"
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
    tar -C "$src" --exclude=target --exclude=.git -cf - . | tar -C "$diff_root/$side" -xf -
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
