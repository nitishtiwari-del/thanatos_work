#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (hidden test groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit.
absent="$(python3 - "$tests_dir/config.json" "$workspace" <<'PY'
import json, pathlib, re, sys
config = json.loads(pathlib.Path(sys.argv[1]).read_text())
workspace = pathlib.Path(sys.argv[2])
if not workspace.is_dir() or not any(workspace.iterdir()):
    print("empty submission"); sys.exit()
for rule in config.get("absent_when", []):
    if "glob" in rule:
        if not any(workspace.glob(rule["glob"])):
            print(rule["reason"]); sys.exit()
        continue
    target = workspace / rule["path"]
    if not target.is_file():
        if rule.get("missing_is_absent", False):
            print(rule["reason"]); sys.exit()
        continue
    if "regex" in rule and re.search(rule["regex"], target.read_text(errors="replace"), re.MULTILINE):
        print(rule["reason"]); sys.exit()
PY
)"
if [ -n "$absent" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent ($absent): reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# instruction.md requires the Python tooling to be gone and no .py file to remain. A delivery that still carries
# it has not migrated, and test_outputs.py already fails every group for it. The judge grades a diff, which cannot
# show a source file that was restored at its original path (it matches the original, so it produces no hunk), so
# without this gate such a delivery still collects the rubric's share of the reward. Score it 0 and skip the judge.
survivor="$(python3 - "$tests_dir/config.json" "$workspace" <<'PY'
import json, pathlib, sys
config = json.loads(pathlib.Path(sys.argv[1]).read_text())
workspace = pathlib.Path(sys.argv[2])
rule = config.get("legacy_survival") or {}
basenames = set(rule.get("basenames") or [])
suffixes = tuple(rule.get("suffixes") or [])
excluded = set(rule.get("exclude_dirs") or [])
for path in sorted(workspace.rglob("*")):
    if not path.is_file() and not path.is_symlink():
        continue
    relative = path.relative_to(workspace)
    if excluded.intersection(relative.parts[:-1]):
        continue
    if path.name in basenames or (suffixes and path.name.endswith(suffixes)):
        print(relative.as_posix())
        sys.exit()
PY
)"
if [ -n "$survivor" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "source stack survived ($survivor): reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  for side in original final; do
    src="$original"; [ "$side" = final ] && src="$workspace"
    mkdir -p "$diff_root/$side"
    tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=target --exclude='._*' -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# harbor-rewardkit==0.2.3, hash-locked into /opt/rewardkit by tests/Dockerfile.
/opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
