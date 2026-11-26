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
export PYTHONDONTWRITEBYTECODE=1
if [ "$(id -u)" = "0" ]; then
  # Delivered code runs as the unprivileged grader user; it must not be able to write the verdict.
  chown root:root "$logs" && chmod 755 "$logs"
fi

# An absent migration scores 0 without the judge, so an empty delivery earns no rubric credit.
if [ ! -f "$workspace/springboot-app/pom.xml" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: no springboot-app/pom.xml in the delivered tree, reward 0.0" | tee "$logs/verifier-output.txt"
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
  # Deleted files appear as headers only (-D): removed sources and pages are not repeated in the judge's evidence.
  (cd "$diff_root" && git diff --no-index --no-color -D --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  # rewardkit 0.2.3 sends a file over 1 MiB as "[skipped: file too large]": never let the judge grade blind.
  evidence_bytes=$(stat -c %s /tmp/judge/changes.diff)
  if [ "$evidence_bytes" -gt 1048576 ]; then
    echo "verifier fault: judge evidence changes.diff is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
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

verdict_dir="$(mktemp -d /tmp/aca-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export ACA_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" != "0" ] || [ ! -s "$ACA_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 1
fi

if ! python3 -I -c 'import json, sys; sys.exit(0 if json.load(open(sys.argv[1]))["gate"]["passed"] else 1)' "$ACA_VERDICT"; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration gate failed or red line broken: reward 0.0" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 0
fi

uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$verdict_dir"
exit "$status"
