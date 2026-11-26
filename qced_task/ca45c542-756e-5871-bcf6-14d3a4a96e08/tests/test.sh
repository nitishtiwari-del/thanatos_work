#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/grading-facts.json" "$logs/behaviour-summary.json"

# An absent migration (no Cargo package with Rust sources at the root of the delivery) scores 0 without the judge.
if [ ! -f "$workspace/Cargo.toml" ] \
   || ! find "$workspace" -name '*.rs' -not -path '*/target/*' -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge and agent credentials never reach the delivered build or program (the collector starts both).
credentials=()
for var in $(compgen -e); do
  case "$var" in
    ANTHROPIC*|OPENAI*) credentials+=(-u "$var") ;;
  esac
done
if ! env "${credentials[@]}" GRADER_LOGS="$logs" python3 -I "$tests_dir/test_outputs.py" --collect \
     >> "$logs/verifier-output.txt" 2>&1; then
  echo "fact collector failed: verifier error" | tee -a "$logs/verifier-output.txt"
  exit 1
fi

scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  mkdir -p "$diff_root/original" "$diff_root/final"
  tar -C "$original" --exclude=.git -cf - . | tar -C "$diff_root/original" -xf -
  tar -C "$workspace" --exclude=.git --exclude=target -cf - . | tar -C "$diff_root/final" -xf -
  # Files that are not hand-written code stay out of the judge's evidence on both sides and are only listed at the
  # top of changes.diff: lockfiles, test data, generated files, minified or vendored files and files over 256 KiB.
  # Deleted files are only named.
  python3 -I - "$diff_root" > "$diff_root/omitted.txt" <<'PY'
import pathlib, re, sys
root = pathlib.Path(sys.argv[1])
LOCKS = {"Cargo.lock", "uv.lock", "poetry.lock", "Pipfile.lock"}
GENERATED = re.compile(rb"Code generated .*DO NOT EDIT|@generated")


def reason(rel, data):
    if rel.name in LOCKS or rel.name.endswith(".lock"):
        return "lockfile"
    if rel.parts[:2] == ("tests", "data") or {"testdata", "fixtures"} & set(rel.parts[:-1]):
        return "test data"
    if "vendor" in rel.parts[:-1]:
        return "vendored"
    if GENERATED.search(data[:2048]):
        return "generated"
    if len(data) > 8192 and len(data) / (data.count(b"\n") + 1) > 400:
        return "minified or vendored"
    if len(data) > 256 * 1024:
        return "over 256 KiB"
    return None


files = {}
for side in ("original", "final"):
    for path in (root / side).rglob("*"):
        if path.is_file() and not path.is_symlink():
            files.setdefault(path.relative_to(root / side), {})[side] = path
for rel in sorted(files):
    sides = {side: path.read_bytes() for side, path in files[rel].items()}
    why = next(filter(None, (reason(rel, data) for data in sides.values())), None)
    if why is None:
        continue
    for path in files[rel].values():
        path.unlink()
    if len(sides) == 2 and sides["original"] == sides["final"]:
        continue
    state = "added" if "original" not in sides else "deleted" if "final" not in sides else "changed"
    print(f"#   {rel} ({why}, {state}, {len(sides.get('final', sides.get('original')))} bytes)")
PY
  {
    if [ -s "$diff_root/omitted.txt" ]; then
      echo "# Left out of this diff (not hand-written code):"
      cat "$diff_root/omitted.txt"
      echo
    fi
    (cd "$diff_root" && git diff --no-index --no-color --irreversible-delete --unified=2 --patch original final)
  } > "$diff_root/changes.diff"
  # Two lines of context; file headers name repository paths (a/<path>, b/<path>) without index lines; deleted files
  # are listed once at the top instead of one header each.
  python3 -I - "$diff_root/changes.diff" /tmp/judge/changes.diff <<'PY'
import pathlib, re, sys
src, dest = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
SIDE = re.compile(rb"(?<![^ \"])([ab]/)?(?:original|final)/")
preamble, *sections = re.split(rb"(?m)^(?=diff --git )", src.read_bytes())
kept, deleted = [], []
for section in sections:
    lines = section.splitlines(keepends=True)
    body = next((i for i, line in enumerate(lines) if line.startswith((b"@@", b"Binary files"))), len(lines))
    head = [SIDE.sub(lambda m: m.group(1) or b"", line) for line in lines[:body]
            if not line.startswith((b"index ", b"new file mode 100644"))]
    if any(line.startswith(b"deleted file mode") for line in head):
        name = re.match(rb"diff --git a/(.*) b/\1$", head[0].rstrip(b"\n"))
        deleted.append(name.group(1) if name else head[0].rstrip(b"\n"))
        continue
    kept.append(b"".join(head + lines[body:]))
if deleted:
    preamble += b"# Deleted from the original (contents not shown):\n" + b"".join(b"#   " + p + b"\n" for p in deleted) + b"\n"
dest.write_bytes(preamble + b"".join(kept))
PY
  diff_status=$?
  rm -rf "$diff_root"
  if [ "$diff_status" -ne 0 ] || [ ! -f /tmp/judge/changes.diff ]; then
    echo "verifier fault: judge evidence changes.diff was not written" | tee -a "$logs/verifier-output.txt"
    rm -rf "$scoring_dir"
    exit 1
  fi
  # rewardkit hands the judge "[skipped: file too large]" for evidence over 1 MiB: never grade blind.
  evidence_bytes="$(stat -c %s /tmp/judge/changes.diff)"
  if [ "$evidence_bytes" -gt 1048576 ]; then
    echo "verifier fault: judge evidence changes.diff is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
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

GRADER_LOGS="$logs" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
