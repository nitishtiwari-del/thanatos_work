#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=7a8079709cd4cb27b2a1846e6f6508d68c9d928f
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json" "$logs/facts.json"
export PYTHONDONTWRITEBYTECODE=1

# The judge's credentials and endpoint are kept for the RewardKit call only; the delivered build and command never
# see them.
judge_env=()
for name in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  if [ -n "${!name+x}" ]; then
    judge_env+=("$name=${!name}")
  fi
done
unset OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE ANTHROPIC_API_KEY ANTHROPIC_BASE_URL

# An absent migration (no Go module or no Go source at the root of the delivery) scores 0 without the judge.
if [ ! -f "$workspace/go.mod" ] \
  || ! find "$workspace" -name '*.go' -not -path '*/vendor/*' -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# JavaScript left anywhere in the delivery (sources, npm and tool manifests, node_modules) is an absent migration.
leftover="$(find "$workspace" -name .git -prune -o \( -name node_modules -o -name '*.js' -o -name '*.mjs' \
  -o -name '*.cjs' -o -name package.json -o -name package-lock.json -o -name npm-shrinkwrap.json -o -name yarn.lock \
  -o -name bower.json -o -name .babelrc -o -name '.eslintrc*' -o -name .nycrc -o -name jsconfig.json \) -print \
  2>/dev/null | head -n 20)"
if [ -n "$leftover" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  { echo "JavaScript left in the delivery: reward 0.0"; echo "$leftover"; } | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs: the agent's whole change against the base commit
# (committed, staged, unstaged and untracked work), with lockfiles, vendored, generated and binary files and files
# over 256 KiB listed rather than diffed, deleted files named only, and a diff over 1 MiB split into parts.
scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  if ! python3 -I "$tests_dir/judge_evidence.py" "$workspace" "$base_commit" /tmp/judge/changes.diff \
      >> "$logs/verifier-output.txt" 2>&1 || [ ! -e /tmp/judge/changes.diff ]; then
    echo "verifier fault: judge evidence changes.diff was not written" | tee -a "$logs/verifier-output.txt"
    rm -rf "$scoring_dir"
    exit 1
  fi
  # rewardkit hands the judge "[skipped: file too large]" for evidence over 1 MiB: never grade blind.
  while IFS= read -r -d '' evidence; do
    evidence_bytes="$(stat -c %s "$evidence")"
    if [ "$evidence_bytes" -gt 1048576 ]; then
      echo "verifier fault: judge evidence ${evidence#/tmp/judge/} is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
        | tee -a "$logs/verifier-output.txt"
      rm -rf "$scoring_dir"
      exit 1
    fi
  done < <(find /tmp/judge/changes.diff -type f -print0)
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# The measurement: build ./cmd/validator as the unprivileged grader user and run the corpus once; the facts are
# written to $logs/facts.json and every RewardKit criterion reads them.
if ! GRADER_LOGS="$logs" python3 -I "$tests_dir/test_outputs.py" --collect >> "$logs/verifier-output.txt" 2>&1; then
  echo "measurement unavailable: verifier error" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 1
fi

# Also an absent migration, reward 0: ./cmd/validator does not build, or the delivered build or command hands the work
# to Node (Node-family command names on PATH, in /usr/local/bin and in /usr/bin are traps that record each call).
GRADER_LOGS="$logs" python3 -I "$tests_dir/test_outputs.py" --gate >> "$logs/verifier-output.txt" 2>&1
gate=$?
if [ "$gate" -eq 10 ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no buildable validator command, or the work handed to Node): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 0
elif [ "$gate" -ne 0 ]; then
  echo "build gate failed: verifier error" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 1
fi

env "${judge_env[@]}" GRADER_LOGS="$logs" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
