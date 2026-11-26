#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json" "$logs/facts.json" "$logs/grading-summary.json"
export PYTHONDONTWRITEBYTECODE=1

# The agent may write owner-only files: make the delivered copy readable before any grading step reads it.
if [ -d "$workspace" ]; then
  chmod -R a+rX "$workspace"
fi

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit.
if [ ! -f "$workspace/go.mod" ] || [ -z "$(find "$workspace" -name '*.go' -print -quit 2>/dev/null)" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: no go.mod and Go source in the delivered tree, reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs.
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
  # Deleted files keep their content, so the judge can compare each ported Go test with the Rust test it replaces.
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  diff_bytes=$(wc -c < /tmp/judge/changes.diff)
  if [ "$diff_bytes" -gt 1048576 ]; then
    echo "verifier fault: judge evidence changes.diff is $diff_bytes bytes, over rewardkit's 1 MiB limit" \
      | tee "$logs/verifier-output.txt"
    rm -rf "$scoring_dir"
    exit 1
  fi
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# git stays usable by root (the judge diff above); the grader user that runs delivered code cannot execute it by any
# path, so only the PATH tripwires can answer a git call.
chmod 0750 /usr/bin/git
chmod -R o-rwx /usr/lib/git-core

# Build and run everything once (facts.json), then the red lines: a broken red line scores 0 without the judge.
python3 -I "$tests_dir/test_outputs.py" --gate --workspace "$workspace" 2>&1 | tee "$logs/verifier-output.txt"
gate=${PIPESTATUS[0]}
if [ "$gate" -eq 10 ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "red line broken: reward 0.0" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 0
elif [ "$gate" -ne 0 ]; then
  echo "verifier fault (gate exit $gate): no reward" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit "$gate"
fi

uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
