# Lane 4 review — 32128ff8-cdc3-552c-854d-ad6c11c70bcb

Bundle: `pallets/jinja` @ `5ef70112` — Python template engine → Go library
Authority: `ThanatosCurrentQC/thanatos-qc/SKILL.md` (Lane 4, QC-12, QC-14, QC-16)
Alignment file: `qc_runs/32128ff8-cdc3-552c-854d-ad6c11c70bcb/alignment.json` — **45 entries**
covering all 20 `tests/config.json` groups and all 24 `tests/judge.toml` criteria.

## Mechanical verification (QC-12)

    uv run --quiet --with harbor==0.24.0 .../tools/qc_static.py \
      qcinprogress/32128ff8-cdc3-552c-854d-ad6c11c70bcb \
      --corpus qcinprogress \
      --alignment qc_runs/32128ff8-cdc3-552c-854d-ad6c11c70bcb/alignment.json \
      --json /tmp/lane4check-32128ff8-cdc3-552c-854d-ad6c11c70bcb.json

Final QC-12 findings — **no FAIL**:

| severity | title |
|---|---|
| INFO | alignment worklist for Lane 4 human/agent review |
| PASS | all 7 TRUTH.md deliverables name a graded group/criterion or precondition |
| PASS | alignment.json: all 45 entries trace to verbatim instruction.md excerpts |
| PASS | all 18 explicit instruction asks trace to an alignment entry |
| PASS | alignment.json covers every test suite/group and rubric item |

Context: QC-14 PASS (2743 words), QC-16 PASS + INFO. Lane verdict WARN
(0 FAIL / 0 INCOMPLETE / 6 WARN), none in Lane 4 scope.

---

## 1. Statement–verifier alignment — **PASS**

The 20 groups in `tests/config.json` are a 1:1 restatement of the 20 bullets the instruction
publishes under "These are the graded obligations, one group of cases each:"
(instruction.md:296–315). Every group id has its own obligation bullet as its excerpt —
`lexer`←296, `arith`←297, `compare_logic`←298, `literals_access`←299, `methods`←300,
`tests`←301, `format_filters`←302, `text_filters`←303, `data_filters`←304,
`autoescape`←305, `for_loops`←306, `scoping`←307, `macros`←308, `imports_includes`←309,
`inheritance`←310, `undefined_kinds`←311, `syntax_errors`←312, `runtime_errors`←313,
`sandbox_native`←314, `extensions`←315. No group exists without a published obligation and
no obligation lacks a group.

Everything the probes hard-code is published:

| verifier requirement | instruction |
|---|---|
| module path `github.com/pallets/jinja`, root `package jinja`, `go build ./...`, `CGO_ENABLED=0` | lines 33–34 |
| the complete Go API the probe `main.go` files compile against — every function, type, exported struct field and the `UndefinedKind` constants | lines 73–243, verbatim Go declarations, with "every declaration must exist with exactly this signature, and every struct type with exactly these exported fields, or the programs that use it do not compile" (36–38) |
| the per-step output protocol (`OK` + rendered text as a JSON string; native: `TypeName` + `Repr`; `ERR` + `Class`, `Lineno`, `Name`, `Message`) | lines 283–286 |
| `Error()` = `Class + ": " + Message`; `Lineno`/`Name` only for `TemplateSyntaxError`/`TemplateAssertionError`, else 0 and empty | lines 273–276 |
| attribute/method allow-lists per builtin type | lines 60–69 |
| `absent_when` (`go.mod` missing or empty) ⇒ 0 | lines 360–361 |
| `trap_commands` = python/python3/python3.12/pip/pip3 ⇒ no migration | lines 22–23, 292, 361 |
| `group_pass_ratio = 0.97` | lines 354–355 verbatim ("at least 97% of the cases in its group pass (rounded up)") |
| 10 s per case, ~1 s/case group budget, non-compiling probe fails its group | lines 289–292 |
| reward 0.8 behaviour / 0.2 judge, 24 criteria | lines 357–358 |

The semantic target — CPython 3.12 + MarkupSafe 3.0.4 + the named stdlib modules — is named
explicitly (lines 11–18) and the original Python source is in the workspace
(`/workspace/src/jinja2/`, line 29), so every exact rendered string and exception message the
floor records is derivable from the shipped specification. "Reproduce the original's behaviour
as it exhibits it, including its quirks. Do not improve on it." (line 19) closes the
otherwise-ambiguous cases.

In-scope/out-of-scope are both enumerated (lines 41–49), so the probes cannot ask for
`FileSystemLoader`, `Template.stream`, async rendering, bytecode caches or `lipsum`.

QC-12 INFO worklist reviewed: the flagged literals/identifiers belong to the verifier harness
(`_verifier/harness.py`, `_verifier/cases.jsonl`) and to Go probe plumbing, not to behaviour
the library must emit. No test requires an identifier, exact count, line number, key ordering
or specific technique absent from the instruction.

## 2. Ambiguity — **PASS**

- The specification is a running program plus named library versions, not prose: *"The original,
  as of this commit, is the specification."* (line 9) and the source is in `/workspace`.
- Dict ordering, the one classic ambiguity, is pinned: `dict` is "insertion-ordered" (line 54)
  and data filters must give "the original's results, in the original's order" (line 304).
- No references to absent files or hosts: `/opt/gomodcache`, `GOPROXY=off`, `/workspace/src/jinja2/`,
  `/workspace/tests/` all exist; "There is no network" (line 28) matches the task network mode.
- Working rules (lines 328–350) are each individually checkable and each maps to a judge
  criterion (see `alignment.json`). The duplicated rules at 39/345 and 40/346 are identical
  restatements, not conflicting ones.
- No stated rule lowers reward by being obeyed. The sharpest candidate — "do not run a Python
  interpreter in any form during this task" (lines 22–23) while "The environment has a Python
  interpreter because its tooling needs one" — is consistent with the grader: `trap_commands`
  traps python/pip and `JN-4` judges the trajectory for the same thing. Obeying it is free.
- `Markup(s)` is explicitly disambiguated as "holding its text as given, not escaped" (line 269),
  which is the one place a solver could reasonably have guessed wrong.

## 3. Partial credit shape — **PASS**

- 20 groups × equal weight (`rk.behavior_group(_key, …)` with no weight argument), each keyed to
  its own probe binary and its own slice of the 4468 case ids (146–240 cases per group).
  They do not share one gating condition.
- Within a group, `group_pass_ratio = 0.97` tolerates ~3% of cases
  (`needed = ceil(0.97*total)`), so a single edge-case divergence usually costs nothing at all
  rather than a whole group. This is the healthiest reward shape of the four bundles reviewed.
- One localised fault therefore costs at most one group: 1/20 × 0.8 = **0.04** reward.
- No points for form alone: an empty/missing `go.mod` is `absent_when` ⇒ reward 0.0 written by
  `test.sh` before rewardkit runs; a probe that does not compile fails every case in *its own*
  group only (`groups[key] = built.get(key, False) and …`), which bounds the blast radius of a
  compile error to one group — the per-group `main.go` layout is deliberate and correct.
- The 0.8/0.2 blend and the 97% rule are both published (lines 354–358).

## 4. Judge scope — **PASS**

- Cannot override failing tests: single `weighted-mean`, `test_outputs = 0.8, judge = 0.2`;
  and an absent migration short-circuits to `{"reward": 0.0}` in `test.sh` before the judge is
  assembled, so the rubric cannot pay for an untouched repository.
- Every criterion carries *"Do not judge whether the code passes the task's tests; the tests are
  scored separately."* (repo_file criteria) / *"Do not judge whether the final code is correct;
  the code is scored separately."* (trajectory criteria).
- Grades only the evidence it is given: `files = ['/tmp/judge/changes.diff']`,
  `atif-trajectory = '/tmp/judge/trajectory.json'`. `test.sh` builds the diff from
  `/opt/original` vs `/workspace` with `--irreversible-delete`, trims to rewardkit's 1 MiB limit
  with an explicit in-file note of which files were listed rather than diffed, and substitutes a
  stub trajectory when `/logs/agent/trajectory.json` is absent. Trajectory criteria all state
  "If the trajectory is empty, unavailable, or not enough to decide, answer no", so missing
  evidence cannot silently become credit.
- No hidden rules: all 24 criteria ship in `tests/judge.toml`, binary, no negating annotations,
  and the instruction announces the same count (line 357). Each traces to an instruction line.
- Prompt-injection defence present in every criterion.
- Recorded, not failed: criterion weights are not uniform (20 × 1.0, 4 × 2.0 for `JN-4`, `P-03`,
  `P-06`, `P-07`), while the instruction says only "24 … criteria" without claiming equal
  weights. The weights are in the shipped config, so there is no hidden rule; a solver is simply
  not told the relative weighting. Worth a one-line instruction note at author discretion.
- Noted (static-lane WARN, QC-11): the 7 trajectory criteria read the agent-writable ATIF
  trajectory; judge input only, never a reward source.

---

LANE4: PASS
