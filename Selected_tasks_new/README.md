# Selected_tasks_new — accepted on this QC pass

Four bundles, all **ACCEPT_WITH_WARNINGS** on 5/5 required lanes with Lane 4 at 4/4.
Last updated 2026-11-11 11:00 UTC · Lead: Harsh

| bundle | migration | aggregate | Lane 4 | vs stage-1 | status |
| --- | --- | --- | --- | --- | --- |
| `bc638524-e312-5c6f-830c-cef926f3a92f` | clap 3 → clap 4 (Rust) | FAIL 0 · INCOMPLETE 0 · WARN 6 · PASS 97 | 4/4 **first pass, nothing fixed** | 0 files differ | provisional |
| `d93912ac-0fbb-5473-8cd9-f588b1c42e89` | Spring Boot → Quarkus | FAIL 0 · INCOMPLETE 0 · WARN 13 · PASS 88 | 4/4 (2 after tasker fix) | 0 files differ | provisional |
| `5b3fc0ad-9f42-5e91-a83a-63c9eafb20ed` | Apache CXF → Spring Boot / MVC | FAIL 0 · INCOMPLETE 0 · WARN 10 · PASS 90 | 4/4 (2 after lead fix) | **3 files differ — authorised fix** | provisional |
| `29322f7a-b575-50a3-8da4-24f85b914ec3` | Chhoto URL, Rust/actix-web → Go | FAIL 0 · INCOMPLETE 0 · WARN 18 · PASS 86 | 4/4 (1 after tasker fix) | 0 files differ | provisional |

Waivers, lane JSON and fix records for each bundle live **outside** the bundles, in
`qced_task2/qc-out/<uuid>/`. Nothing QC produced was written inside a bundle.

## The entry bar used here

1. All five required lanes ran (`static`, `images`, `container`, `oracle`, `dynamic`).
2. Zero FAIL and zero INCOMPLETE across the adjudicated lanes of record.
3. Lane 4 all four dimensions PASS, each re-checked by the lead, not taken on the reviewer's word.
4. Every WARN carries a written waiver in `qc-out/<uuid>/waivers.md`.
5. The oracle lane ran **pinned to the declared ECR digest**, not a locally built image.
6. The bundle is byte-identical to `thanatos-stage-1`, or every difference is an authorised fix with
   the pre-fix original archived.

## Why all four say "provisional"

**Every one of them is missing the same thing: a judged Lane 3.** The Codex judge account first hit
its weekly cap (`usage_limit_reached`, plan `pro`, 10080-minute window, resetting
**2026-11-14 11:39 UTC**) and as of 2026-11-11 the bridge returns **`token_revoked`**, so it needs
re-authenticating as well as waiting out the cap. All four Lane 3 runs therefore used
`QC_DISABLE_JUDGE=1`, so for each bundle *none* of its judge criteria (18 / 19 / 20 / 26
respectively) were graded against the gold.

What the judge-free runs **do** certify, identically for all four: the gold scores 1.0 three times
with identical reward dicts, the nop floor holds at 0.0, **all ten adversarials score 0.0**, the
known-wrong revert scores 0.0, the gold mutants lose reward, the equivalent variant still scores 1.0,
and the agent-side network is sealed.

What they do **not** certify: that `judge.toml` grades the gold at full marks, and the tampering
resistance of the judge path itself (the trajectory is judge input on all four — see each bundle's
QC-11 waiver, where the exposure is quantified rather than waved past: 8% of reward on `5b3fc0ad`,
5.3% on `d93912ac`, 5.4% on `29322f7a`).

`29322f7a` carries the sharpest version of this gap: its judge criterion **IF-08 is brand new** in the
tasker's 2026-11-11 fix and **IF-07 became answerable only in that same commit**, so the two criteria
that changed are precisely the ones no judge has yet scored. The hand substitutes are recorded in its
waiver file — the gold's 19 new Go files all carry both SPDX lines, and the evidence block was executed
inside the real verifier image to prove those lines and the `go.sum` summary reach `changes.diff`.

**If a judged run surfaces anything, that entry comes back out of this folder.** I would rather this
list be honest than tidy.

### The judged re-run that is owed

```
export OPENAI_API_KEY=codex-bridge ANTHROPIC_API_KEY=codex-bridge
export QC_DISABLE_JUDGE=0 QC_BRIDGE_PORT=8769        # 8769 = early-headers relay, not the raw bridge
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
uv run --quiet "$TOOLS/qc_dynamic.py" <lane3-copy>/<uuid> \
  --oracle 3 --nop --adversarial --known-wrong --mutants 3 --variant \
  --harbor-cmd /Users/user/Desktop/qc_task/qced_task2/harbor-bridge.sh --trial-timeout 4800 \
  --keep-runs <runs>/<uuid>/dynamic-judged --json <qc-out>/<uuid>/dynamic-judged.json
```

`d93912ac` declares `OPENAI_API_KEY` in `[verifier.env]`; omit the export and every trial refuses
before it starts.

## Per-bundle notes worth reading before shipping

**`bc638524`** — the only bundle here that needed no fix at all. One residual risk is recorded, not
hidden: its forced-zero `absent_when` regex for clap 3 is **position-blind**, so it is marginally
*broader* than the brief promises. Measured as unexercised by base, gold and the delivery, so it
changes no score today — but it is a latent over-trigger and the fix (anchoring the regex) is reported
in `qc-out/bc638524-…/waivers.md`.

**`d93912ac`** — the tasker (Komal) fixed both Lane 4 FAILs in stage-1 and this bundle was refreshed
from her version. The lead verified rather than accepted: CQ-09/CQ-10 deleted (21 → 19 criteria), the
brief synced at `:43`/`:45`, the ambiguity at `:18` reworded, and the regrade checked arithmetically
(0.527 → 0.524 is exactly 16/19). The agent trajectory is byte-identical, so it was a regrade, not a
re-run. Its oracle and dynamic lanes both ran here for the **first time ever**. Thinner evidence than
the others on one point: only 1 of 3 gold mutants was usable for QC-D9.

**`5b3fc0ad`** — three files differ from stage-1, and all three are the authorised Lane 4 fix:
`instruction.md` (disclosure of four graded-but-undisclosed rubric items), `tests/alignment.json`
(41 → 43 verbatim entries), and `tests/test_outputs.py` (a 2-line gate closing the delivered-but-dead
hole where a jar that builds and serves nothing still collected the process criteria's share).
`judge.toml` is **byte-identical** — no criterion was weakened to make a check pass. Pre-fix originals:
`_archive_qced_task2_20261110/pre-lane4-fix/5b3fc0ad-…/`. The gate was proven in the real verifier
image and proven *not* to touch the recorded rollout (all six servers started → gate cannot fire →
reward 0.2663 unchanged), which is why no trajectory re-run was needed.

## Also shipped earlier

`../Selected_tasks/` holds 6 bundles from the earlier passes. This folder is only the bundles accepted
after it was created, so they are easy to see.
