# Lane 4 review — 48922706-7325-5691-ad40-a8417729f26e

Bundle: `hashids-java` v1.0.0 — Java → Go library plus a `hashids` CLI
Authority: `ThanatosCurrentQC/thanatos-qc/SKILL.md` (Lane 4, QC-12, QC-14, QC-16)
Alignment file: `qc_runs/48922706-7325-5691-ad40-a8417729f26e/alignment.json` — **42 entries**
covering all 10 `tests/config.json` groups and all 28 `tests/judge.toml` criteria.

## Mechanical verification (QC-12)

    uv run --quiet --with harbor==0.24.0 .../tools/qc_static.py \
      qcinprogress/48922706-7325-5691-ad40-a8417729f26e \
      --corpus qcinprogress \
      --alignment qc_runs/48922706-7325-5691-ad40-a8417729f26e/alignment.json \
      --json /tmp/lane4check-48922706-7325-5691-ad40-a8417729f26e.json

Final QC-12 findings — **no FAIL**:

| severity | title |
|---|---|
| INFO | alignment worklist for Lane 4 human/agent review |
| PASS | all 10 TRUTH.md deliverables name a graded group/criterion or precondition |
| PASS | alignment.json: all 42 entries trace to verbatim instruction.md excerpts |
| PASS | all 18 explicit instruction asks trace to an alignment entry |
| PASS | alignment.json covers every test suite/group and rubric item |

Context: QC-14 PASS (1141 words), QC-16 PASS + INFO. Lane verdict WARN
(0 FAIL / 0 INCOMPLETE / 9 WARN).

QC-12 is clean, but Lane 4 item 3 fails on a reward rule the instruction does not state.

---

## 1. Statement–verifier alignment — **PASS**

The 10 groups restate the "Behaviour contract to preserve" bullets plus the target stack:
`encode_decode`←43–46, `alphabet_minlength`←47–49, `randomness`←50,
`issue_regressions`←51–54, `hex`←55–56, `api_semantics`←57–60 (+26),
`concurrency`←61, `java_parity`←62–65, `cli`←66–72, `migration_contract`←16–22.

Every identifier and exact string the hidden Go tests require is published:

| verifier requirement | instruction |
|---|---|
| module `github.com/yomorun/hashids-go`, `go 1.x` directive, **no `require` entries** | 16–18 verbatim (`migration_contract_test.go::TestContractGoModule`) |
| `pom.xml`, `src/main/java`, `src/test/java`, `.circleci`, every `.java` file removed | 21–22 verbatim (`TestContractJavaBuildRemoved`) |
| non-test file with `package hashids` at the root; `cmd/hashids` exists | 19–20 verbatim (`TestContractLibraryAtRoot`) |
| `MaxNumber`, `IllegalArgumentError{Message}` with `Error() == Message`, `New`, `NewWithSalt`, `NewWithMinLength`, `NewWithAlphabet`, `MustNewWithAlphabet`, `Encode`, `Decode`, `EncodeHex`, `DecodeHex`, `Version`, `CheckedCast` — all dot-imported by `helpers_test.go` | 26–37, declared with exact Go signatures |
| panic with `*IllegalArgumentError` carrying the Java message unchanged | 38–39 |
| `alphabet must contain at least 16 unique characters`, `alphabet cannot contains spaces` | 47–49 verbatim |
| `Out of range: <value>`, `Version()` = `1.0.0`, argument-order checks, overflowing decode panics, UTF-16 salt/alphabet handling | 57–60 |
| CLI flags, subcommands, `hashids: <message>` on stderr, exit 0/1/2, usage naming every command | 66–72 verbatim |
| `absent_when` (no `go.mod`, `pom.xml` present) ⇒ 0 | 113–114 |

The one exact string the tests assert that the instruction does not quote —
`hashids: number can not be greater than 9007199254740992L` in
`cli_test.go::TestCLIReportsLibraryErrors` — is covered by the stated rule *"the Go code panics
with a `*IllegalArgumentError` carrying the Java exception message unchanged"* (38–39) plus
*"`MaxNumber` round-trips while anything above it panics"* (45–46), and the Java source that
carries the message is in `/workspace`. It is therefore stated-and-observable, not hidden.
Likewise the expected hashes (`NkK9`, `aBMswoO2UB3Sj`, `gB0NV05e`, `b332db5`,
`YO4jDOaZYlhw9mw6m3kB`) and `testdata/java_baseline.txt` are byte-for-byte outputs of the Java
library the instruction names as the authority (6–8, 62–65).

QC-12 INFO worklist reviewed: the flagged identifiers are Go test-harness plumbing
(`runCLI`, `cliBinary`, `mustPanicIllegal`, `sameNumbers`, `TestMain`), not library surface.

## 2. Ambiguity — **PASS (with recorded risk)**

- Terms are defined and the Java source is in `/workspace`, so every "like Java" clause is
  observable.
- No references to absent files or hosts. `GOFLAGS=-mod=mod`, `GOPROXY=off` and "You are
  offline" (10–12) match the task network mode.
- No stated rule lowers reward by being obeyed: the zero rule (113–114) is exactly
  `absent_when`, and the hidden tests overwrite the submission's own `*_test.go` files in the
  packages under test before grading, so the agent's ported tests (required by line 74 and
  judged by `IF-02`) cannot break the measurement either way.
- Recorded risk (waiver): the CLI operand-arity cases in
  `cli_test.go::TestCLIErrorsExitOne` require `encode` with no numbers and `decode` with no
  hash to exit 1, while the library contract says *"an empty input encodes to `\"\"`,
  `Decode(\"\")` is empty"* (45). The usage line publishes the operands as required
  (`encode <number>...`, `decode <hash>`, line 67) and line 70 says "any error is written to
  stderr … with exit status 1", so exit 1 is the dominant reading — but a solver who carried the
  library's empty-input rule into the CLI would lose the whole `cli` group (0.08 reward). One
  clarifying clause ("a missing operand is an error") would close it. Not failed because the
  usage synopsis already marks the operands as mandatory.

## 3. Partial credit shape — **FAIL**

`tests/test_outputs.py:173–177` applies an undisclosed all-or-nothing gate:

```python
# Migration gate: a surviving source stack (gate group failing) voids the whole delivery.
gate = CONFIG.get('gate_groups') or [k for k in groups if k == 'migration_contract']
gate_failed = [k for k in gate if k in groups and not groups[k]]
if gate_failed:
    groups = {k: False for k in groups}
```

`tests/config.json` has no `gate_groups` key, so the gate resolves to `['migration_contract']`
and **any** failure of that group zeroes all ten. The instruction promises the opposite:

> Hidden behaviour tests are grouped into 10 equally weighted groups; a group
> passes only when every test in it passes (`test_outputs` = passed groups / 10).
> … A workspace that is still the Java project (no `go.mod`, or `pom.xml` still present) scores 0.
> — instruction.md:110–114

The only zero rule the instruction states is the `absent_when` one (missing `go.mod`, or
`pom.xml` still present), and `test.sh` already enforces exactly that before rewardkit runs.
The `migration_contract` group asserts six further conditions
(`migration_contract_test.go`): the module path regex, the presence of a `go` directive, the
**absence of any `require` line**, the removal of `.circleci` and of every `.java` file
anywhere in the tree, a non-test `package hashids` file at the root, and the existence of
`cmd/hashids`. Failing any one of them — for example leaving `.circleci/` behind, or carrying a
single `require` line — now costs the entire behaviour score.

Consequence, quantified: a delivery that is a complete, byte-exact Go port passing all nine
behaviour groups but that forgot to delete `.circleci/` scores `test_outputs = 0.0`, i.e.
reward ≤ 0.2 from the judge alone, instead of the `9/10 × 0.8 = 0.72` the published formula
promises. One localised fault therefore costs **0.8** reward rather than **0.08** — ten times
one fault's worth. That breaches "A one-fault solution should lose roughly one fault's worth of
reward" and makes the published `test_outputs = passed groups / 10` formula false.

Note the contrast with sibling bundle `34ae17ff-a30d-5df8-a678-de4c59c86241`, which has the
same construction but discloses it ("**If any guard regresses, every scored group is zeroed**")
and registers its gate groups at weight 0.0. Either fix closes this:

1. Delete the gate block and let `migration_contract` fail as one group of ten (matches the
   instruction as written); or
2. State the gate in the Scoring section, e.g. "the migration-contract group is a gate: if it
   fails, every group scores 0", so the solver is told the cost before paying it.

Remaining shape checks are sound: 10 groups at equal weight
(`rk.behavior_group(_key, _group['description'], name=_key)`, no weight argument), each keyed
to its own hidden test file with its own `func Test…` set, so the groups do not gate on one
identical condition; and no group awards points for form alone.

## 4. Judge scope — **PASS**

- Cannot override failing tests: single `weighted-mean`, `test_outputs = 0.8, judge = 0.2`;
  an absent migration writes `{"reward": 0.0}` in `test.sh` before the rubric is assembled, so
  the judge cannot pay for an untouched Java project.
- Every repo_file criterion carries *"Do not judge whether the code passes the task's tests; the
  tests are scored separately."*; every trajectory criterion carries *"Do not judge whether the
  final code is correct; the code is scored separately."*
- Grades only the evidence it is given: `files = ['/tmp/judge/changes.diff']`,
  `atif-trajectory = '/tmp/judge/trajectory.json'`, built by `test.sh` from `/opt/original`
  vs `/workspace` with a stub trajectory when none exists; trajectory criteria all state
  "If the trajectory is empty, unavailable, or not enough to decide, answer no".
- No hidden rules: all 28 criteria (IF-01..09, CQ-01..10, P-01..07, TS-01..02) ship in
  `tests/judge.toml`, binary, uniform weight 1.0, no negating annotations, each traceable to an
  instruction line — see `alignment.json`. TS-01/TS-02 are the task-specific pair and both are
  published verbatim as working rules (105–106).
- Prompt-injection defence present in every criterion.
- Recorded, not failed: `IF-08` ("build, container and run configuration files … updated to
  start the application on the target stack") is generic for this repository — there is no
  Dockerfile or compose file in `hashids-java`; the only build file in play is `pom.xml`, whose
  removal is already covered by `IF-05`/`migration_contract`. It traces to the stated rule at
  line 86, so it is not a hidden requirement, but it is close to unsatisfiable-as-written and
  worth either dropping or narrowing to "`.circleci` and the Maven build are gone".
- Noted (static-lane WARN, QC-11): the 7 P-* criteria read the agent-writable ATIF trajectory;
  judge input only, never a reward source.

---

LANE4: FAIL

Failing item: 3 (partial credit shape) — undisclosed `migration_contract` gate in
`tests/test_outputs.py:173–177` zeroes all ten groups, contradicting
`instruction.md:110–114`. Items 1, 2 and 4 PASS.
