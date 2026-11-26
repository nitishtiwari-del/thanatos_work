#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (hidden test groups) + judge.toml (LLM rubric), blended by reward.toml.
# Diff-only variant (spec.judge.diff_only): the judge reads /tmp/judge/changes.diff and nothing else.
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
import fnmatch
def _rel_excluded(rel, pattern):
    if pattern.endswith("/**"):
        base = pattern[:-3]
        return rel == base or rel.startswith(base + "/")
    return fnmatch.fnmatch(rel, pattern)
for rule in config.get("absent_when", []):
    if "content_glob" in rule:
        exclude = rule.get("exclude", []) or []
        for p in workspace.glob(rule["content_glob"]):
            if not p.is_file():
                continue
            rel = p.relative_to(workspace).as_posix()
            if any(_rel_excluded(rel, pat) for pat in exclude):
                continue
            if re.search(rule["regex"], p.read_text(errors="replace"), re.MULTILINE):
                print(rule["reason"]); sys.exit()
        continue
    if "present_glob" in rule:
        exclude = rule.get("exclude", []) or []
        for p in workspace.glob(rule["present_glob"]):
            if not p.is_file():
                continue
            rel = p.relative_to(workspace).as_posix()
            if any(_rel_excluded(rel, pat) for pat in exclude):
                continue
            print(rule["reason"]); sys.exit()
        continue
    if "glob" in rule:
        if not any(workspace.glob(rule["glob"])):
            print(rule["reason"]); sys.exit()
        continue
    target = workspace / rule["path"]
    if not target.is_file():
        if rule.get("missing_is_absent", False):
            print(rule["reason"]); sys.exit()
        continue
    if re.search(rule["regex"], target.read_text(errors="replace"), re.MULTILINE):
        print(rule["reason"]); sys.exit()
PY
)"
if [ -n "$absent" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent ($absent): reward 0.0" | tee "$logs/verifier-output.txt"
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
    tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=bin --exclude=obj --exclude=TestResults --exclude='._*' --exclude=target --exclude=Cargo.lock -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
fi

# harbor-rewardkit==0.2.3, hash-locked into /opt/rewardkit by tests/Dockerfile.
/opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
