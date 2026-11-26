# Lane 4 (agent-performed QC lane) - work spec

AUTHORITY: `/home/ec2-user/nitish_trj/ThanatosCurrentQC/thanatos-qc/SKILL.md` is the sole
authority. READ IT FIRST - at minimum the "Lane 4" section and checks QC-12, QC-14, QC-16.
Follow it exactly. This file only restates the mechanics; SKILL.md wins any conflict.

Bundles live under `/home/ec2-user/nitish_trj/qcinprogress/<uuid>/`.
Output goes under `/home/ec2-user/nitish_trj/qc_runs/<uuid>/`.

## Deliverables, per bundle

### A) `/home/ec2-user/nitish_trj/qc_runs/<uuid>/alignment.json`

A JSON list of objects: `{"id": "<suite/group or rubric/criterion id>", "excerpt": "<verbatim instruction.md quote>"}`

Hard requirements (QC-12 checks these mechanically):
- Every `excerpt` must be a VERBATIM substring of that bundle's `instruction.md`,
  at least 25 characters AND at least 4 words.
- Coverage: every test group/suite id declared in `tests/config.json`, every rubric item,
  and every criterion name in `tests/judge.toml` must appear as an `id`.
- Every explicit instruction ask (bullet/numbered item carrying an obligation verb)
  must be traced by at least one excerpt.
- No excerpt may be reused for more than 3 ids (reuse past 3 is a WARN). Pick the most
  specific quote that actually states the requirement for that id.

### B) `/home/ec2-user/nitish_trj/qc_runs/<uuid>/lane4-review.md`

The four Lane 4 review items, each with an explicit PASS or FAIL verdict and the evidence:
1. **Statement-verifier alignment** - any scored behaviour that requires an identifier,
   exact string, exact count, line number, key ordering, or specific technique that the
   instruction does not state is a FAIL; quote the offending test/criterion.
2. **Ambiguity** - undefined terms, multiple reasonable interpretations, unobservable
   success criteria, references to non-existent files/hosts. Any stated rule whose
   obedience lowers reward is an automatic FAIL.
3. **Partial credit shape** - multiple tests must not all gate on the identical full
   condition; no points for form alone; a one-fault solution should lose roughly one
   fault's worth of reward.
4. **Judge scope** - judge never overrides failing tests, grades only evidence it is
   given, and every criterion is stated in the shipped config (no hidden rules).

End the file with `LANE4: PASS` only if all four are PASS, otherwise `LANE4: FAIL`.

## Method (must do)

- Read SKILL.md Lane 4 + QC-12 before starting.
- Extract ids PROGRAMMATICALLY, never by guessing. `tests/config.json` can be 240 KB:
  inspect its structure first, then list suite/group ids with python3. Parse
  `tests/judge.toml` criterion names with python3 (tomllib via
  `uv run --quiet python -c ...`, or a regex over `name = "..."` inside `[[criterion]]`).
- Read the FULL `instruction.md` (~20 KB) before writing excerpts.
- VERIFY each alignment.json mechanically before finishing:

      uv run --quiet --with harbor==0.24.0 \
        /home/ec2-user/nitish_trj/ThanatosCurrentQC/thanatos-qc/tools/qc_static.py \
        /home/ec2-user/nitish_trj/qcinprogress/<uuid> \
        --corpus /home/ec2-user/nitish_trj/qcinprogress \
        --alignment /home/ec2-user/nitish_trj/qc_runs/<uuid>/alignment.json \
        --json /tmp/lane4check-<uuid>.json

  Then inspect the QC-12 findings in that JSON (finding keys: `check`, `severity`,
  `title`, `detail`) and ITERATE on alignment.json until QC-12 reports no FAIL.
  Record the final QC-12 severities in lane4-review.md.

## Must not do

- NEVER write anything inside `/home/ec2-user/nitish_trj/qcinprogress/<uuid>/`.
  No alignment.json in `tests/`, no edits to any bundle file. Absolute rule.
- Do NOT write `qc_runs/<uuid>/static.json`, `images.json`, `container.json`,
  `oracle.json` or `dynamic.json` - concurrent scripted lanes own those. Use `/tmp`
  for your own check output.
- Do NOT run `qc_images.py`, `qc_container.py`, `qc_oracle.py` or `qc_dynamic.py`.
  Other workers are running those right now; docker contention would corrupt the run.
- Do NOT rubber-stamp. Generic boilerplate quoted for every id defeats the check.
- Do NOT invent instruction text. If a scored requirement genuinely has NO supporting
  instruction text, that is a Lane 4 FAIL: record the id and the scored behaviour in
  lane4-review.md, and use the closest related real quote so coverage still holds.

## Context

Bundle layout: `task.toml`, `instruction.md`,
`tests/{test.sh,config.json,judge.toml,reward.toml,test_outputs.py,Dockerfile}`,
`solution/{TRUTH.md,fix.patch,solve.sh}`, `environment/Dockerfile`, `trajectories/`.

These are code-migration tasks for Harbor 0.24: an agent migrates a repo from a source
stack to a target stack. `tests/config.json` declares the hidden test groups (ids +
targets), `tests/judge.toml` declares LLM rubric criteria, `tests/reward.toml` blends
them (typically test_outputs 0.8 / judge 0.2).

Known-good reference bundle:
`/home/ec2-user/nitish_trj/ThanatosCurrentQC/GoldenTask/7035333c-d9a3-530d-89f4-4ff9e95e6f36`
Prior-round accepted alignment files (same format, other bundles), read one for house style:
`/home/ec2-user/nitish_trj/qced_task/qc-out/*-alignment.json`

## Report back

Per bundle: number of alignment entries, final QC-12 severity, LANE4 verdict, and any
FAIL reasons.
