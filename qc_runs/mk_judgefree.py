#!/usr/bin/env python3
"""Rewrite a copied bundle's task.toml so Lane 3 can run without a judge key.

SKILL.md Lane 3: "Without a judge key, run on a bundle copy with the judge
disabled and report the result as JUDGE-FREE (QC-D1 WARN)."

tests/test.sh honours REWARDKIT_DISABLE_JUDGE=1 (reward = test_outputs only),
so the copy sets that in [verifier.env] and drops the API-key passthrough that
would otherwise resolve to an empty string and fail judge auth.
"""
import re
import sys
from pathlib import Path

KEY = 'REWARDKIT_DISABLE_JUDGE = "1"'
SECRET = re.compile(r'^\s*(OPENAI_API_KEY|ANTHROPIC_API_KEY|GOOGLE_API_KEY|GEMINI_API_KEY)\s*=')

path = Path(sys.argv[1]) / "task.toml"
lines = path.read_text().splitlines()
out, in_env, placed = [], False, False
for line in lines:
    stripped = line.strip()
    if stripped.startswith("["):
        if in_env and not placed:
            out.append(KEY)
            placed = True
        in_env = stripped == "[verifier.env]"
        out.append(line)
        if in_env:
            out.append(KEY)
            placed = True
        continue
    if in_env and SECRET.match(line):
        continue
    out.append(line)
if not placed:
    out += ["", "[verifier.env]", KEY]
path.write_text("\n".join(out) + "\n")
print(f"judge-free task.toml written: {path}")
