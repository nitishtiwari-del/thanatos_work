#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=ed13aca03aa25735fafc0645d1185e7a1c68fd8c
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"
if [ "$(id -u)" = "0" ]; then
  # Delivered code runs as an unprivileged user; it must not be able to write the verdict.
  chown root:root "$logs" && chmod 755 "$logs"
  rm -rf "$logs/reward.txt"
fi
export PYTHONDONTWRITEBYTECODE=1

# The judge reaches its model through these variables (the harness may route it via OPENAI_BASE_URL or
# OPENAI_API_BASE). They are kept for the rewardkit call and withheld from the processes that run delivered code.
judge_env=()
for var in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  if [ -n "${!var+x}" ]; then
    judge_env+=("$var=${!var}")
  fi
done

# An absent migration scores 0 without the judge: no Cargo.toml at the root of the delivery or no Rust source here;
# a jsdiff binary that does not build or that hands the work to Node.js is the measurement's exit 10 below.
# TypeScript files left in the tree are not an absent migration; the judge's criteria cover them.
if [ ! -f "$workspace/Cargo.toml" ] \
   || ! find "$workspace" -path "$workspace/target" -prune -o -name '*.rs' -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs: the agent's whole change against the base commit
# (committed and uncommitted), with lockfiles, generated files, binaries and files over 256 KiB listed rather than
# diffed, cut into parts under rewardkit's 1 MiB limit when larger.
scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  if ! python3 -I "$tests_dir/judge_evidence.py" "$workspace" "$base_commit" /tmp/judge/changes.diff \
       2>&1 | tee -a "$logs/verifier-output.txt" || [ ! -e /tmp/judge/changes.diff ]; then
    echo "verifier fault: judge evidence changes.diff was not written" | tee -a "$logs/verifier-output.txt"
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

# The measurement builds and runs the delivery as the unprivileged grader user; its verdict stays root-only.
# Exit 10 is an absent migration: the jsdiff binary does not build, or a Node.js trap recorded a call during
# the build or the cases (Node command names on PATH, the task image's Node.js and reference command paths). It
# scores 0 without the judge.
verdict_dir="$(mktemp -d /tmp/jd-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export JD_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE GRADER_LOGS="$logs" \
  python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 \
  | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" = "10" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no buildable jsdiff binary, or the work handed to Node.js): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 0
fi
if [ "$status" != "0" ] || [ ! -s "$JD_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 1
fi

env "${judge_env[@]}" GRADER_LOGS="$logs" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$verdict_dir"
exit "$status"
