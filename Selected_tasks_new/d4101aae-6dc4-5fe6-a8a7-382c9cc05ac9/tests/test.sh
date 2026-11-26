#!/bin/bash
# Harbor RewardKit verifier: test_outputs.py (recorded-corpus behaviour groups) + judge.toml (LLM rubric), blended by
# reward.toml. REWARDKIT_DISABLE_JUDGE=1 scores behaviour only (reward = test_outputs), for runs without a judge key.
set -uo pipefail

tests_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
workspace="${TASK_WORKSPACE:-/workspace}"
original="${TASK_ORIGINAL:-/opt/original}"
logs=/logs/verifier
mkdir -p "$logs"
rm -f "$logs/reward.json" "$logs/reward-details.json"

# The judge endpoint is kept for rewardkit only; delivered processes never see model credentials.
judge_env=()
for name in OPENAI_API_KEY OPENAI_BASE_URL OPENAI_API_BASE; do [ -n "${!name:-}" ] && judge_env+=("$name=${!name}"); done
for name in $(compgen -e | grep -E '^(ANTHROPIC|OPENAI)' || true); do unset "$name"; done

# Agent-written files may be private to the agent's user; the graders read them as root and as uid 1000.
chmod -R a+rX "$workspace" 2>/dev/null || true

# An absent migration scores 0 without the judge: no package.json at the repository root, no bin/bump-my-version.js
# or no JavaScript source.
if [ ! -f "$workspace/package.json" ] || [ ! -f "$workspace/bin/bump-my-version.js" ] \
   || ! find "$workspace" \( -path "$workspace/.git" -o -path "$workspace/node_modules" \) -prune -o \
        -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.cjs' \) -print -quit 2>/dev/null | grep -q .; then
  echo '{"reward": 0.0}' > "$logs/reward.json"
  echo "migration absent: reward 0.0" | tee "$logs/verifier-output.txt"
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
    tar -C "$src" --exclude=.git --exclude=node_modules -cf - . | tar -C "$diff_root/$side" -xf -
    # Lockfiles, test fixtures and documentation assets stay out of the judge's evidence; their presence is listed.
    while IFS= read -r -d '' f; do
      echo "${f#"$diff_root/$side/"}" >> "$diff_root/omitted-$side.txt"
      rm -f "$f"
    done < <(find "$diff_root/$side" -type f \( -name 'uv.lock' -o -name 'package-lock.json' -o -path '*/fixtures/*' \
               -o -path '*/docs/assets/*' -o -name 'CHANGELOG.md' -o -name '*.svg' -o -name '*.png' \) -print0)
  done
  # Deleted files are listed by name only; added and changed files are shown in full.
  (cd "$diff_root" && git diff --no-index --no-color --stat=200,150 original final > /tmp/judge/changes.diff
   git diff --no-index --no-color --diff-filter=d --patch original final >> /tmp/judge/changes.diff
   for side in original final; do
     if [ -f "omitted-$side.txt" ]; then
       printf '\n# Lockfiles, fixtures and assets (%s side, not shown):\n' "$side" >> /tmp/judge/changes.diff
       sort "omitted-$side.txt" >> /tmp/judge/changes.diff
     fi
   done)
  rm -rf "$diff_root"
  # A large port keeps the evidence under the rewardkit limit: each file's patch is cut after 350 lines, with a marker.
  if [ "$(wc -c < /tmp/judge/changes.diff)" -gt 800000 ]; then
    awk -v max=350 '/^diff --git /{body = 0; n = 0; cut = 0} /^@@ /{body = 1}
      body && /^[-+ ]/ {n++; if (n > max) {if (!cut) {print "[... rest of this file not shown in the judge evidence ...]"; cut = 1} next}}
      {print}' /tmp/judge/changes.diff > /tmp/judge/changes.cut && mv /tmp/judge/changes.cut /tmp/judge/changes.diff
  fi
  size=$(wc -c < /tmp/judge/changes.diff)
  if [ "$size" -gt 1048576 ]; then
    echo "verifier fault: judge evidence is $size bytes, over the 1 MiB rewardkit limit" | tee "$logs/verifier-output.txt"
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

env "${judge_env[@]}" uvx --offline -c /opt/rewardkit-lock.txt --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"

# Calls into a Python interpreter (recorded by the PATH traps) are kept for review; test_outputs.py has already
# failed every behaviour group for them.
if [ -s /var/log/bmv-trap/calls.log ]; then
  cp /var/log/bmv-trap/calls.log "$logs/delegation-calls.log"
fi
exit "$status"
