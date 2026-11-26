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
    if "present_glob" in rule:
        # A legacy artefact surviving anywhere means the source stack is still in the tree, even
        # when the canonical path was migrated correctly (e.g. the original vendored into a subdir).
        # Dependency and build directories are skipped: matches there are not agent-authored source.
        # The list is config-driven so a profile whose own runner prunes nothing can narrow it
        # and have both gates agree; otherwise a legacy tree under dist/ clears this gate.
        # Keep this block free of apostrophes: an unmatched quote breaks the enclosing $( ) parse.
        skip = set(config.get("legacy_skip_dirs", ["node_modules", ".git", "build", "dist"]))
        for hit in workspace.glob(rule["present_glob"]):
            if set(hit.relative_to(workspace).parts) & skip:
                continue
            if hit.is_file():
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
  cp "$tests_dir/instruction.md" /tmp/judge/instruction.md
  diff_root="$(mktemp -d)"
  for side in original final; do
    src="$original"; [ "$side" = final ] && src="$workspace"
    mkdir -p "$diff_root/$side"
    tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=bin --exclude=obj --exclude=TestResults --exclude='._*' --exclude=vendor --exclude=testdata --exclude='*.gz' -cf - . | tar -C "$diff_root/$side" -xf -
  done
  # A deleted file keeps its header and its --stat line but not its old text: a migration deletes
  # the whole source tree, and rewardkit skips evidence over 1 MiB.
  (cd "$diff_root" && git diff --no-index --no-color --stat --patch --irreversible-delete original final \
    > /tmp/judge/changes.diff)
  rm -rf "$diff_root"
  evidence=/tmp/judge/changes.diff
  evidence_bytes="$(stat -c %s "$evidence")"
  if [ "$evidence_bytes" -gt 1048576 ]; then
    omitted="$(cd "$workspace" && find . -type f -size +65536c -not -path './.git/*' -printf '%P\t%s\n' | sort)"
    large_excludes=()
    while IFS="$(printf '\t')" read -r path size; do
      [ -n "$path" ] && large_excludes+=("--exclude=./$path")
    done <<EOF_OMITTED
$omitted
EOF_OMITTED
    diff_root="$(mktemp -d)"
    for side in original final; do
      src="$original"; [ "$side" = final ] && src="$workspace"
      mkdir -p "$diff_root/$side"
      tar -C "$src" --exclude=.git --exclude=__pycache__ --exclude=.pytest_cache --exclude=.venv --exclude=venv --exclude=node_modules --exclude=bin --exclude=obj --exclude=TestResults --exclude='._*' --exclude=vendor --exclude=testdata --exclude='*.gz' "${large_excludes[@]}" -cf - . | tar -C "$diff_root/$side" -xf -
    done
    {
      echo "# Evidence trimmed to fit rewardkit's 1 MiB limit: these files of the final tree are over 64 KiB"
      echo "# and are listed (path, bytes), not diffed:"
      printf '%s\n' "$omitted" | sed 's/^/#   /'
      (cd "$diff_root" && git diff --no-index --no-color --stat --patch --irreversible-delete original final)
    } > "$evidence.full"
    rm -rf "$diff_root"
    if [ "$(stat -c %s "$evidence.full")" -gt 1000000 ]; then
      head -c 1000000 "$evidence.full" | sed '$d' > "$evidence"
      echo "# [evidence cut at about 1,000,000 bytes]" >> "$evidence"
    else
      cp "$evidence.full" "$evidence"
    fi
    rm -f "$evidence.full"
    echo "judge evidence was $evidence_bytes bytes; trimmed to $(stat -c %s "$evidence") bytes" \
      | tee -a "$logs/verifier-output.txt"
  fi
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

# The runner can also find an absent migration, when a run-time trap fires. Same rule as the gate above: no rubric credit.
if [ "$status" = 0 ] && python3 - "$logs/native-summary.json" <<'PY'
import json, sys
try:
    sys.exit(0 if json.load(open(sys.argv[1])).get("classification") == "migration_absent" else 1)
except (OSError, ValueError):
    sys.exit(1)
PY
then
  rm -f "$logs/reward-details.json"
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (the run-time gate): reward 0.0" | tee -a "$logs/verifier-output.txt"
fi
exit "$status"
