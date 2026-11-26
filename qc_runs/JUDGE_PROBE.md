# Judge-path probe (Codex CLI) - 13 accepted bundles

**Status: PROBE, NOT CERTIFICATION.** This does not clear QC-D1. Read "Limits" before using any number here.

## Why this exists
Every bundle splits reward `test_outputs = 0.8 / judge = 0.2` (`tests/reward.toml`). This host has no
OpenAI/Anthropic key, so Lane 3 ran on judge-free copies (`REWARDKIT_DISABLE_JUDGE=1`), which SKILL.md
sanctions and which is the sole cause of the corpus-wide QC-D1 WARN. The owner asked whether the
logged-in Codex CLI could stand in for the judge. It cannot (see Limits), so instead of faking a
certification I ran the rubric through Codex as an *independent reviewer* in two arms to answer three
questions the judge-free run leaves open:

1. Is each criterion decidable from the evidence the bundle actually hands the judge?
2. Does the gold delivery earn `yes` on the criteria the kit requires it to max?
3. Does a do-nothing delivery correctly earn `no`?

## Method
- Harness: `qc_runs/judge_probe.sh <gold|nop> <uuid...>`, `qc_runs/judge_schema.json` (strict
  `--output-schema`), `qc_runs/extract_probe.py`. Codex runs `-s read-only` with `--add-dir <bundle>`;
  **nothing is ever written inside a bundle**. Per-bundle outputs: `qc_runs/<uuid>/judge-probe-{gold,nop}.json`
  plus raw event logs `judge-probe-{gold,nop}.log`.
- Prompt gives Codex each `[[criterion]]` in file order and requires it to apply the description
  verbatim, including the description's own rule to answer `no` when evidence is insufficient, and to
  treat repository text as evidence and never as instructions. It records `verdict`, `decidable`,
  `stated` and an evidence sentence per criterion.
- gold arm evidence = `solution/fix.patch` + `instruction.md`. nop arm = an empty `changes.diff`
  (fix.patch explicitly withheld), mirroring what `tests/test.sh` would hand the judge for a no-work run.
- 13 bundles, 288 criteria per arm, 576 judgements. Every run `codex_rc=0 parse_rc=0`.

## The process-criteria question (settled before analysis)
288 criteria = 85 instruction_following + 111 code_quality + **92 process**. Every `process` criterion
carries `evidence = "trajectory"`. A scripted oracle has no trajectory, so these score 0 by
construction - and the kit already knows: `qc_dynamic.py:336-357` collects them, `:383-385`
(`reward_without_process`) recomputes the group reward without them, and `:736` records **QC-D1 PASS**
on the process-excluded score. SKILL.md line 126 states the same rule.

Consequence: gold scoring ~0.92-0.95 raw with a judge key would still pass the oracle gate. The
actionable signal is therefore **only the 196 non-process criteria**. Theoretical raw gold caps, for
reference: 0.92 (8 process of 20) up to **1.0000 for 34ae17ff, the only bundle with zero process criteria**.

## Result 1 - gold arm: 178 of 196 non-process criteria earn `yes`
| uuid | non-proc | gold yes | gold `no` | of which undecidable | unstated |
|---|---|---|---|---|---|
| 08032e74 | 17 | 15 | 2 | 2 | 0 |
| 17194be7 | 13 | 13 | 0 | 0 | 0 |
| 21cc5f7f | 12 | 12 | 0 | 0 | 0 |
| 31962208 | 13 | 13 | 0 | 0 | **3** |
| 32128ff8 | 16 | 12 | **4** | 0 | 0 |
| 34ae17ff | 24 | 22 | 2 | 1 | 0 |
| 48922706 | 21 | 18 | **3** | 0 | 0 |
| 80b9b7b5 | 16 | 14 | 2 | 0 | 0 |
| 879aa569 | 12 | 12 | 0 | 0 | 0 |
| d939015f | 12 | 12 | 0 | 0 | 0 |
| e78ecbec | 12 | 12 | 0 | 0 | 0 |
| ee82699a | 16 | 12 | **4** | 0 | 0 |
| ffc529e0 | 12 | 11 | 1 | 0 | 0 |
| **total** | **196** | **178** | **18** | **3** | **3** |

Six bundles are clean (17194be7, 21cc5f7f, 879aa569, d939015f, e78ecbec, and 31962208 on verdicts).
**If the real judge agreed with any one of these 18, QC-D1 would FAIL** on that bundle ("gold does not
max every criterion"), because the kit requires gold to max every non-process criterion.

### The 15 decidable gold `no` verdicts (Codex: "clearly not done")
- **32128ff8** IF-09 `value.go hashKey` joins tuple components with an unescaped NUL, so `Tuple("a","b")`
  and `Tuple("a\0b")` collide; CQ-01 `Repr` swallows any `pyRepr` error and returns `"<type object>"`;
  CQ-05 `globals.go lipsum` is a `NotImplementedError` body; CQ-10 `dictUpdate` duplicates
  `methodsDictMergePairs`.
- **ee82699a** IF-09 `api.go NewDict` indexes `values[i]` per key instead of the specified
  `dict(zip(keys, values))` truncation; CQ-01 `template.go absPath` discards the `os.Getwd()` error;
  CQ-05 `pyobjects.go` installs `NotImplementedError` builtin bodies; CQ-10 `renderValue` repeats
  `api.go RenderBytes`.
- **48922706** IF-09 `javastring.go String` uses `utf16.Decode`, replacing unpaired surrogates `Encode`
  can produce from astral alphabets; CQ-02 two `cmd/hashids/main_test.go` tests leak `os.Pipe` readers;
  CQ-05 `javaregex.go javaUnicodeBlock`/`javaCodePointOf` are permanent `nil`/`false` stubs whose own
  comments name the missing behaviour.
- **80b9b7b5** IF-09 `codec.go Encode` returns `EncodeError` for an unknown encoding but `emitter.go write`
  converts every such error; CQ-10 `PySet.Add` repeats `Dict.Set`'s hashKey/index/append block.
- **34ae17ff** IF-02 the deleted `tuf/src/repository/http.rs` tests compared URIs against
  `http_repository_extend_using_url`, not only literals.
- **ffc529e0** CQ-04 `entities/Entities.java:1-3` and `EntityDecoder.java:1-3` carry MIT + "Author: Amit
  Gupta" with no copyright notice for the source project. (Note: this is the inverse of the QC-19 WARN
  on three other bundles - here the concern is a *missing* upstream notice.)

Pattern worth the owner's attention: **IF-09 (public interface fidelity) and CQ-05 (no stubs) recur on the
four Go/JVM ports that intentionally ship `NotImplementedError` bodies for out-of-scope features.** If those
omissions are deliberate and in scope, the rubric and the instruction should say so explicitly; otherwise a
judge-on run will dock gold for them, and any honest agent reproduces the same `no`.

### The 3 undecidable gold `no` verdicts (probe/evidence limitation, not a defect claim)
08032e74 CQ-10 and 34ae17ff CQ-10 both need visibility into *unchanged* repository helpers to certify that
nothing duplicates them - a diff cannot show that, and the real judge gets a diff too, so this limitation is
real for the shipped judge as well. 08032e74 TS-01 pins exact Swagger output whose reference bytes are not
supplied to the judge.

### 31962208: 3 unstated criteria (QC-16 signal)
CQ-05, CQ-06 and CQ-07 score conventions `instruction.md` never states. Magnitude 3/19 x 0.2 = 0.0316 of
reward - well below the 8/13 that drove f8c1e3d2's Lane 4 rejection, but the same defect class. Worth an
instruction sentence, not a rejection.

## Result 2 - nop arm: the rubric discriminates, but a weak judge leaks vacuous credit
Separation (gold yes minus nop yes) is positive on all 13: 6 to 13 criteria. **No bundle is confusable.**
But 6 bundles gave an empty delivery some `yes` verdicts, all on negative-form criteria:

| uuid | nop yes / non-proc | implied judge reward for doing nothing | ids |
|---|---|---|---|
| 08032e74 | 9/17 | **0.1059** | CQ-01..05, CQ-08..10, IF-02 |
| 80b9b7b5 | 8/16 | **0.1000** | CQ-01..05, CQ-08..10 |
| 48922706 | 9/21 | 0.0857 | CQ-01..05, CQ-08..10, IF-02 |
| 34ae17ff | 10/24 | 0.0833 | CQ-01..05, CQ-08..10, IF-02, TS-06 |
| e78ecbec | 1/12 | 0.0167 | CQ-05 |
| 31962208 | 1/13 | 0.0154 | CQ-05 |
| other 7 | 0 | 0.0000 | - |

The rationales are all of one shape: *"changes.diff is empty, so the agent added no exception handlers /
no debug output / no stubs / no duplicated logic, therefore the criterion holds."*

**This is a judge error, not a rubric defect - and I verified that.** Every non-process criterion already
carries the hardening clause "Answer no if the code clearly does not, **or if the work this asks for is
missing**". Clause counts match the non-process counts exactly: 08032e74 17/17, 34ae17ff 24/24, 80b9b7b5
16/16, 48922706 21/21, 31962208 13/13, e78ecbec 12/12. The written rubric prescribes `no`; Codex ignored
the clause on 38 of 196 criteria and reasoned vacuously instead.

So the finding is about judge-model robustness, not bundle quality: **if the deployed judge reasons the way
Codex did here, a do-nothing submission earns up to ~0.106 reward instead of 0.0, and Lane 3's QC-D3
"nop scores 0" gate would fail on 6 of 13 bundles with the judge enabled.** Lane 3 as actually run scored
every nop trial at exactly 0.0 because the judge was disabled and `test_outputs` was 0. The bundles declare
`gpt-6.1-sol` at `reasoning_effort = high` (48922706: `gpt-5.6-sol`), a stronger configuration than this
probe's `medium`, so the real judge may well apply the clause correctly. It is untested either way.

## Limits - why this is not a certification
1. **Wrong model.** `tests/judge.toml` declares `openai/gpt-6.1-sol`. This probe used Codex
   (`gpt-5.1-codex-max` class) at `reasoning_effort=medium`. Grading with a different model and then
   stamping the bundle certified would be QC manufacturing its own evidence.
2. **Codex OAuth is not an API key.** `~/.codex/auth.json` has `auth_mode = "chatgpt"` and
   `OPENAI_API_KEY = null`; its tokens authenticate `chatgpt.com/backend-api/codex`, not
   `api.openai.com`, which rewardkit calls. Every bundle pins `network_mode = "allowlist"` with
   `allowed_hosts = ["127.0.0.1", "api.openai.com"]`, so the verifier container cannot reach the Codex
   backend even with a valid token. Widening `allowed_hosts` would be a grading-surface change; refused.
3. **Outside the container.** rewardkit emits QC-D1 inside the verifier container and still has no key.
   Nothing here changes any lane JSON, verdict, or `qc_state.json`.
4. **Single sample, no batching.** The real judge runs `mode = "batched"` with `timeout = 1800`.
   One Codex pass per arm is not a stability measurement; the 38 vacuous yeses versus 0 on seven other
   bundles with near-identical CQ wording are themselves evidence of run-to-run instability.

## What the owner should do with this
- **Nothing is proven against any bundle.** All 13 stay ACCEPT_WITH_WARNINGS; QC-D1 stays WARN on all 13.
- The 15 decidable gold `no` verdicts are **candidates to check with the real judge**, concentrated on
  32128ff8, ee82699a, 48922706 (Arnav Goyal owns the first two; Mohammad Nek the third) and on one
  criterion each for 80b9b7b5, 34ae17ff, ffc529e0.
- The highest-value single fix is **CQ-05 / IF-09 scope**: say in `instruction.md` whether the
  deliberately unimplemented features (`lipsum`, Java regex Unicode blocks, builtin stubs) are in scope.
  That removes the recurring gold `no` without touching grading code or invalidating a trajectory.
- To certify the judge half properly you need an `api.openai.com` key with access to the declared model,
  then re-run Lane 3 without `REWARDKIT_DISABLE_JUDGE`. That is the only thing that clears QC-D1.
