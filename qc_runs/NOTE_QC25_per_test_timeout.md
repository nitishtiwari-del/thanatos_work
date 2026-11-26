# QC-25: no per-test timeout in the grading command

**To:** Arnav Goyal <arnav.goyal@ethara.ai>
**From:** QC (thanatos-qc kit, Lane 1 static/fairness)
**Bundles:** `32128ff8-cdc3-552c-854d-ad6c11c70bcb` (jinja python->go),
`80b9b7b5-10be-550b-92b9-ec363e8618a4` (pyyaml python->go),
`ee82699a-2cb9-528c-8e8f-97e1cededfc9` (chameleon python->go)
**Severity:** WARN. All three bundles are **ACCEPT_WITH_WARNINGS** and nothing here blocks them.
This is a latent fairness risk, not a defect we observed firing.

## What the check says

> QC-25 no per-test timeout in the grading command
> `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json` (native/qc/test_env):
> no pytest-timeout, --blame-hang, go test -timeout, jest testTimeout, surefire timeout

Your suite-level budgets are generous - 900 s for jinja, 4000 s for pyyaml, 5000 s for
chameleon - and there is no cap below that level.

## Why it matters

Grading is all-or-nothing per group. If a single corpus case hangs (a deadlock in a
goroutine, an unbounded read, a regex that backtracks forever), it consumes the entire
suite budget, the run is killed, and **every** group is recorded as failed. A delivery
that was otherwise correct on nineteen of twenty groups scores 0.0. The failure mode is
indistinguishable from "the model wrote nothing", so the reward signal is destroyed
rather than merely reduced.

This is the same class of problem as the shared-case amplification that rejected three
other bundles this round: one localised fault collapsing the whole score.

## Why QC did not fix it

The check's stock remediation is "add a per-test timeout to `test_cmd`". That does not
apply to your bundles, because there is no `test_cmd` to attach it to:

```
tests/config.json -> native.test_cmd  = None
tests/config.json -> native.build_cmd = None
```

Your graders are not a `go test` invocation. They drive a corpus runner through
`corpus_file`, `groups`, `binary_files`, `build_timeout_seconds` and
`install_timeout_seconds`. Capping per-case time therefore means editing
`tests/test_outputs.py` - the runner that executes each case and decides pass/fail.
That is a change to grading behaviour, so it belongs to you as the author, not to QC.

## Suggested fix

Add a per-case wall-clock cap in the runner and treat a timeout as a failure of that
case only, never of the group or the suite. The pattern already exists elsewhere in the
corpus: `31962208` carries

```json
"runner": { "jobs": 4, "case_timeout_seconds": 60, "startup_timeout_seconds": 240,
            "build_timeout_seconds": 1800, "test_timeout_seconds": 1800 }
```

Mirroring that - a `runner.case_timeout_seconds` honoured by `test_outputs.py` when it
spawns each case - would clear QC-25 and keep partial credit meaningful. Pick a cap well
above the slowest healthy case (measure the gold run and allow generous headroom) so a
slow-but-correct delivery is never punished.

## Verification already on record

Nothing here reflects on the ports themselves, which graded clean:

| bundle | Lane 2.5 oracle | Lane 3 oracle trials | nop / adversarial / known-wrong |
|---|---|---|---|
| 32128ff8 | reward 1.0, `go test ./...` self-consistent | 3/3 at 1.0, 20 criteria maxed | all 0.0 as expected |
| 80b9b7b5 | reward 1.0, `go test ./...` self-consistent | 3/3 at 1.0, 20 criteria maxed | all 0.0 as expected |
| ee82699a | reward 1.0, `go test ./...` self-consistent | 3/3 at 1.0, 20 criteria maxed | all 0.0 as expected |

Lane 4 (statement-verifier alignment, ambiguity, partial-credit shape, judge scope)
passed on all three. 80b9b7b5 in particular has a clean 1:1 map from its twenty
instruction obligations to its twenty scored groups, which is the shape we want.

## Two other warnings on these bundles, for completeness

- **QC-24** - `repository_test_policy = "migratable"` sits under `[metadata]` instead of
  `[verifier]`, so the harness ignores it and the sandbox default (frozen) applies.
  Observed impact was nil (gold graded 1.0 and agent rollouts did write new files), but
  the declaration is not doing what it looks like it is doing. One-line move, worth
  coordinating corpus-wide since every bundle this round does it the same way.
- **QC-19** - foreign copyright lines in `solution/fix.patch` crediting the Python
  Software Foundation for `html.entities`, `json`, `pprint` and `listobject.c`. QC's
  read is that this is **correct as shipped**: your task description requires matching
  the CPython 3.12 semantics the library inherits, so the port genuinely re-implements
  stdlib logic and the credit is arguably legally right. No action requested; flagging
  only so the warning is not mistaken for a defect later.
