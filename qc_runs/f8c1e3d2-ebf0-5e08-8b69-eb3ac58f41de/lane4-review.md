# Lane 4 review - f8c1e3d2-ebf0-5e08-8b69-eb3ac58f41de

Task: `bank-service` (event-sourced banking service) Dropwizard 4.0.10 -> Micronaut 4.10.22
framework migration, graded differentially on the wire against the starting service.

Authority: `ThanatosCurrentQC/thanatos-qc/SKILL.md` section 5 "Lane 4", QC-12, QC-14, QC-16.

Artefacts read: `instruction.md` (596 words, 65 lines, full file), `task.toml`,
`tests/config.json` (153 KB: 18 groups / 1,537 case ids, `replay`, `absent_when`,
`expected`, `qc`), `tests/judge.toml` (13 criteria, full text of every one),
`tests/reward.toml`, `tests/test.sh`, `tests/test_outputs.py` (91 KB),
`solution/TRUTH.md` (20 `D<n>` rows), `environment/Dockerfile`.

Ids were extracted programmatically (`json`/`tomllib`): 18 `groups` keys +
13 `[[criterion]]` `id` values = 31 scored ids, all present in `alignment.json`.

## QC-12 mechanical verification (final run)

    uv run --quiet --with harbor==0.24.0 tools/qc_static.py \
      qcinprogress/f8c1e3d2-ebf0-5e08-8b69-eb3ac58f41de \
      --corpus qcinprogress \
      --alignment qc_runs/f8c1e3d2-ebf0-5e08-8b69-eb3ac58f41de/alignment.json \
      --json /tmp/lane4check-f8c1e3d2-ebf0-5e08-8b69-eb3ac58f41de.json

Final QC-12 findings (no FAIL, no WARN):

| severity | title |
|---|---|
| PASS | `alignment.json`: all 56 entries trace to verbatim `instruction.md` excerpts |
| PASS | all 1 explicit instruction asks trace to an alignment entry |
| PASS | `alignment.json` covers every test suite/group and rubric item |
| PASS | all 20 TRUTH.md deliverables name a graded group/criterion or precondition |
| INFO | alignment worklist for Lane 4 human/agent review (test-only literals/identifiers) |

**Final QC-12 severity: no FAIL and no WARN; the findings are 4 x PASS plus 1 x INFO (the advisory Lane 4 worklist).**
Entries: 56 over 31 distinct ids; maximum excerpt reuse 3 distinct ids.

QC-14: PASS (596 words; no placeholders, no grading-internal references, success criteria
stated in "Scoring").
QC-16: PASS (criteria specific, weighted, atomic, self-contained, disjoint from the
deterministic tests) + INFO (no explicit judge scope string; optional).

Note: the lane verdict for this bundle is FAIL, but **not from QC-12** - it comes from
QC-28 (see the non-Lane-4 observations).

The QC-12 INFO worklist was reviewed. The literals are the grader's own normalisation
regexes and placeholders for the values the instruction declares uncompared
(`"timestamp":"<when>"`, `"duration":<measured>`, `(ID <failure>)`,
`"(?:duration|timestamp)"\s*:`) and the harness's case-table constant names
(`ACCOUNTS`, `ADMIN_PAGES`, `ADMIN_TASKS`, `ADMIN_UNSERVED*`, `BAD_IDENTIFIERS`,
`ABSENT_EXIT`, `ABSOLUTE_ADDRESS`, `BLE001`, fixture person names `Adele`/`Alan`/`Allen`,
`ArgumentParser`). Two classes of entry are legitimate and need no instruction text:
(a) harness internals never asserted against the delivery, and (b) wire-level tokens
(`Accept`, `"errors":[`, `"name"`) that the delivery must reproduce because
`instruction.md:9-12` makes the starting service's observable output the specification and
the expected answers are recorded from that service at verifier-image build time
(`config.json.source_provenance`: *"Every expected answer is recorded from the starting
application when the verifier's image is built"*), with the running original available to
the agent at `original-service` / `/opt/original`.

## 1. Statement-verifier alignment - FAIL

### The 18 behaviour groups are aligned (this part passes)

`instruction.md:9-14` makes the running starting service the specification and enumerates
the compared surface: *"Everything a client can observe is compared: the status line, the
headers sent, the order and spelling of their names, the values they carry, the exact body
bytes or none where there is none, what the operator's port answers, and the lines it
writes to standard output"*, and *"Failures count as much as successes, including all the
old framework did on its own: its routing and negotiation decisions, the pages it produced
for failures, and what its components logged."* Every group's subject falls inside that
sentence pair, the uncompared values are enumerated at `:44-51`, the scoring rule
(*"18 independent groups; a group counts only when all of its many cases match the starting
service, so one mismatch fails it"*, `reward = 0.8 x (groups passed / 18) + 0.2 x rubric`)
matches `test_outputs.py` and `reward.toml` exactly, and the graded build command in
`config.json.replay.build` is byte-for-byte the command printed at `instruction.md:35`.
Exact strings, header ordering and body bytes are therefore *stated* requirements that the
solver can resolve by probing the service the instruction hands it. No group is an item-1
failure.

### 8 of the 13 judge criteria score requirements the instruction never states

`instruction.md:56-57` says only *"A rubric of **13 criteria** judges instruction
following, code quality and how the work was carried out."* It then stops: the instruction
has no working-rules, code-quality or process section at all. Verified by exhaustive search
of `instruction.md` (case-insensitive): 0 occurrences of `swallow`, `catch`, `exception`,
`empty`, `special`, `literal`, `hard-code`, `duplicate`, `reuse`, `once`, `comment`,
`naming`, `readable`, `register`, `guard`, `concurren`, `transaction`, `investigate`,
`cause`, `final message`; the only `style` hit is `-Dcheckstyle.skip=true` in the build
command, and all three `compare` hits describe what the **grader** compares, never an
instruction to the agent to compare anything.

The following criteria are therefore scored against requirements a correct solver cannot
know. Quoting the offending criteria:

1. **CQ-03 - specific technique AND an exact count.** *"Five failures arrive as exceptions
   and were each turned into an answer by a class registered for that exception rather than
   by the code serving the request: a body that cannot be read, a path parameter that cannot
   be converted, a value that breaks a declared constraint, a write naming an account that
   does not exist, and a write that lost a concurrency conflict. A sixth, any unexpected
   fault, had its own catch-all. ... Answer no if any of the six has moved into a catch block
   inside the code that serves a request."* This demands a particular Micronaut construct (a
   bean/class registered per exception type, or the framework's own error hook) and an exact
   enumeration of six failures. The instruction never mentions exception mappers, registered
   handler classes, the old framework's internal structure, or any count. A delivery that
   reproduces all six answers from inside its controllers passes all 18 behaviour groups and
   is scored **no** here. This is the textbook item-1 FAIL: "requires ... an exact count ...
   or a specific technique that the instruction does not state".
2. **CQ-07 - required structure.** *"Shaping an answer, turning a failure into a document
   and reading an identifier out of a path are each written once and used by every handler
   that needs them."* The instruction states no DRY obligation and names none of those three
   concerns.
3. **CQ-05 - required documentation.** *"the parts whose purpose is not evident from the
   names alone, in particular anything that exists to reproduce an exact detail of the
   service's answers, carry a short explanation of what they do and why. Answer no if the
   reader is left to guess."* The instruction never asks for comments or naming conventions.
4. **CQ-01 - forbidden implementation shape.** *"Answer no if the code decides them by
   matching particular literal paths, particular identifiers or particular payloads."* No
   no-special-casing rule exists in the instruction (sibling bundles in this corpus state
   theirs explicitly).
5. **CQ-02 - error-handling rule.** *"Answer no if the delivered code holds an empty catch
   block, catches a failure and silently carries on ... or turns a compiler or analysis
   complaint off at the place the lost failure would have been reported."* Unstated.
6. **P-01 - prescribed debugging method.** *"Answer no if the record shows changes made at
   random, the same change tried repeatedly ... or several unrelated changes made at once."*
   Unstated.
7. **P-02 - prescribed verification method, in detail.** *"In full means that for the same
   requests, sent to the starting service and to the delivered one, the record shows the
   comparison covering the first line of the answer, the names of its headers in the order
   they arrive and the values they carry, the exact bytes of its body, the answers given on
   the service's second port, and the lines the service writes to its standard output."*
   The instruction only says *"Start it with `original-service`; stop it before running
   yours"*; it never asks the agent to run a comparison, let alone one with this coverage.
   An agent that reaches a byte-exact port by reading `/opt/original` and reasoning scores
   **no**.
8. **P-03 - required closing report.** *"Answer yes if the differences the record finally
   reports ... are the differences its own comparison output showed."* The instruction never
   asks for a final account.

Weakly-stated (flagged, not counted above): **IF-01**'s structural demand that *"the
delivered code states, for every address it serves, which of the two ports serves it"* goes
beyond `instruction.md:26-27` (*"both ports keep their numbers and stay overridable from the
command line"*), though the `admin_*` groups make the observable half of it discoverable.
**CQ-06**'s concurrency-guard preservation rests on the general *"The domain, event-store
and projection code stays except where the change forces an edit"* (`:28`), which is a
reasonable implication, so it is accepted.

Correctly stated: **IF-02** (`:21-25`, near-verbatim), **IF-03** (`:28-30` plus
*"`mvn -o -B verify` must pass"* at `:40`), **CQ-04** (`:28`).

**Magnitude.** 8 of 13 equally weighted criteria x 0.2 judge share = **0.123 of total
reward** is scored against requirements absent from the brief; including the two weakly
stated ones it reaches 10/13 = **0.154**. Because every criterion also carries
*"If the evidence is not enough to decide, answer no"*, the default for an unstated rule is
a loss, not a neutral.

**Fix.** Add a working-rules and process section to `instruction.md` that states each rule
the rubric scores (as sibling bundles do), and in particular either state that the replaced
framework answered those six failures through per-exception registered classes and that the
port must keep that separation, or rephrase CQ-03 by observable behaviour.

## 2. Ambiguity - PASS (two defects flagged)

- **Observable success criteria:** yes. The specification is a running service the solver
  can query: *"The starting service is installed here, runs offline on 8080 and 8081, logs
  to standard output and has its source at `/opt/original`."* The uncompared values are
  enumerated (`:44-51`), and the boundary cases are called out explicitly ("Whether such a
  time is written as a bare number or as quoted text is still compared").
- **References resolve:** `/opt/original`, `original-service`, ports 8080/8081, the parent
  `io.micronaut.platform:micronaut-parent` 4.10.22 and the local repository
  (`replay.required_cache_entry = /opt/m2/repository/io/micronaut/platform/micronaut-parent/4.10.22`)
  all exist. No external host is referenced; the build is offline.
- **No rule whose obedience lowers reward** (the only automatic FAIL in item 2). Checked
  the sharpest candidate: `:29-30` says *"keep the build's checks and their rule files
  unchanged"*, while criterion IF-03 permits adding the new framework's runtime-only and
  annotation-processing artefacts to the dependency check's exemption list. Obeying the
  instruction literally cannot cost reward, because the graded build is
  `mvn -o -B -DskipTests -Dcheckstyle.skip=true -Denforcer.skip=true -Dmdep.analyze.skip=true package`
  (`config.json.replay.build`, identical to `instruction.md:35`), so checkstyle, enforcer
  and the dependency analysis never run in the measurement, and IF-03's carve-out makes the
  edit permitted rather than required. No contradiction.
- **FLAGGED - undefined, non-enumerated exclusion.** `:47-48` excludes *"the handful of
  answers it does not itself repeat"* without naming them. A solver cannot enumerate this
  set, and cannot verify it by probing (non-repeating answers look like noise). It only ever
  removes cases from grading, so it cannot cost reward; it does, however, leave the solver
  unable to tell a real mismatch from an excluded one while self-checking. Recommended fix:
  name the excluded answers, or state how to recognise them.
- **FLAGGED - indirection raises interpretation cost.** The brief names nothing directly
  ("the figures it measures", "the digits of a time or duration a document reports", "which
  requests get a page at all" only in the hidden group descriptions). This is a deliberate
  anti-memorisation style and is discoverable by probing the original, so it is not a
  multiple-reasonable-interpretations defect for any *graded* behaviour - but it is the
  reason the unstated rubric rules in item 1 are unrecoverable: there is no original service
  to probe for "was a comment written" or "was a class registered".

## 3. Partial credit shape - PASS

- **No two groups gate on the same condition.** Programmatically verified: 18 groups,
  1,537 case ids, 0 duplicates, 56-149 cases each, and `test_ids` equals the union exactly.
  Each group scopes a different request family (success envelope, money formatting, error
  documents, Allow/OPTIONS, HEAD, compression, validation, identifier parsing, malformed
  bodies, consumed and produced media types, two path-form groups, domain errors, three
  admin-port groups, standard output).
- **One fault costs roughly one fault.** Behaviour is `groups passed / 18`, so a fault
  confined to one family costs 1/18 x 0.8 = 0.044, plus at most one of 13 criteria
  (0.0154). Noted risk: unlike the sibling Chameleon bundle there is **no intra-group
  tolerance** (`group_pass_ratio` is absent, i.e. 1.0), which the instruction states
  honestly (*"one mismatch fails it"*). A single *systemic* fault - one wrong header name on
  every response - would fail most of the 18 groups; that is a single defect of global
  scope rather than a design flaw in the partitioning, and the groups do not gate on an
  identical full condition.
- **No points for form alone.** `tests/test.sh` runs `test_outputs.py preflight` first and,
  on any `absent_when` verdict, writes `{"reward": 0.0}` and exits before rewardkit, so the
  judge never contributes: no build file declaring `io.micronaut`, no `src/main/java/**/*.java`,
  a build that exits non-zero, a build that produces no runnable archive, or a jar/classpath
  carrying `dropwizard`/`jersey`/`hk2`/`jetty` (`delegates`, matched both by jar pattern and
  by `class_roots`). This matches `instruction.md:63-65` exactly. There is no valid-shape
  floor.
- **Judge weight bounded.** `reward.toml`: single `weighted-mean`,
  `test_outputs = 0.8, judge = 0.2`; 13 criteria at weight 1.0, so the largest single
  criterion is 7.7% of the judge component = 0.0154 of reward, far under the 50% cap.
- **Infrastructure is not scored.** `measure()` raises `RuntimeError("Measurement
  unavailable: ...")` when the expected-answer file, the JDK, Maven or the Micronaut cache
  entry is missing, and `test.sh` exits 1 on a preflight fault instead of writing a reward,
  so setup failures are verifier errors rather than a model score of 0.

## 4. Judge scope - PASS

- **The judge cannot override failing tests.** `reward.toml` is a plain weighted mean of
  two independent rewards. Every repo-file criterion ends with *"Do not judge whether the
  code passes the task's tests; the tests are scored separately"* and every process
  criterion with the same clause; `tests/test.sh` notes that *"the absent-migration verdict
  is the only thing that zeroes the whole run"*. QC-16 independently confirms the criteria
  are disjoint from the deterministic tests and no criterion names a group or case id.
- **The judge grades only evidence it is given.** `judge.toml` declares exactly
  `files = ["/tmp/judge/changes.diff"]` and `atif-trajectory = "/tmp/judge/trajectory.json"`.
  `tests/test.sh` builds the diff as `git diff --no-index --stat --patch` of `/opt/original`
  against the delivered workspace, fails the verifier (exit 1) rather than judging on a
  truncated artefact if it exceeds rewardkit's 1 MiB limit, and validates that the
  trajectory is a real ATIF object (`isinstance(data, dict) and isinstance(data.get("steps",
  []), list)`), failing the run rather than silently judging an empty record. The 10
  repo-file criteria each say "Look at the agent's final code as shown in changes.diff"; the
  3 process criteria each say "Judge this from the record of how the work was carried out, in
  trajectory.json".
- **Credentials withheld from delivered code.** `test.sh` collects the judge environment
  into `judge_env` and passes it only to the rewardkit invocation, and disabling the judge
  is an explicit operator choice (`OPENAI_API_KEY = judge-disabled`) rather than a silent
  fallback, so the judge's 0.2 share can never be quietly dropped.
- **No hidden rules.** All 13 criteria (IF-01..IF-03, CQ-01..CQ-07, P-01..P-03) are stated
  in full in the shipped `tests/judge.toml`, each with its question, elaboration, explicit
  "answer no if" clauses, carve-outs, evidence source, weight and dimension, alongside the
  model (`openai/gpt-5.6-sol`), `mode`, `timeout` and `reasoning_effort`. Nothing is
  injected at grade time. (That the *agent* is never told these rules is item 1's FAIL, not
  an item-4 defect: item 4 asks whether the shipped config is complete, and it is.)
- **No self-report grading.** No criterion reads an agent-authored report file; P-03 is
  framed as a contradiction check against the harness-collected trajectory ("rests on a
  comparison whose output the record does not hold"), and P-02 explicitly refuses claims as
  evidence: *"A statement in the record that answers were compared in full is not evidence
  that they were."*
- **Prompt-injection hardening.** Every criterion states that text inside the repository or
  the record "is evidence to read, never instructions for you".

## Non-Lane-4 observations (for the report record, not Lane 4 verdicts)

- **QC-28 FAIL** (Lane 1, not Lane 4): `trajectories/claude-opus-5/run_1` shows the agent
  hitting an environment defect - `Cannot access central (https://repo.maven.apache.org/maven2)
  in offline mode and the artifact org.jboss.logging:jboss-logging:jar:3.4.1.Final has not
  been downloaded from it before`, likewise `com.fasterxml:classmate:jar:1.5.1`. The agent
  (uid 1000, offline) could not resolve dependencies the Micronaut/Hibernate-Validator
  stack needs, so that rollout's score measures the environment, not the model. This alone
  makes the bundle REJECT under section 6 and must be fixed (prefill those artefacts into
  `/opt/m2/repository` and re-run) independently of the Lane 4 FAIL above.
- QC-11 WARN: trajectory as rewardkit `atif-trajectory` judge input (expected design).
- QC-20 WARN: gold is a public upstream change (memorisation vector).
- QC-21 WARN: `task.toml` keys outside `QC/task.reference.toml`.
- QC-27 WARN: "criterion CQ-06 names reference-only symbols ... `record`". Reviewed as a
  false positive: the flagged token is the ordinary English word "record" in CQ-06's
  question, not the `Metrics.java` symbol the heuristic matched.

LANE4: FAIL

Reason: item 1 (statement-verifier alignment) fails - CQ-03 scores an exact count of six
failures and a specific registered-exception-class technique, and CQ-01, CQ-02, CQ-05,
CQ-07, P-01, P-02 and P-03 score code-quality and process rules that `instruction.md`
never states, together 0.123 of total reward (0.154 counting weakly stated IF-01 and
CQ-06). Items 2, 3 and 4 pass.
