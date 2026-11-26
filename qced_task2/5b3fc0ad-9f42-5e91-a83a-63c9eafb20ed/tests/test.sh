#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=f82f5d34ffab24069ca222fe4f8888a9d07f9062
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"
export PYTHONDONTWRITEBYTECODE=1

# A delivery without the server tree (a wiped or missing workspace) is an absent migration: 0 without the judge.
if [ ! -d "$workspace/tika-server" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no tika-server tree in the delivery): reward 0.0" | tee -a "$logs/verifier-output.txt"
  status=0
  exit "$status"
fi

# The judge reaches its model through these variables (the harness may route it via OPENAI_BASE_URL or
# OPENAI_API_BASE). They are kept for the rewardkit call and withheld from the processes that run delivered code.
judge_env=()
for var in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  if [ -n "${!var+x}" ]; then
    judge_env+=("$var=${!var}")
  fi
done

# Judge evidence is taken before any delivered code runs: the agent's whole change against the base commit
# (committed and uncommitted), with lockfiles, generated files, binaries and files over 256 KiB listed rather than
# diffed, cut into parts under rewardkit's 1 MiB limit when larger.
scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
cp -r "$tests_dir/configs" "$scoring_dir/"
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

# The measurement builds the delivered server and runs it as the unprivileged grader user; its verdict stays
# root-only. Exit 10 is an absent migration: the server jar does not build, or a delivered server JVM loaded Apache
# CXF classes. It scores 0 without the judge.
verdict_dir="$(mktemp -d /tmp/tika-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export TIKA_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE GRADER_LOGS="$logs" \
  python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 \
  | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" = "10" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (the server does not build, or Apache CXF still serves it): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
elif [ "$status" != "0" ] || [ ! -s "$TIKA_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  status=1
else
  if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
    echo "judge evidence: $(du -sb /tmp/judge/changes.diff | cut -f1) bytes" | tee -a "$logs/verifier-output.txt"
  fi
  env "${judge_env[@]}" GRADER_LOGS="$logs" TIKA_GRADER_CONFIG="$scoring_dir/config.json" \
    uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
    --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
  status=${PIPESTATUS[0]}
fi
rm -rf "$scoring_dir" "$verdict_dir"
# 10 (absent migration) is a score of 0, written above
if [ "$status" = "10" ]; then
  status=0
fi
exit "$status"
