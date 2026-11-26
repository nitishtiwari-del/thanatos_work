#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

# The agent's files arrive root-owned with their own modes, and an editor may have written them 0600. As root, make
# the delivery and the judge's trajectory input world-readable, then grade as the verifier user (uid 10002).
if [ "$(id -u)" -eq 0 ]; then
  chmod -R a+rX "${TASK_WORKSPACE:-/workspace}" || { echo "verifier fault: cannot make the delivery readable"; exit 3; }
  if [ -f /logs/agent/trajectory.json ]; then chmod a+r /logs/agent/trajectory.json; fi
  mkdir -p /logs/verifier && chown 10002:10002 /logs/verifier
  exec setpriv --reuid=10002 --regid=10002 --init-groups -- bash "$0" "$@"
fi

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs="${GRADER_LOGS:-/logs/verifier}"
export GRADER_LOGS="$logs" PYTHONDONTWRITEBYTECODE=1
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json" "$logs/outcomes.json" "$logs/grading-summary.json"

# An absent migration scores 0 without the judge, so an empty delivery earns no rubric credit.
if [ ! -f "$workspace/build.gradle" ] || [ -z "$(find "$workspace/src/main/java" -name '*.java' -print -quit 2>/dev/null)" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: no build.gradle or no Java sources under src/main/java, reward 0.0" | tee "$logs/verifier-output.txt"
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
    tar -C "$src" --exclude=build --exclude=target --exclude=.gradle --exclude=.git --exclude=node_modules -cf - . \
      | tar -C "$diff_root/$side" -xf -
  done
  # Deleted files appear as headers only (-D): the removed Jersey and servlet sources are not repeated.
  (cd "$diff_root" && git diff --no-index --no-color -D --stat --patch original final > /tmp/judge/changes.diff)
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

# Measure once (build, closure scans, replays, database reads) and decide the red lines: a broken red line (a missing
# LogAction row, a lost or doubled acknowledged write, JAX-RS under Helidon) or an unmigrated tree scores 0 without the
# judge. Any other non-zero exit is a verifier fault and leaves no reward. The judge key is withheld from the
# delivered service.
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY python3 -I "$tests_dir/test_outputs.py" --gate --workspace "$workspace" \
  2>&1 | tee "$logs/verifier-output.txt"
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
