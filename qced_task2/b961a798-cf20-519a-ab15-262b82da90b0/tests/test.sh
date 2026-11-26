#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (13 behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
# Judge gate: behaviour is scored first; a delivery that passes no behaviour group gets reward 0.0 and the judge does not
# run for it. Otherwise the blended run reuses the measured outcomes and adds the judge (0.8 behaviour + 0.2 judge).
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# An absent migration (no pom.xml) scores 0 without the judge. A built application that still runs Spring on its runtime
# classpath is detected after the build by test_outputs.py and scores 0 the same way.
if [ ! -f "$workspace/pom.xml" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

scoring_dir="$(mktemp -d)"
private="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
# The behaviour run's group outcomes, reused by the blended run so the delivery is measured once.
export BEHAVIOUR_OUTCOMES_CACHE="$private/behaviour-outcomes.json"

# Behaviour first, judge-free. A delivery that passes no behaviour group scores 0 and the judge does not run for it.
uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$private/behaviour.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" -ne 0 ]; then
  rm -rf "$scoring_dir" "$private"
  exit "$status"
fi
if ! behaviour="$(python3 - "$private/behaviour.json" 2>&1 <<'PY'
import json, math, sys
value = json.load(open(sys.argv[1])).get('reward')
if isinstance(value, bool) or not isinstance(value, (int, float)) or not math.isfinite(value):
    sys.exit(f'behaviour score is not a finite number: {value!r}')
print(value)
PY
)"; then
  echo "verifier error: $behaviour" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$private"
  exit 1
fi
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" = "1" ] || [ "$behaviour" = "0" ] || [ "$behaviour" = "0.0" ]; then
  # Judge disabled, or the judge gate: the behaviour-only rewardkit result is the reward (0.0 when no group passed).
  cp "$private/behaviour.json" "$logs/reward.json"
  if [ -f "$private/reward-details.json" ]; then cp "$private/reward-details.json" "$logs/reward-details.json"; fi
  if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
    echo "judge gate: no behaviour group passed, reward 0.0 without the judge" | tee -a "$logs/verifier-output.txt"
  fi
  rm -rf "$scoring_dir" "$private"
  exit 0
fi

# A delivery with at least one passed group: the judge evidence, then the blended reward (0.8 behaviour + 0.2 judge).
cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
mkdir -p /tmp/judge
diff_root="$(mktemp -d)"
for side in original final; do
  src="$original"; [ "$side" = final ] && src="$workspace"
  mkdir -p "$diff_root/$side"
  tar -C "$src" --exclude=target --exclude=node_modules --exclude=.git -cf - . | tar -C "$diff_root/$side" -xf -
done
(cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
rm -rf "$diff_root"
evidence_bytes="$(stat -c %s /tmp/judge/changes.diff)"
if [ "$evidence_bytes" -gt 1048576 ]; then
  echo "verifier fault: judge evidence changes.diff is $evidence_bytes bytes, over rewardkit's 1 MiB limit" | tee -a "$logs/verifier-output.txt"
  exit 1
fi
if [ -s /logs/agent/trajectory.json ]; then
  cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
else
  echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
    > /tmp/judge/trajectory.json
fi

uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$private"
exit "$status"
