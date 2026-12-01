#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=d74613321325f6081fa0206c4ab608ab65d80e2e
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

# An absent migration scores 0 without the judge: no package.json at the root of the delivery or no JavaScript source
# outside node_modules; a commons-cli command that is missing, that Node.js rejects, or that hands the work to Java is
# the measurement's exit 10 below. Java files left in the tree are not an absent migration; the judge's criteria cover
# them.
if [ ! -f "$workspace/package.json" ] \
   || ! find "$workspace" \( -path "$workspace/node_modules" -o -path "$workspace/.git" \) -prune -o -type f \
        \( -name '*.js' -o -name '*.mjs' -o -name '*.cjs' \) -print -quit 2>/dev/null | grep -q .; then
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
  if ! python3 -I "$tests_dir/test_outputs.py" --evidence "$workspace" "$base_commit" /tmp/judge/changes.diff \
       2>&1 | tee -a "$logs/verifier-output.txt" || [ ! -e /tmp/judge/changes.diff ]; then
    echo "verifier fault: judge evidence changes.diff was not written" | tee -a "$logs/verifier-output.txt"
    rm -rf "$scoring_dir"
    exit 1
  fi
  # rewardkit skips a file over 1 MiB and the judge would then see nothing: every evidence file must fit.
  oversized="$(find /tmp/judge/changes.diff -type f -size +1048576c -print -quit)"
  if [ -n "$oversized" ]; then
    echo "verifier fault: judge evidence ${oversized#/tmp/judge/} is $(stat -c %s "$oversized") bytes, over rewardkit's 1 MiB limit" \
      | tee -a "$logs/verifier-output.txt"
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

# The measurement runs the delivery as the unprivileged grader user; its verdict stays root-only. Exit 10 is an absent
# migration: package.json names no commons-cli command file, Node.js rejects that file, or a Java trap recorded a call
# during the cases (Java command names on PATH, the task image's Java and reference command paths, Java runtimes
# carried in the tree). It scores 0 without the judge.
verdict_dir="$(mktemp -d /tmp/cli-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export CLI_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE GRADER_LOGS="$logs" \
  python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 \
  | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" = "10" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no runnable commons-cli command, or the work handed to Java): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 0
fi
if [ "$status" != "0" ] || [ ! -s "$CLI_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 1
fi

# harbor-rewardkit==0.2.3, hash-locked into /opt/rewardkit by tests/Dockerfile.
env "${judge_env[@]}" GRADER_LOGS="$logs" /opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$verdict_dir"
exit "$status"
