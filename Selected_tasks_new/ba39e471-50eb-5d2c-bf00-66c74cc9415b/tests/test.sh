#!/bin/bash
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs="/logs/verifier"
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# Absent-migration gate. The reactive engine must move into a Rust crate exposed
# through maturin. If there is no Rust crate at rust/Cargo.toml, or pyproject.toml
# does not use the maturin build backend, the migration is absent.
if [ ! -f "$workspace/rust/Cargo.toml" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: no rust/Cargo.toml"
  exit 0
fi
if ! grep -q "maturin" "$workspace/pyproject.toml" 2>/dev/null; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: maturin build backend not declared"
  exit 0
fi

scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"

# Save the judge credentials and withhold them from the delivered build and test
# processes. They are handed back to reward-kit only.
judge_env=()
for var in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do
  if [ -n "${!var:-}" ]; then
    judge_env+=("$var=${!var}")
    unset "$var"
  fi
done

if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  mkdir -p "$diff_root/original" "$diff_root/final"
  tar -C "$original" --exclude=.venv --exclude=__pycache__ --exclude=.pytest_cache \
    --exclude=target --exclude=dist --exclude=.git -cf - . 2>/dev/null \
    | tar -C "$diff_root/original" -xf - 2>/dev/null
  tar -C "$workspace" --exclude=.venv --exclude=__pycache__ --exclude=.pytest_cache \
    --exclude=target --exclude=dist --exclude=.git -cf - . 2>/dev/null \
    | tar -C "$diff_root/final" -xf - 2>/dev/null
  ( cd "$diff_root" && git diff --no-index --no-color --stat --patch original final ) \
    > /tmp/judge/changes.diff 2>/dev/null || true
  rm -rf "$diff_root"
  diff_size="$(wc -c < /tmp/judge/changes.diff 2>/dev/null || echo 0)"
  if [ "$diff_size" -gt 1048576 ]; then
    echo "verifier fault: changes.diff exceeds 1 MiB ($diff_size bytes)"
    rm -rf "$scoring_dir"
    exit 1
  fi
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"atif_version":"1.4","events":[]}' > /tmp/judge/trajectory.json
  fi
fi

env "${judge_env[@]}" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit \
  "$scoring_dir" --workspace "$workspace" --output "$logs/reward.json" 2>&1 \
  | tee "$logs/verifier-output.txt"
status="${PIPESTATUS[0]}"
# Build gate: build_failed, migration_absent or a suite that never ran forces
# reward 0.0 so the additive judge share cannot leak into work that was not
# measured. A verifier fault writes no reward file at all and stays ungraded.
classification="$(python3 -c 'import json,sys
try:
    print(json.load(open(sys.argv[1])).get("classification",""))
except Exception:
    print("")' "$logs/native-summary.json" 2>/dev/null)"
if [ "$classification" = "build_failed" ] || [ "$classification" = "migration_absent" ] \
  || [ "$classification" = "tests_did_not_run" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "build gate: native classification is $classification, reward forced to 0.0"
fi
rm -rf "$scoring_dir"
exit "$status"
