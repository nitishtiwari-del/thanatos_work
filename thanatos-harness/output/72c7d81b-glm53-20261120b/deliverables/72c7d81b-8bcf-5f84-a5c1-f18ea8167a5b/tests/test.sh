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
absent="$(python3 -I - "$tests_dir/config.json" "$workspace" <<'PY'
import json, os, pathlib, re, sys
config = json.loads(pathlib.Path(sys.argv[1]).read_text())
workspace = pathlib.Path(sys.argv[2])
if not workspace.is_dir() or not any(workspace.iterdir()):
    print("empty submission"); sys.exit()
owned = {pathlib.PurePosixPath(p).as_posix() for p in config.get("files", {})}


def tree_matches(suffix, regex):
    """Any non-verifier file with this suffix, anywhere in the delivery, matching regex."""
    pattern = re.compile(regex, re.MULTILINE)
    for root, dirs, names in os.walk(workspace, followlinks=False):
        dirs[:] = [d for d in dirs if d != ".git" and not os.path.islink(os.path.join(root, d))]
        for name in names:
            if not name.endswith(suffix):
                continue
            path = pathlib.Path(root) / name
            if path.relative_to(workspace).as_posix() in owned or path.is_symlink():
                continue
            try:
                text = path.read_text(errors="replace")
            except OSError:
                continue
            if pattern.search(text):
                return True
    return False


for rule in config.get("absent_when", []):
    if "tree_suffix" in rule:
        if tree_matches(rule["tree_suffix"], rule["regex"]):
            print(rule["reason"]); sys.exit()
        continue
    if "glob" in rule:
        matched = any(workspace.glob(rule["glob"]))
        if matched if rule.get("present_is_absent", False) else not matched:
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
  cp "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  for side in original final; do
    src="$original"; [ "$side" = final ] && src="$workspace"
    mkdir -p "$diff_root/$side"
    tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=bin --exclude=obj --exclude=TestResults --exclude='._*' -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  # The trajectory is harness-supplied evidence. When the harness recorded steps the rubric is
  # graded whole; when it did not (a scripted replay has no trajectory) the trajectory criteria
  # have no evidence to read, so they are dropped instead of being forced to "no" against a stub.
  if python3 -I - /logs/agent/trajectory.json <<'PY'
import json, pathlib, sys
path = pathlib.Path(sys.argv[1])
try:
    steps = json.loads(path.read_text()).get("steps") or []
except (OSError, ValueError, AttributeError):
    steps = []
sys.exit(0 if steps else 1)
PY
  then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
    cp "$tests_dir/judge.toml" "$scoring_dir/"
  else
    rm -f /tmp/judge/trajectory.json
    python3 -I - "$tests_dir/judge.toml" "$scoring_dir/judge.toml" <<'PY'
import pathlib, re, sys
src = pathlib.Path(sys.argv[1]).read_text()
blocks = re.split(r"(?m)^\[\[criterion\]\]$", src)
header, blocks, tail = blocks[0], blocks[1:], ""
if not blocks:
    raise SystemExit("judge.toml declares no criteria")
# Sections after the last criterion (e.g. [scoring]) stay at the end of the file.
following = re.search(r"(?m)^\[(?!\[)[^]]+\]$", blocks[-1])
if following:
    blocks[-1], tail = blocks[-1][: following.start()], blocks[-1][following.start() :]
header = re.sub(r"(?m)^[ \t]*atif-trajectory[ \t]*=.*\n", "", header)
kept = [b for b in blocks if 'evidence = "trajectory"' not in b]
if not kept:
    raise SystemExit("every judge criterion needs the trajectory; nothing left to grade")
pathlib.Path(sys.argv[2]).write_text(header + "".join("[[criterion]]" + b for b in kept) + tail)
print(f"no harness trajectory: grading {len(kept)} of {len(blocks)} judge criteria", file=sys.stderr)
PY
    if [ $? -ne 0 ]; then
      echo "judge.toml filter failed" | tee "$logs/verifier-output.txt"
      rm -rf "$scoring_dir"
      exit 1
    fi
  fi
fi

# harbor-rewardkit==0.2.3, hash-locked into /opt/rewardkit by tests/Dockerfile.
/opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
