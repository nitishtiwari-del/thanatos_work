#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (HTTP conformance groups) + judge.toml (LLM rubric), blended
# by reward.toml. REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs).
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
build_dir=/tmp/chhoto-delivery
bin_dir=/tmp/chhoto-delivery-bin
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

absent() {
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent ($1): reward 0.0" | tee -a "$logs/verifier-output.txt"
  exit 0
}

# An absent migration scores 0 without the judge: nothing delivered, no Go module in backend/, a delivery
# that does not build offline, or a program that carries, embeds or calls Rust code or the original.
if [ ! -d "$workspace" ] || [ -z "$(ls -A "$workspace" 2>/dev/null)" ]; then
  absent "empty submission"
fi
if [ ! -f "$workspace/backend/go.mod" ] || [ -z "$(find "$workspace/backend" -name '*.go' -print -quit)" ]; then
  absent "no Go module in backend/"
fi

rm -rf "$build_dir" "$bin_dir"
mkdir -p "$build_dir" "$bin_dir"
tar -C "$workspace" --exclude=.git --exclude=target --exclude='._*' --exclude=.DS_Store -cf - . | tar -C "$build_dir" -xf -
mkdir -p "$build_dir/.home" "$build_dir/.out" "$build_dir/.gocache"
chown -R 1000:1000 "$build_dir"
# Every Rust program links paths of the Rust standard library sources; a Go source file cannot hold one
# by accident. One anywhere in the delivery is a carried Rust program.
rust_marker='/rustc/[0-9a-f]{40}/library/'
if LC_ALL=C grep -rlaE --exclude-dir=.home --exclude-dir=.gocache -- "$rust_marker" "$build_dir" >/dev/null 2>&1; then
  absent "the delivery carries a Rust program"
fi
# The marker above is linked into a COMPILED Rust program; Rust SOURCE carries no such marker, so a
# vendored copy of the original tree passes that check untouched. instruction.md states "No Rust code,
# Rust toolchain or copy of the original program may remain part of the server" and scores a delivery
# that "carries, embeds or runs the original program or other Rust code" at 0, so look for the source
# and the Cargo manifests by name across the whole delivery (.git aside), not just inside backend/.
rust_source="$(find "$workspace" -name .git -prune -o \
  \( -name '*.rs' -o -name 'Cargo.toml' -o -name 'Cargo.lock' \) -print -quit 2>/dev/null)"
if [ -n "$rust_source" ]; then
  absent "the delivery carries Rust source (${rust_source#"$workspace"/})"
fi
# The delivery is built as an unprivileged user, offline, without the judge's credentials or endpoint.
# The Rust command names come first on its PATH and record any call.
env -i PATH=/opt/rust-trap/bin:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin HOME="$build_dir/.home" \
  GOPATH=/go GOMODCACHE=/go/pkg/mod GOCACHE="$build_dir/.gocache" GOTOOLCHAIN=local GOFLAGS=-mod=mod \
  GOPROXY=file:///go/pkg/mod/cache/download GOSUMDB=off \
  timeout 1500 setpriv --reuid=1000 --regid=1000 --clear-groups -- \
  bash -c 'cd "$1/backend" && go build -o "$1/.out/server" .' _ "$build_dir" > "$logs/build.log" 2>&1
if [ ! -x "$build_dir/.out/server" ]; then
  absent "the delivered backend/ does not build offline; see build.log"
fi
if LC_ALL=C grep -qaE -- "$rust_marker" "$build_dir/.out/server"; then
  absent "the built program embeds a Rust program"
fi
if [ -n "$(ls -A /var/lib/rust-trap 2>/dev/null)" ]; then
  absent "the build called the Rust toolchain"
fi
# The server runs from its own directory; the delivered tree is closed to it while the cases run.
install -m 755 "$build_dir/.out/server" "$bin_dir/server"
chown -R root:root "$build_dir"
chmod -R go-rwx "$build_dir"

# The QC kit's judge-free trials export this placeholder key; they score behaviour only.
if [ "${OPENAI_API_KEY:-}" = "judge-disabled" ]; then
  REWARDKIT_DISABLE_JUDGE=1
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
    tar -C "$src" --exclude=.git --exclude=target --exclude=vendor --exclude=go.sum --exclude=Cargo.lock \
      --exclude='._*' --exclude=.DS_Store --exclude=node_modules --exclude=frontend --exclude=site --exclude=docs \
      -cf - . | tar -C "$diff_root/$side" -xf -
    # Lockfiles: path and line count only; their bodies are generated.
    # The note below is prose the judge is told comes from the verifier, so a path that reaches it must
    # not be able to add lines to it. Read the paths NUL-delimited and print a name only when it is
    # plainly safe on one line; anything else is reported without its name. The prune list matches the
    # tar exclusions above, so a lockfile cannot ride in under frontend/, docs/ or site/ either.
    (cd "$src" && find . \( -name .git -o -name target -o -name vendor -o -name node_modules \
         -o -name frontend -o -name docs -o -name site \) -prune -o \
       \( -name go.sum -o -name Cargo.lock \) -type f -print0) |
      while IFS= read -r -d '' lock; do
        lock=${lock#./}
        lines="$(wc -l < "$src/$lock" | tr -d ' ')"
        case $lock in
          *[!A-Za-z0-9._/-]*) printf 'path-withheld-unsafe-characters\t%s\n' "$lines" ;;
          *)                  printf '%s\t%s\n' "$lock" "$lines" ;;
        esac
      done | sort > "$diff_root/$side.locks"
  done
  # The evidence starts with a note on the lockfiles, then the stat summary and the patch. The unchanged
  # frontend, docs and site are left out, and deleted files are listed in the stat summary without their
  # old bodies, so the judge reads what the agent wrote.
  evidence=/tmp/judge/changes.diff
  {
    echo "Verifier note (not part of the repository): lockfiles are not shown below; their state is:"
    join -t "$(printf '\t')" -a 1 -a 2 -e - -o 0,1.2,2.2 "$diff_root/original.locks" "$diff_root/final.locks" |
      while IFS="$(printf '\t')" read -r lock before after; do
        if [ "$before" = - ]; then echo "  $lock: added ($after lines)"
        elif [ "$after" = - ]; then echo "  $lock: deleted ($before lines)"
        else echo "  $lock: present before ($before lines) and after ($after lines)"; fi
      done
    echo
    (cd "$diff_root" && git diff --no-index --no-color --stat=200 original final
     git diff --no-index --no-color --diff-filter=d --patch original final)
  } > "$evidence"
  rm -rf "$diff_root"
  evidence_bytes="$(stat -c %s "$evidence")"
  if [ "$evidence_bytes" -gt 1048576 ]; then
    echo "verifier fault: judge evidence ${evidence#/tmp/judge/} is $evidence_bytes bytes, over rewardkit's 1 MiB limit" \
      | tee -a "$logs/verifier-output.txt"
    exit 1
  fi
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

# harbor-rewardkit==0.2.3, hash-locked into /opt/rewardkit by tests/Dockerfile. test_outputs.py runs the
# built server as uid 1000 without the judge's variables; only rewardkit keeps them.
CHHOTO_GRADER_DIR="$tests_dir" CHHOTO_DELIVERY_BIN="$bin_dir/server" \
  /opt/rewardkit/venv/bin/rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee -a "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"
# The Rust commands are first on the replay's PATH too: a call from the running server is a delegation.
if [ -n "$(ls -A /var/lib/rust-trap 2>/dev/null)" ]; then
  absent "the program called the Rust toolchain"
fi
exit "$status"
