#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (behaviour groups) + judge.toml (LLM rubric), blended by reward.toml.
# REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/pymd/src}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json" "$logs/grading-facts.json" "$logs/grading-summary.json"
export PYTHONDONTWRITEBYTECODE=1
# The judge's credentials and endpoint are never handed to delivered code; only rewardkit gets them back.
judge_env=()
for v in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do [ -n "${!v:-}" ] && judge_env+=("$v=${!v}"); done
unset $(env | grep -oE '^(ANTHROPIC|OPENAI)[A-Za-z0-9_]*' | tr '\n' ' ') 2>/dev/null

# The agent may write owner-only files: make the delivered copy readable before any grading step reads it.
if [ -d "$workspace" ]; then
  chmod -R a+rX "$workspace"
fi

# An absent migration scores 0 without the judge: no Cargo package with Rust sources at the root here; a
# markdown binary that does not build or that hands the work to Python is the collector's exit 10 below. Python
# files left in the tree are not an absent migration; the judge's criteria cover them.
if [ ! -f "$workspace/Cargo.toml" ] \
   || [ -z "$(find "$workspace" -path "$workspace/target" -prune -o -name '*.rs' -print -quit 2>/dev/null)" ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: no Rust package at the root: reward 0.0" | tee "$logs/verifier-output.txt"
  exit 0
fi

# Judge evidence is taken before any delivered code runs.
scoring_dir="$(mktemp -d)"
cp "$tests_dir/test_outputs.py" "$tests_dir/config.json" "$scoring_dir/"
if [ "${REWARDKIT_DISABLE_JUDGE:-0}" != "1" ]; then
  cp "$tests_dir/judge.toml" "$tests_dir/reward.toml" "$scoring_dir/"
  mkdir -p /tmp/judge
  diff_root="$(mktemp -d)"
  for side in original final; do
    src="$original"; [ "$side" = final ] && src="$workspace"
    mkdir -p "$diff_root/$side"
    tar -C "$src" --exclude=./target --exclude=.git -cf - . | tar -C "$diff_root/$side" -xf -
  done
  # Files that are not hand-written code stay out of the judge's evidence on both sides and are only listed at the
  # top of changes.diff: lockfiles, test data (fixtures and the non-code case files under tests/), generated files and
  # files over 256 KiB. Deleted files are only named.
  python3 -I - "$diff_root" > "$diff_root/omitted.txt" <<'PY'
import pathlib, re, sys
root = pathlib.Path(sys.argv[1])
LOCKS = {"Cargo.lock"}
DATA_DIRS = {"testdata", "fixtures"}
GENERATED = re.compile(rb"Code generated .*DO NOT EDIT|@generated|[Dd]o not edit by hand")


def reason(rel, data):
    if rel.name in LOCKS or rel.name.endswith(".lock"):
        return "lockfile"
    if DATA_DIRS & set(rel.parts[:-1]) or (rel.parts[0] == "tests" and rel.suffix not in (".rs", ".py")):
        return "test data"
    if GENERATED.search(data[:2048]):
        return "generated"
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
  # are listed once at the top. rewardkit reads at most 1 MiB per evidence file, so a larger diff becomes the
  # directory changes.diff/ of parts of the same diff, cut at file boundaries and read in name order.
  rm -rf /tmp/judge/changes.diff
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
sections = [preamble] + kept
data = b"".join(sections)
if len(data) <= 1024 * 1024:
    dest.write_bytes(data)
    sys.exit()
parts = [b""]
for section in sections:
    if parts[-1] and len(parts[-1]) + len(section) > 768 * 1024:
        parts.append(b"")
    parts[-1] += section
dest.mkdir()
for i, part in enumerate(parts, 1):
    head = f"# changes.diff, part {i} of {len(parts)}: the parts together are one diff.\n".encode()
    (dest / f"part-{i:02d}.diff").write_bytes(head + part)
PY
  split_status=$?
  rm -rf "$diff_root"
  if [ "$split_status" -ne 0 ] || [ ! -e /tmp/judge/changes.diff ]; then
    echo "verifier fault: judge evidence changes.diff was not written" | tee -a "$logs/verifier-output.txt"
    rm -rf "$scoring_dir"
    exit 1
  fi
  # rewardkit hands the judge "[skipped: file too large]" for evidence over 1 MiB: never grade blind.
  while IFS= read -r -d '' evidence; do
    evidence_bytes="$(stat -c %s "$evidence")"
    if [ "$evidence_bytes" -gt 1048576 ]; then
      echo "verifier fault: judge evidence ${evidence#/tmp/judge/} is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
        | tee -a "$logs/verifier-output.txt"
      rm -rf "$scoring_dir"
      exit 1
    fi
  done < <(find /tmp/judge/changes.diff -type f -print0)
  # Harbor collects the agent's logs next to the verifier's (the agent directory beside $logs).
  agent_trajectory="${logs%/verifier}/agent/trajectory.json"
  if [ -s "$agent_trajectory" ]; then
    cp "$agent_trajectory" /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# Build the delivery and run every case once; RewardKit then reads the recorded facts. Exit 10 is an absent
# migration, scored 0 without the judge: the markdown binary does not build, a Python trap recorded a call during
# the build or the cases (Python command names on PATH, the task image's /opt/original/bin, executables carrying a
# Python interpreter in the delivery), or the binary embeds a Python interpreter.
GRADER_LOGS="$logs" python3 -I "$tests_dir/test_outputs.py" --collect >> "$logs/verifier-output.txt" 2>&1
status=$?
if [ "$status" -eq 10 ]; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent (no buildable markdown binary, or the work handed to Python): reward 0.0" \
    | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 0
elif [ "$status" -ne 0 ]; then
  echo "fact collector failed: verifier error" | tee -a "$logs/verifier-output.txt"
  rm -rf "$scoring_dir"
  exit 1
fi

env "${judge_env[@]}" GRADER_LOGS="$logs" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
exit "$status"
