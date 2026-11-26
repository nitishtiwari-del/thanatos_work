# THANATOS QC — re-verification run on `qced_task`

You are running the THANATOS QC kit over a folder of **18 task bundles that have already been
through one full QC cycle**. Your job is to re-verify them independently and report what you find.
Do not take the previous run's conclusions on trust — re-derive them.

---

## 1. Paths

| What | Where |
|---|---|
| Bundles to QC (**you may read; do not edit**) | `/Users/user/Desktop/qc_task/qced_task/<uuid>/` — 18 dirs |
| QC kit (**READ-ONLY**) | `/Users/user/Desktop/qc_task/ThanatosCurrentQC/` |
| QC spec — read in full first | `/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/SKILL.md` |
| Ready-made runner | `/Users/user/Desktop/qc_task/qced_task/run-qc.sh` |
| Your output | `/Users/user/Desktop/qc_task/qced_task/runs/` and `logs/` |
| Previous cycle's evidence (**read-only reference**) | `/Users/user/Desktop/qc_task/qc-nitish/reports/` |
| Original untouched corpus (**STRICTLY READ-ONLY, DO NOT TOUCH**) | `/Users/user/Desktop/qc_task/thanatos-stage-1/` |

---

## 2. Absolute rules

1. **Never write, edit, delete or run `git` inside `thanatos-stage-1/` or `ThanatosCurrentQC/`.**
   `thanatos-stage-1` is a git repo pinned at HEAD `4166756e5a58814b2011014eab4ee8877082ed7f`
   with a clean working tree. Verify it is still clean when you finish.
2. Inside `qced_task/` you may create `runs/`, `logs/` and report files. **Do not modify the 18
   bundle directories** unless the user explicitly asks you to fix something.
3. **Diagnosis only** unless the user asks for fixes.
4. **Do not run the docker lanes** (Lane 2 container, Lane 2.5 oracle, Lane 3 dynamic) unless the
   user explicitly asks. They pull/build multi-GB images. Default scope is Lane 1 + Lane 1.5 + Lane 4.
   Because of this, **the kit's formal verdict will be `INCOMPLETE` for every bundle with no FAIL** —
   say so plainly in your report rather than calling anything ACCEPT.

---

## 3. How to run it

```bash
cd /Users/user/Desktop/qc_task/qced_task
./run-qc.sh 4          # 4 parallel workers; ~2 minutes for all 18
```

This runs, per bundle:

- **Lane 1** `qc_static.py <bundle> --corpus /Users/user/Desktop/qc_task/qced_task --json runs/<uuid>/static.json`
- **Lane 1.5** `qc_images.py <bundle> --no-pull --no-build --json runs/<uuid>/images.json`

Two invocation details that matter — do not "fix" them:

- **`--corpus` points at `qced_task` itself.** QC-20's originality scan compares each bundle against
  the others in the corpus. If you point `--corpus` at a tree that also contains a copy of the same
  bundle (e.g. `thanatos-stage-1`), QC-20 compares a bundle against itself and emits a spurious
  `fix.patch is byte-identical to another bundle's gold solution (duplicate task)` **FAIL**.
- **No `--alignment` flag is needed.** Every bundle ships its own `tests/alignment.json`, which is
  the kit's default lookup path, so QC-12 resolves automatically.

Generate the HTML view with the kit's own tool:

```bash
uv run /Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools/qc_report.py \
  runs -o report.html --title "qced_task re-verification"
```

---

## 4. What is in the folder and why

18 bundles = **4 that passed QC untouched** + **14 that had MINOR issues and have been fixed**.
Five further fixed bundles (`d549ebd1`, `dc7b9706`, `ec828fec`, `ffdafdc7`, `a234b8c6`) were **removed from this folder** because their environment image was never published, so `[environment].docker_image` cannot be digest-pinned. They are not part of this QC cycle.
The 12 bundles with MAJOR issues were deliberately excluded and are still only in `thanatos-stage-1/`.

Fixes already applied to the 19 (all inside `qced_task`, never in the original corpus):

| Check | Bundles | What was changed |
|---|---|---|
| QC-24 | 6 | Deleted the stray `repository_test_policy` duplicate from `[metadata]` in `task.toml`; `[verifier]` already carried the correct value |
| QC-24 | 1 (`b150988d`) | Added `api.openai.com` to `allowed_hosts` in **both** `[verifier]` and `[verifier.environment]` — the judge model is `openai/...` but the allowlist only had `api.anthropic.com` |
| QC-25 | 4 | Raised `[verifier].timeout_sec` so `install + build + timeout + 600s judge allowance` fits inside it with ≥20% headroom, rather than cutting the authors' per-phase budgets |
| QC-25 | 8 | `tests/test_outputs.py`: added an `_outcomes_error` slot so a raised measurement error is cached and re-raised, instead of re-running the whole suite for every group. Success path byte-identical |

---

## 5. Expected result — and the 2 bundles that still FAIL

Re-running QC should reproduce this. **If your numbers differ, trust your run and investigate.**

**16 bundles with zero FAILs** (WARN-only):
`ca45c542` `e0f71b30` `f8103526` `fcd40aa1` `ce0a7ac2` `db8eab36` `deeb1431` `e215e851`
`e79a935a` `ebf3426c` `ff2a1ad6` `8f073cd5` `b150988d` `85f71294` `ac8cd243` `d1d907d7`

**2 bundles that still carry a FAIL**, with the reason — both were adjudicated heuristic false positives last cycle, and neither is fixable by editing the bundle:

| uuid prefix | FAIL | Status |
|---|---|---|
| `dd6206ee` | QC-26 ×3 | Previously adjudicated a **heuristic false positive**: the hidden tests are a standalone `module conformance` Go module that imports nothing from the workspace and drives the servers as black-box binaries over stdio. The flagged "reference-only symbols" are the Go keyword `func`, `sort.Strings`, `syscall.Credential.Groups`, the MCP method string `initialize`, and locally-defined `jsonPosition`/`hex4`. **Re-check this yourself.** |
| `9092cf91` | QC-28 | Previously adjudicated a **false positive**: QC-28 substring-scans the delivered rollout's `verifier/reward-details.json`, and `ParseError` appears there only inside the judge's own prose about a Rust `Result<_, ParseError>`. That rollout's `verifier-output.txt` is 15 bytes reading `reward: 0.5733`. **Re-check this yourself.** |

---

## 6. Known kit heuristic limitations (verify, don't assume)

These were established last cycle with file:line evidence. Re-confirm before repeating them.

1. **QC-25 "no per-test timeout"** fires even when `tests/config.json` has a real
   `runner.case_timeout_seconds`. The scan only recognises pytest-timeout, `--blame-hang`,
   `go test -timeout`, jest `testTimeout` and surefire timeouts.
2. **QC-26 cannot see the original repository.** Its reference-only test excludes symbols found under
   `environment/workspace/`, but these bundles bake the source repo into the environment image and
   ship no `environment/workspace/`. So any name the *original project* already defined looks
   "reference-only" — which is why framework API names like `to_representation`, `hotp`,
   `has_object_permission` and `paginate_queryset` were flagged.
3. **QC-10's accepted guard evidence is a single-line regex**
   (`--noconftest|-p\s*no:\w+|…|conftest[^\n]*unlink|…`), so a correct multi-line conftest-removal
   loop is invisible to it.
4. **QC-20's originality sub-checks only run when `--corpus` is supplied**, and they will compare a
   bundle against itself if the corpus contains a copy of it.

---

## 7. Severity and triage vocabulary

Kit severities: **FAIL** = deterministic breach of reward integrity / isolation / reproducibility /
schema+reward contract — blocks delivery. **WARN** = quality risk or heuristic; **each WARN needs a
written waiver in your report**. **INFO** = advisory.

Kit verdicts: `REJECT` if any FAIL; `INCOMPLETE` if no FAIL but a required lane did not run;
`ACCEPT_WITH_WARNINGS` if WARN-only with waivers; `ACCEPT` if clean.

Report each bundle in one of three buckets, and remember **the original tasker who authored the
bundle owns every fix** — the reviewer is not the remediation owner:

- **ACCEPTED** — no FAIL, every WARN waived in writing.
- **MINOR** — repairable from the bundle alone with no knowledge of author intent. Give exact
  file, exact line, exact replacement text.
- **MAJOR** — needs the author's domain knowledge or a rebuild of their environment image. Write
  the message to the author: what is broken, where, why it blocks, what they must change.

---

## 8. Lane 4 (agent review) — you must still do this by hand

Lane 1 and 1.5 are scripted; **Lane 4 is yours**. Per bundle, produce four judgements:

1. **Statement ↔ verifier alignment (4.1)** — every graded group and judge criterion must trace to
   real text in `instruction.md`. `tests/alignment.json` already exists and passes mechanically;
   your job is to judge whether each mapping is *semantically honest*, and to flag any graded id
   with no id-specific statement support.
2. **Ambiguity (4.2)** — could a competent engineer read `instruction.md`, work honestly, and still
   fail for a reason never stated? Quote the text, or say explicitly "not stated anywhere".
3. **Partial-credit shape (4.3)** — read `tests/reward.toml` plus the grading flow. Does partial
   work earn graded credit? Name every all-or-nothing cliff and say whether the instruction
   discloses it.
4. **Judge scope (4.4)** — does `tests/judge.toml` grade only what the instruction asked? Flag any
   criterion demanding something unstated, duplicating the deterministic groups, or asking the judge
   whether tests pass.

Useful cross-check: each bundle ships a delivered rollout at
`trajectories/*/run_*/verifier/reward.json` plus `reward-details.json`. A non-zero reward with
per-criterion detail is strong evidence the pipeline really grades; a near-zero reward with a
high judge score points at a reward-design or environment problem.

---

## 9. Deliverable

Write `qced_task/qc-report.md` containing:

- Run timestamp, lanes run and **lanes NOT run**, and the explicit note that the kit's formal
  verdict is `INCOMPLETE` for every bundle where the docker lanes did not run.
- A summary table: bucket → count → uuids.
- A table of kit verdict vs your triage, with a column explaining any difference.
- Per bundle: every FAIL and WARN with check id, title, `file:line` and what it means; the four
  Lane 4 judgements; a written waiver for each WARN; and the exact action.
- An integrity section: `thanatos-stage-1` HEAD before/after, `git status --porcelain` empty, and
  confirmation you wrote nothing outside `qced_task/`.

Then generate the HTML view with `qc_report.py` as shown in section 3.

---

## 10. Start sequence

1. Read `ThanatosCurrentQC/thanatos-qc/SKILL.md` in full.
2. Record `git -C /Users/user/Desktop/qc_task/thanatos-stage-1 rev-parse HEAD` and
   `git status --porcelain` as your integrity baseline.
3. Run `./run-qc.sh 4`.
4. Parse every finding out of `runs/*/static.json` and `runs/*/images.json` — note the finding key
   is **`check`** (e.g. `"QC-01"`), not `id`.
5. Adjudicate every FAIL and every heuristic WARN against the actual files before bucketing it.
   Quote `file:line`. Do not accept or dismiss a finding without evidence.
6. Do Lane 4 for all 18 bundles.
7. Write `qc-report.md` + the HTML, print the path, and stop.

---

## AMENDMENT — 2026-10-28 (supersedes rules 2, 3 and 4 above)

Issued by the user mid-run, verbatim: *"edit and prompt and do the remaining lanes in the batches plan and execute and then give me a verdict for how many tasks are accepted or failed ... if they have the minor issue fixed it and proceed i need to completed the qc"*, naming lanes 2, 2.5 and 3 explicitly.

Scope changes, all confined to `qced_task/`:

1. **Docker lanes are now IN scope.** Lane 2 (`qc_container.py`, QC-C0…C7), Lane 2.5 (`qc_oracle.py`, QC-O0…O3) and Lane 3 (`qc_dynamic.py`, QC-D0…D9) are to be run for all 18 bundles. Rule 4's prohibition no longer applies, so `INCOMPLETE` is no longer the expected formal verdict — bundles may now reach `ACCEPT`/`ACCEPT_WITH_WARNINGS`.
2. **Bundle edits are now permitted** for MINOR-bucket repairs only. Rule 2's "do not modify the 18 bundle dirs" is lifted to that extent.
3. **Remediation is now in scope.** Rule 3's "diagnosis only" is lifted for MINOR issues.

Unchanged and still absolute: **rule 1** — nothing is ever written, edited, deleted or `git`-ed inside `thanatos-stage-1/` or `ThanatosCurrentQC/`. `thanatos-stage-1` stays pinned at `4166756e5a58814b2011014eab4ee8877082ed7f` with a clean tree, re-verified at finish.

Runner scripts added for this amendment, all writing only into `qced_task/runs/` and `qced_task/logs/`:
`run-docker-lanes.sh` (one bundle, one or more docker lanes, with a disk guard and targeted image removal), `sweep-docker.sh` (one lane across all 18, sequential), `chain-docker.sh` (lane 2 → 2.5 → 3 unattended), `gapfill-docker.sh` (retries only bundle/lane pairs whose JSON is missing).

Note on the shared Docker daemon: this host also runs a buildkit builder, a local registry and containers for other thanatos uuids belonging to concurrent work. The runners therefore remove **only** the specific digest they pulled themselves and never issue a blanket `docker container prune` or `docker image prune`.
