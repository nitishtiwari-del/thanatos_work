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

# The target stack is Flask: /opt/legacy-trap shadows the Django runtime entry points so a graded
# run that shells out to the old runtime records the call and exits 127 instead of appearing to work.
export PATH="/opt/legacy-trap:$PATH"

# An absent migration scores 0 without the judge, so an untouched repository earns no rubric credit.
absent="$(python3 - "$tests_dir/config.json" "$workspace" <<'PY'
import json, os, pathlib, re, sys
config = json.loads(pathlib.Path(sys.argv[1]).read_text())
workspace = pathlib.Path(sys.argv[2])
if not workspace.is_dir() or not any(workspace.iterdir()):
    print("empty submission"); sys.exit()
for rule in config.get("absent_when", []):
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

# A delivery that keeps the pre-migration Django package alive anywhere in the tree has not
# migrated, even where nothing imports the surviving copy. The absent_when rules above only read
# the five top-level paths, so without this scan such a delivery reaches the judge and collects
# the full 0.2 rubric share on a diff that looks like a correct port. Same patterns, same matching
# and same owned-file skip as _legacy_leftovers in test_outputs.py, which zeroes the behaviour
# half; running it here zeroes the whole reward and skips the judge.
DJANGO_IMPORT = re.compile(r"(?m)^\s*(?:from|import)\s+(?:django|social_django)\b")
patterns = [pattern[:-3] if pattern.endswith("/**") else pattern
            for pattern in (config.get("legacy_patterns") or [])]
if patterns:
    owned = set(config.get("files") or ())

    def matches(relative, pattern):
        return (relative == pattern or relative.startswith(pattern + "/")
                or relative.endswith("/" + pattern) or ("/" + pattern + "/") in relative)

    for directory, subdirectories, names in os.walk(workspace, followlinks=False):
        subdirectories[:] = [name for name in subdirectories
                             if name not in (".git", "__pycache__")
                             and not (pathlib.Path(directory) / name).is_symlink()]
        entries = [(name, False) for name in sorted(names)]
        entries += [(name, True) for name in sorted(subdirectories)]
        for name, is_directory in entries:
            path = pathlib.Path(directory) / name
            relative = path.relative_to(workspace).as_posix()
            if relative in owned:
                continue
            for pattern in patterns:
                if matches(relative, pattern):
                    print(f"Django-era module survives the migration: {relative}"); sys.exit()
            if not is_directory and name.endswith(".py") \
                    and DJANGO_IMPORT.search(path.read_text(errors="replace")):
                print(f"Django-era import survives the migration: {relative}"); sys.exit()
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
    tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=bin --exclude=obj --exclude=TestResults --exclude='._*' -cf - . | tar -C "$diff_root/$side" -xf -
  done
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch original final > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  # A diff past 1 MiB overflows the judge context, so the rubric would score noise: fail as a
  # verifier fault (exit 1, no reward.json) rather than publish a reward the judge could not earn.
  evidence_bytes="$(wc -c < /tmp/judge/changes.diff)"
  if [ "$evidence_bytes" -gt 1048576 ]; then
    echo "verifier fault: judge evidence /tmp/judge/changes.diff is $evidence_bytes bytes, over the 1048576 byte cap" \
      | tee -a "$logs/verifier-output.txt" >&2
    exit 1
  fi
  # No agent-authored text enters judge context: every criterion in judge.toml is answered from
  # changes.diff alone, so the agent trajectory is neither declared as a judge input nor staged
  # here. Nothing the agent container can write can reach the judge.
fi

# harbor-rewardkit==0.2.3, warmed into UV_CACHE_DIR by tests/Dockerfile; --offline keeps grading
# hermetic, so the pin cannot drift and a missing network cannot turn into a silent reward change.
uvx --offline --from harbor-rewardkit==0.2.3 rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
