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

# An absent migration scores 0 without the judge: no package.json at the repository root or no JavaScript source.
if [ ! -f "$workspace/package.json" ] \
   || ! find "$workspace" \( -path "$workspace/.git" -o -path "$workspace/node_modules" \) -prune -o -name '*.js' -print -quit 2>/dev/null | grep -q .; then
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
    tar -C "$src" --exclude=.git --exclude=./node_modules -cf - . | tar -C "$diff_root/$side" -xf -
    # Lockfiles, test data, fixtures, generated tables (files marked "@generated" near their top) and single files
    # over 100 KB (data tables) stay out of the judge's evidence; their presence is listed instead.
    while IFS= read -r -d '' f; do
      echo "${f#"$diff_root/$side/"}" >> "$diff_root/generated-$side.txt"
      rm -f "$f"
    done < <(find "$diff_root/$side" -type f \( -name 'package-lock.json' -o -path '*/fixtures/*' -o -size +100k \) -print0)
    while IFS= read -r -d '' f; do
      if head -c 4096 "$f" | grep -q '@generated'; then
        echo "${f#"$diff_root/$side/"}" >> "$diff_root/generated-$side.txt"
        rm -f "$f"
      fi
    done < <(find "$diff_root/$side" -type f \( -name '*.js' -o -name '*.json' \) -print0)
  done
  # Deleted files are listed by name only; added and changed files are shown in full. The deleted upstream test files
  # go to original-tests.txt in full, so the ported Node.js tests can be compared with them.
  (cd "$diff_root" && git diff --no-index --no-color --stat original final > /tmp/judge/changes.diff
   git diff --no-index --no-color --diff-filter=d --patch original final >> /tmp/judge/changes.diff
   : > /tmp/judge/original-tests.txt
   for f in $(cd original && find tests -name 'test_*.py' 2>/dev/null | sort); do
     [ -e "final/$f" ] || printf '=== %s ===\n%s\n' "$f" "$(cat "original/$f")" >> /tmp/judge/original-tests.txt
   done
   for side in original final; do
     if [ -f "generated-$side.txt" ]; then
       printf '\n# Generated files, test data and fixtures (%s side, not shown):\n' "$side" >> /tmp/judge/changes.diff
       sort "generated-$side.txt" >> /tmp/judge/changes.diff
     fi
   done)
  rm -rf "$diff_root"
  for evidence in /tmp/judge/changes.diff /tmp/judge/original-tests.txt; do
    size=$(wc -c < "$evidence")
    if [ "$size" -gt 1048576 ]; then
      echo "verifier fault: judge evidence $evidence is $size bytes, over the 1 MiB rewardkit limit" | tee "$logs/verifier-output.txt"
      rm -rf "$scoring_dir"
      exit 1
    fi
  done
  if [ -s /logs/agent/trajectory.json ]; then
    cp /logs/agent/trajectory.json /tmp/judge/trajectory.json
  else
    echo '{"schema_version": "ATIF-v1.4", "session_id": "unavailable", "agent": {"name": "unavailable", "version": "0"}, "steps": []}' \
      > /tmp/judge/trajectory.json
  fi
fi

rm -f /var/log/csvkit-trap/calls.log
env "${judge_env[@]}" uvx --offline --from 'harbor-rewardkit==0.2.3' rewardkit "$scoring_dir" \
  --workspace "$workspace" --output "$logs/reward.json" 2>&1 | tee "$logs/verifier-output.txt"
status=${PIPESTATUS[0]}
rm -rf "$scoring_dir"

# Calls into a Python runtime or the original's tools (recorded by the PATH traps) are kept for review;
# test_outputs.py has already failed every behaviour group for them.
if [ -s /var/log/csvkit-trap/calls.log ]; then
  cp /var/log/csvkit-trap/calls.log "$logs/delegation-calls.log"
fi
exit "$status"
