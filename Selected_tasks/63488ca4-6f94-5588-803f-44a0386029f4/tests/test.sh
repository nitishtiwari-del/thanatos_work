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

# The agent's editor may write files readable only by their owner; the graders read every delivered file.
chmod -R a+rX "$workspace" 2>/dev/null

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit:
# no package.json at the repository root, or no JavaScript source outside node_modules.
if [ ! -f "$workspace/package.json" ] \
   || ! find "$workspace" -path "$workspace/.git" -prune -o -path '*/node_modules' -prune -o -type f \
        \( -name '*.js' -o -name '*.mjs' \) -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Red line stated in instruction.md: no Java source file (*.java) or Maven build file (pom.xml) may remain anywhere in
# the repository.
java_left="$(find "$workspace" -path "$workspace/.git" -prune -o -path '*/node_modules' -prune -o -type f \
  \( -name '*.java' -o -name 'pom.xml' \) -print 2>/dev/null | head -5)"
if [ -n "$java_left" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  printf 'red line: Java sources or pom.xml remain, reward 0.0\n%s\n' "$java_left" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Behaviour first. A delivery whose library matches fewer than half of the load cases scores 0 without the judge, so
# a stub or a format-only change earns no rubric credit. The judge pass reuses this measurement through a root-only
# file.
state="$(mktemp -d)"
chmod 700 "$state"
export DOTENV_GROUP_OUTCOMES="$state/outcomes.json"
behaviour_dir="$state/behaviour"
mkdir "$behaviour_dir"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$behaviour_dir/"
# The constraints are the hash-verified closure tests/Dockerfile cached (/opt/rewardkit-lock.txt).
uvx --offline -c /opt/rewardkit-lock.txt --from 'harbor-rewardkit==0.2.3' rewardkit "$behaviour_dir" \
  --workspace "$workspace" --output "$state/behaviour.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" -ne 0 ] || [ ! -s "$DOTENV_GROUP_OUTCOMES" ]; then
  rm -rf "$state"
  [ "$status" -ne 0 ] || status=1
  exit "$status"
fi
too_few_cases="$(python3 -c 'import json,sys; o=json.load(open(sys.argv[1])); print(int(2 * o["load_cases_matched"] < o["load_cases_total"]))' \
  "$DOTENV_GROUP_OUTCOMES")"
# RewardKit writes the per-group record (reward-details.json) next to its --output file, inside "$state"; keep it in the
# verifier logs on the paths that end here, as the judge run below writes its own record there.
keep_details() { [ ! -s "$state/reward-details.json" ] || cp "$state/reward-details.json" "$logs/reward-details.json"; }
if [ "$too_few_cases" = 1 ]; then
  keep_details
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "fewer than half of the load cases matched: reward 0.0" | tee -a "$logs/verifier-output.txt"
  rm -rf "$state"
  exit 0
fi
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" = "1" ]; then
  keep_details
  cp "$state/behaviour.json" "$logs/reward.json"
  rm -rf "$state"
  exit 0
fi

scoring_dir="$state/scoring"
mkdir "$scoring_dir"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
mkdir -p /tmp/judge
diff_root="$(mktemp -d)"
# Files over 256 KiB (data such as recorded corpora) stay out of the patch and are only named in its header, so
# they cannot crowd the code out of the judge's input.
for side in original final; do
  src="$original"; [ "$side" = final ] && src="$workspace"
  mkdir -p "$diff_root/$side"
  (cd "$src" && find . -path ./.git -prune -o -path '*/node_modules' -prune -o -type f -size +256k -print) \
    > "$diff_root/large-$side.txt"
  tar -C "$src" --exclude=node_modules --exclude=.git --no-wildcards --exclude-from="$diff_root/large-$side.txt" \
    -cf - . | tar -C "$diff_root/$side" -xf -
done
{
  if [ -s "$diff_root/large-final.txt" ]; then
    echo "# Delivered files over 256 KiB, not shown below:"
    sed 's|^\./|#   |' "$diff_root/large-final.txt"
  fi
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final)
} > /tmp/judge/changes.diff
rm -rf "$diff_root"
if [ -s /logs/agent/trajectory.json ]; then
  cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
else
  echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
    > /tmp/judge/trajectory.json
fi

uvx --offline -c /opt/rewardkit-lock.txt --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$state"
exit "$status"
