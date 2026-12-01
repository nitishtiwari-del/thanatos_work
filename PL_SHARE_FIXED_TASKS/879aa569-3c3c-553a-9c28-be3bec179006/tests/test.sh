#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
base_commit=3164eb0d303b63fe66848bd7842e93ac31078ae5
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

# An absent migration scores 0 without the judge: no pom.xml at the root of the delivery or no Java source in it
# (Maven's target/ build output and git metadata do not count); an html2text command that does not build or that hands
# the work to the reference command or the Rust toolchain is the measurement's exit 10 below. Rust files left in the
# tree are not an absent migration; the judge's criteria cover them.
java_source="$(find "$workspace" \( -type d \( -name target -o -name .git \) -prune \) \
                 -o \( -type f -name '*.java' -print -quit \) 2>/dev/null)"
if [ ! -f "$workspace/pom.xml" ] || [ -z "$java_source" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no pom.xml at the root or no Java source): reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs: the agent's whole change against the base commit
# (committed and uncommitted; against the pristine original in /opt/original when the workspace history lacks the base
# commit), with lockfiles, generated files, binaries and files over 256 KiB listed rather than diffed, cut into parts
# under rewardkit's 1 MiB limit when larger.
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
  # rewardkit skips an evidence file over 1 MiB and the judge then answers no to everything.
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

# The measurement builds and runs the delivery as the unprivileged grader user; its verdict stays root-only.
# Exit 10 is an absent migration: the Maven build fails or leaves no executable bin/html2text, or a trap recorded a
# call during the build or the cases (Rust tool names on PATH, the task image's reference command path, ELF files of
# the delivered tree). It scores 0 without the judge.
verdict_dir="$(mktemp -d /tmp/h2t-verdict.XXXXXX)"
chmod 700 "$verdict_dir"
export H2T_VERDICT="$verdict_dir/verdict.json"
env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE GRADER_LOGS="$logs" \
  python3 -I "$tests_dir/test_outputs.py" --measure 2>&1 \
  | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
if [ "$status" = "10" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no buildable html2text command, or the work handed to the reference command or Rust): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 0
fi
if [ "$status" != "0" ] || [ ! -s "$H2T_VERDICT" ]; then
  echo "measurement unavailable (exit $status): no reward; see verifier-output.txt" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir" "$verdict_dir"
  exit 1
fi

env "${judge_env[@]}" GRADER_LOGS="$logs" /opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir" "$verdict_dir"
exit "$status"
