#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=ee17e31aafe733d98c4853c8b9a74d7f2f6c924a
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"
export PYTHONDONTWRITEBYTECODE=1
if [ "$(id -u)" = "0" ]; then
  # Delivered code runs as the unprivileged user agent; it must not be able to write the verdict.
  chown root:root "$logs" && chmod 755 "$logs"
fi

# The judge reaches its model through these variables (the harness may route it via OPENAI_BASE_URL or
# OPENAI_API_BASE). They are kept for the rewardkit call and withheld from the processes that run delivered code.
judge_env=()
for var in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  if [ -n "${!var+x}" ]; then
    judge_env+=("$var=${!var}")
  fi
done

# An absent migration scores 0 without the judge: no Gradle wrapper or no Java source under src/main/java, or the
# base tree unchanged. A launcher that does not build, a broken red line or a call to the original runtime is the
# measurement's exit 10 below.
if [ ! -f "$workspace/gradlew" ] \
   || ! find "$workspace/src/main/java" -name '*.java' -print -quit 2>/dev/null | grep -q . \
   || { git -C "$workspace" -c safe.directory='*' rev-parse --verify -q "$base_commit^{commit}" >/dev/null 2>&1 \
        && [ -z "$(git -C "$workspace" -c safe.directory='*' status --porcelain --untracked-files=all 2>/dev/null)" ] \
        && [ "$(git -C "$workspace" -c safe.directory='*' rev-parse HEAD 2>/dev/null)" = "$base_commit" ]; }; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs: the agent's full change against the base commit
# (committed, staged, unstaged and untracked), lockfiles, generated and binary files and files over 256 KiB listed
# rather than diffed, split into parts under rewardkit's 1 MiB limit.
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

# The measurement builds, tests and runs the delivery as the unprivileged user agent; its verdict stays root-only.
# Exit 10 is an absent migration: the launcher does not build, a red line is broken, or a trap recorded a call to
# the original runtime. It scores 0 without the judge.
verdict_dir="$(mktemp -d /tmp/rwmn-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export RWMN_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE GRADER_LOGS="$logs" \
  python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 \
  | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" = "10" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no buildable launcher, a red line broken, or the original runtime called): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 0
fi
if [ "$status" != "0" ] || [ ! -s "$RWMN_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 1
fi

env "${judge_env[@]}" GRADER_LOGS="$logs" RWMN_VERDICT="$RWMN_VERDICT" \
  uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$verdict_dir"
exit "$status"
