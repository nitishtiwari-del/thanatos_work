#!/usr/bin/env bash
# Scores one delivery: the behaviour groups through test_outputs.py, the rubric through the judge.
#
# The absent-migration verdict is the only thing that zeroes the whole run. It is decided by
# test_outputs.py's preflight, which also builds the delivery and replays the corpus so that the
# criteria rewardkit imports do no work of their own.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
state=/tmp/gs-grade
mkdir -p "$logs" "$state" /tmp/judge

# The judge's credentials and endpoint are never handed to delivered code; only rewardkit gets them
# back.
judge_env=()
for v in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  [ -n "${!v:-}" ] && judge_env+=("$v=${!v}")
done
unset $(env | grep -oE '^(ANTHROPIC|OPENAI)[A-Za-z0-9_]*' | tr '\n' ' ') 2>/dev/null

absent() {
  printf '%s\n' "$1" | tee -a "$logs/verifier-output.txt"
  printf '{"reward": 0.0}\n' > "$logs/reward.json"
  exit 0
}

# ---------------------------------------------------------------------------
# Build the delivery, replay the corpus, store the outcomes
# ---------------------------------------------------------------------------
GRADER_STATE="$state" REWARDKIT_LOG_DIR="$logs" \
  python3 -I "$tests_dir/test_outputs.py" preflight --workspace "$workspace" \
  2>&1 | tee -a "$logs/verifier-output.txt"
preflight_status="${PIPESTATUS[0]}"

if [ "$preflight_status" = 10 ]; then
  reason="$(python3 -I -c 'import json,sys
state = json.load(open(sys.argv[1]))
print(f"{state.get(\"absent\")}: {state.get(\"detail\")}")' "$state/outcomes.json" 2>/dev/null)"
  absent "absent migration (${reason:-unreported}); the run scores zero"
fi
if [ "$preflight_status" != 0 ]; then
  echo "verifier fault: the preflight exited $preflight_status" | tee -a "$logs/verifier-output.txt"
  exit 1
fi

# ---------------------------------------------------------------------------
# The judge's evidence
# ---------------------------------------------------------------------------
evidence=/tmp/judge/changes.diff
rm -rf /tmp/judge/original /tmp/judge/final
mkdir -p /tmp/judge/original /tmp/judge/final
excludes=(--exclude=target --exclude=build --exclude=.gradle --exclude=.git
          --exclude=.idea --exclude='*.iml' --exclude='*.class' --exclude='*.jar')
tar -C "$original" "${excludes[@]}" -cf - . | tar -C /tmp/judge/original -xf -
tar -C "$workspace" "${excludes[@]}" -cf - . | tar -C /tmp/judge/final -xf -
( cd /tmp/judge && git diff --no-index --no-color --stat --patch original final > "$evidence" )

evidence_bytes="$(stat -c %s "$evidence")"
if [ "$evidence_bytes" -gt 1048576 ]; then
  echo "verifier fault: judge evidence ${evidence#/tmp/judge/} is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
    | tee -a "$logs/verifier-output.txt"
  exit 1
fi
echo "judge evidence: $evidence_bytes bytes" | tee -a "$logs/verifier-output.txt"

trajectory=/tmp/judge/trajectory.json
rm -f "$trajectory"
for candidate in "$workspace/../trajectory.json" /logs/agent/trajectory.json; do
  [ -f "$candidate" ] || continue
  cp "$candidate" "$trajectory"
  break
done
# rewardkit refuses anything that is not an ATIF object, and a refusal fails the whole run rather
# than the one criterion, so an unusable trajectory becomes an empty one and the process criteria
# simply go unmet.
if ! python3 -I -c 'import json,sys
data = json.load(open(sys.argv[1]))
sys.exit(0 if isinstance(data, dict) and isinstance(data.get("steps", []), list) else 1)' \
     "$trajectory" 2>/dev/null; then
  printf '{"agent": {"name": "unknown"}, "steps": []}\n' > "$trajectory"
fi

# ---------------------------------------------------------------------------
# Score
# ---------------------------------------------------------------------------
scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != 1 ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
fi

env "${judge_env[@]}" GRADER_STATE="$state" GRADER_LOGS="$logs" REWARDKIT_LOG_DIR="$logs" \
  /opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
exit "${PIPESTATUS[0]}"
