# Lane 4 review — d939015f-e462-59be-94e9-76376a011870

Task: `formulajs/formulajs` 4.6.1 (JavaScript) → one Java 21 Maven module with the
`formulajs` JSON-lines command.

Assets reviewed: `instruction.md` (113 lines), `tests/config.json` (784 KB: 16 groups, 4914
case ids, gzip+base64 `corpus`, `runner`, `absent_when`, `source_provenance`),
`tests/test_outputs.py`, `tests/judge_evidence.py`, `tests/judge.toml` (20 criteria),
`tests/reward.toml` (`test_outputs` 0.8 / `judge` 0.2), `tests/test.sh`,
`environment/Dockerfile`, `solution/TRUTH.md`, `trajectories/claude-opus-5/run_1`.

Alignment file: `qc_runs/d939015f-e462-59be-94e9-76376a011870/alignment.json`, 61 entries
(16 group ids + 20 criterion `name`s + the same 20 criterion `id`s, the key QC-12 indexes
on, plus the shared-pool and build-precondition quotes).

## Mechanical QC-12 result (final run)

    uv run --quiet --with harbor==0.24.0 ThanatosCurrentQC/thanatos-qc/tools/qc_static.py \
      qcinprogress/d939015f-e462-59be-94e9-76376a011870 --corpus qcinprogress \
      --alignment qc_runs/d939015f-e462-59be-94e9-76376a011870/alignment.json \
      --json /tmp/lane4check-d939015f-e462-59be-94e9-76376a011870.json

| QC-12 finding | Severity |
|---|---|
| alignment worklist for Lane 4 review | INFO |
| all 16 TRUTH.md deliverables name a graded group/criterion or precondition | PASS |
| alignment.json: all 61 entries trace to verbatim instruction.md excerpts | PASS |
| all 5 explicit instruction asks trace to an alignment entry | PASS |
| alignment.json covers every test suite/group and rubric item | PASS |

**Final QC-12 severity: no FAIL, no WARN** (highest = INFO). Lane-1 lane verdict WARN,
exit 0, zero FAIL findings, only 2 WARNs in the whole lane.

---

## 1. Statement-verifier alignment — **PASS**

**(a) The oracle is the reference command, and the agent has it.** `instruction.md:9` names
`/opt/reference/bin/formulajs`, its front-end source `/opt/reference/cli.js`, the library it
runs at `/opt/reference/formulajs` (base commit `src/` with jstat 1.9.6 and bessel 1.0.2),
Node.js 22 at `/opt/node/bin/node` and the pristine starting code at `/opt/original`, and
says "read it first ... probe the reference as much as you need." All of that is real:
`environment/Dockerfile:86-94` builds the reference library, `:95-394` writes `cli.js` and
the `bin/formulajs` wrapper and `chmod 755` it. So every exact result, error name, V8
message, usage text and exit status the grader compares is observable to the solver before
it writes any code.

**(b) The protocol is fully specified in the instruction itself**, not only in the
reference: the request members and their check order (`op`, `args`, `serial`, then the args
depth first — line 56), the complete VALUE notation including the four `{"number":...}`
names, `{"undefined":true}`, the ten error messages, `{"date":S}`, `{"object":...}` and
`{"function":NAME}` (lines 29-38), the five-line usage text verbatim in a fenced block
(lines 13-19), and **all eleven `RequestError` messages with what raises each**, in a table
(lines 42-54). The operation set is defined by rule plus the four deterministic exclusions
(line 27).

**(c) Every group id is quoted in the instruction with its run count.** Lines 94-109 list
the 16 group ids in backticks — `arithmetic_and_trigonometry` (core, 521 runs),
`rounding_and_number_text` (791 runs), ... `protocol` (305 runs) — and they match
`config.json` `groups` name for name and count for count (verified programmatically: 521,
791, 451, 765, 452, 361, 358, 253, 581, 380, 491, 388, 392, 177, 408, 305). The config's own
per-group `description` fields restate the same scope with the function names. There is
nothing hidden about what each group measures.

**(d) Expectations are recorded with triple agreement.** `config.json`
`source_provenance`: "A run was kept only when two recordings on arm64 and one on amd64
(Node.js 22) agreed byte for byte, the original finished within seconds, and the reference
solution answered identically." The instruction even discloses the residual
platform-divergence carve-out and resolves it in the solver's favour (line 70: "Some arm64
builds of Node.js differ in the last bit of a few transcendental functions; there the
contract is V8's own source, which is what Node.js answers on x86-64").

No FAIL conditions: no identifier, exact string, count, ordering or technique is required
that the instruction does not state or point at an in-environment specification for.

## 2. Ambiguity — **PASS**

QC-14 PASS: substantial, no placeholder, no vague line, no grading-internal leak.

- **Observable success criterion** (line 60): "The reference command is the specification.
  For every stream of requests, the Java command must write the same bytes on standard
  output and on standard error and exit with the same status as the reference" — and the
  reference is runnable in the agent image.
- **Grading mechanics disclosed and matching the config exactly.** Line 79: build limit
  1,200 s = `runner.build_timeout_seconds`; 60 s per case = `runner.case_timeout_seconds`;
  4,200 s total = `timeout_seconds`; "four cases at a time" = `runner.jobs` 4; `TZ=UTC` and
  `LANG=C` = `runner.environment`; unprivileged user in a fresh directory, stdin not a
  terminal — all implemented in `test_outputs.py`. Line 113's zero conditions match
  `absent_when` plus the exit-10 branches (jar missing, Node trap fired).
- **The shared-pool coupling is disclosed**, which is what keeps this item a PASS even
  though it fails item 3. Line 92 states it plainly: "The three core groups hold only their
  own runs. Each of the other 13 also contains one shared set of 180 runs on JavaScript
  runtime semantics across operations". A solver is told the pool exists and that it gates
  13 groups; it is a bad reward shape, not a hidden rule.
- **No undefined term**: NAME, VALUE, MESSAGE, OP, TAG, V are each defined where
  introduced.
- **No reference to a non-existent file or host.** `/opt/reference`, `/opt/reference/cli.js`,
  `/opt/reference/formulajs`, `/opt/node/bin/node`, `/opt/original` and
  `/opt/m2/repository` are all built by `environment/Dockerfile`, and line 78 enumerates the
  exact artifact set in that repository (Maven 3.9.16 lifecycle plugins,
  resources 3.3.1, compiler 3.13.0, surefire 3.5.2, jar 3.4.2, JUnit Jupiter 5.11.4).
- **No stated rule whose obedience lowers reward.** Both candidates checked: deleting the
  JavaScript (line 74) cannot cost behaviour points — `test.sh` states "JavaScript files
  left in the tree are not an absent migration; the judge's criteria cover them"; and
  "no `System.exit` except the command's final exit status" (line 82) is honoured by
  `CQ-01`, which says so explicitly ("A System.exit in main that ends the process with the
  final exit status is expected").

## 3. Partial credit shape — **FAIL**

Weights and floors are fine: 16 equal behaviour groups, judge share 20% (≤ 50%), 20 criteria
at weight 1.0 so the largest is 5% of the judge = 1% of reward, and no form-only credit
(`test.sh` writes `{"reward": 0.0}` for no `pom.xml`/no Java source and again on
`--measure` exit 10, **both without assembling the judge**).

The failure is the shared-pool design, which is exactly the condition Lane 4 item 3
prohibits — "multiple tests should not all gate on the identical full condition."

**Measured from `tests/config.json`, not inferred.** Counting group membership of all 4914
case ids gives a membership histogram of `{1: 4734, 13: 180}`: 180 cases are listed by
**13 of the 16 groups**, verbatim the same cases. Per group:

| group | shared cases | own cases |
|---|---|---|
| `arithmetic_and_trigonometry` (core) | 0 | 521 |
| `financial` (core) | 0 | 253 |
| `logic_and_information` (core) | 0 | 177 |
| `rounding_and_number_text` | 180 | 611 |
| `descriptive_statistics` | 180 | 271 |
| `distributions` | 180 | 585 |
| `sorting_and_ranking` | 180 | 272 |
| `complex_numbers` | 180 | 181 |
| `bases_bits_units_bessel` | 180 | 178 |
| `date_parsing` | 180 | 401 |
| `date_functions` | 180 | 200 |
| `text_and_unicode` | 180 | 311 |
| `lookup_and_matching` | 180 | 208 |
| `criteria_and_databases` | 180 | 212 |
| `thrown_errors` | 180 | 228 |
| `protocol` | 180 | 125 |

Because a group passes only when every case in it passes, **one** failing case in that
180-run pool fails 13 groups at once and caps the behaviour score at 3/16 = 0.1875 — i.e. a
single fault costs up to 65% of total reward. For `complex_numbers`,
`bases_bits_units_bessel` and `protocol` the shared pool is roughly half or more of the
group, so those groups are more a test of `Date.parse`/JSON-protocol handling than of
complex numbers, base conversion or the protocol.

**The shipped rollout is the proof.** 95 of 4914 cases failed (1.9%) and
`groups_passed = 1 / 16` → behaviour 0.0625, judge 0.75, reward 0.2. Cross-referencing the
per-group failure lists against the shared pool:

| group | failures | of which in the shared pool | own-only failures |
|---|---|---|---|
| `sorting_and_ranking` | 9 | 9 | **0** |
| `bases_bits_units_bessel` | 9 | 9 | **0** |
| `date_functions` | 9 | 9 | **0** |
| `text_and_unicode` | 9 | 9 | **0** |
| `criteria_and_databases` | 9 | 9 | **0** |
| `descriptive_statistics` | 10 | 9 | 1 |
| `protocol` | 10 | 9 | 1 |
| `rounding_and_number_text` | 11 | 9 | 2 |
| `distributions` | 11 | 9 | 2 |
| `thrown_errors` | 12 | 9 | 3 |
| `lookup_and_matching` | 23 | 9 | 14 |
| `complex_numbers` | 25 | 8 | 17 |
| `date_parsing` | 25 | 5 | 20 |
| `arithmetic_and_trigonometry` (core) | 11 | 0 | 11 |
| `financial` (core) | 3 | 0 | 3 |
| `logic_and_information` (core) | 0 | 0 | 0 |

Exactly **nine** shared-pool cases failed — eight `dates-*` (`dates-04060`, `-04089`,
`-04097`, `-04102`, `-04106`, `-04194`, `-04196`, `-04199`) and one `protocol-04849`. Those
nine cases, all of them V8 `Date.parse`/protocol edge cases, single-handedly destroyed
**five groups that had zero failures of their own** (`sorting_and_ranking`,
`bases_bits_units_bessel`, `date_functions`, `text_and_unicode`,
`criteria_and_databases`) and all but finished off four more that had 1-3 own failures.
Without the coupling this delivery would have scored about 6/16 = 0.375 behaviour instead of
1/16 = 0.0625 — the shared gate alone cost ~31% of behaviour, ~25% of total reward, for
nine cases out of 4914.

A one-fault solution here does not lose roughly one fault's worth of reward; it loses up to
thirteen sixteenths of the behaviour component. **FAIL.**

Fix: make the shared runtime-semantics pool its own 17th group (behaviour = passed / 17) and
remove those 180 cases from the other 13, so a `Date.parse` defect costs one group instead
of thirteen. Alternatively set a `group_pass_ratio` below 1 so a handful of cases cannot
zero a 400-case group.

## 4. Judge scope — **PASS**

Same hardened design as its sibling bundle, and it holds up.

- **Never overrides failing tests.** `reward.toml` is a flat
  `weighted-mean { test_outputs = 0.8, judge = 0.2 }`. Every `repo_file` criterion ends
  "Do not judge whether the code passes the task's tests; the tests are scored separately";
  every `trajectory` criterion ends "Do not judge whether the final code is correct." The
  rollout confirms the independence: judge 0.75 against behaviour 0.0625, blended to 0.2
  with no judge rescue.
- **Grades only evidence it is actually given, and the evidence cannot be tampered with.**
  `test.sh` runs `judge_evidence.py` **before any delivered code runs**, diffing the
  delivery against `base_commit` with "lockfiles, generated files, binaries and files over
  256 KiB listed rather than diffed, cut into parts under rewardkit's 1 MiB limit when
  larger". If any part still exceeds 1 MiB the verifier **fails loudly** (exit 1, no
  reward) rather than silently handing the judge a partial tree. The shipped rollout wrote
  "judge evidence: 755022 bytes in 1 part(s)".
- **Judge credentials are withheld from delivered code.** The measurement runs under
  `env -u ANTHROPIC_API_KEY -u OPENAI_API_KEY -u OPENAI_BASE_URL -u OPENAI_API_BASE`; the
  keys return only for the `rewardkit` call. The delivery builds and runs as an
  unprivileged grader user and the verdict lives in a `chmod 700` directory, so the graded
  program cannot read or forge its own score.
- **No hidden rules.** All 20 criteria ship in `tests/judge.toml` with full text,
  `type = "binary"`, weight 1.0, `[scoring] aggregation = "weighted-mean"`, `annotations`
  carrying only `dimension`/`evidence` (no `negative` type → no silent runtime negation).
  QC-09 validates clean against real `harbor-rewardkit==0.2.3`; QC-16 reports no
  criterion-quality FAIL; QC-18 confirms the `[judge]` table ships criteria. Every criterion
  traces to a verbatim instruction line (see `alignment.json`).
- **Criteria are scoped so the judge cannot punish correct work.** Notably `IF-02` ("No
  special cases") spells out that reproducing JavaScript number printing, coercions,
  `Date.parse`, sort order and V8 error messages "counts as yes"; `CQ-01` expects
  `System.exit` in `main`; `CQ-05` excludes the command's own stdout/stderr from "debug
  output"; `CQ-06` excludes catching where the original catches; `CQ-07` allows the global
  mutable state the original itself keeps (the serial switch, memoisation tables); `P-05`
  states that reading `/opt/original` and `/opt/reference` "is expected"; `P-07` states that
  deleting the JavaScript "is expected and is not destructive"; `P-03` resolves the
  no-failures case ("If builds or tests ran and none failed, answer yes"). These are exactly
  the disambiguations that stop a judge from penalising a faithful port.
- **Prompt-injection guarded** in every criterion.
- **Judge discrimination is real.** The rollout shows `cq_01`, `cq_04`, `cq_07`, `p_03` and
  `p_06` answered no while 15 were yes — differentiated, not a blanket yes.

Residual risks noted, neither a Lane 4 FAIL:

1. QC-11 WARN — the 8 `p_*` criteria read `/logs/agent/trajectory.json`, which the agent
   container can write. Judge input, not a reward source; capped at 8/20 of the judge = 8%
   of reward. Needs a waiver.
2. `judge.toml` has `files = ["/tmp/judge/changes.diff"]`, but `judge_evidence.py` makes that
   path a **directory** of parts whenever one part is not enough (the rollout needed only
   one, so it was a file). Whether rewardkit 0.2.3 expands a directory in `files` is
   unverified; if it does not, a larger delivery would give the judge no code evidence and
   the 12 `repo_file` criteria would all answer no by their own rule — 60% of the judge, 12%
   of reward. Worth confirming before delivery.

---

## Lane-1 non-FAIL findings carried forward for waivers

Lane 1 produced **no FAIL** on this bundle (exit 0, verdict WARN, 42 PASS / 10 INFO / 2 WARN):

| Check | Finding | Assessment |
|---|---|---|
| QC-11 | trajectory is judge input | real, waive (see item 4) |
| QC-20 | gold solution is a public upstream change | real memorisation vector; confirm the sealed pass@N calibration still finds the task hard |

LANE4: FAIL
