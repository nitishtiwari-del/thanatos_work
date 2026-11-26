# Lane 4 review — 34ae17ff-a30d-5df8-a678-de4c59c86241

Bundle: rust-tuf Cargo workspace — HTTP repository backend hyper 0.14 → hyper 1, extracted
into a new `tuf-hyper` workspace member
Authority: `ThanatosCurrentQC/thanatos-qc/SKILL.md` (Lane 4, QC-12, QC-14, QC-16)
Alignment file: `qc_runs/34ae17ff-a30d-5df8-a678-de4c59c86241/alignment.json` — **47 entries**
covering all 13 `tests/config.json` groups and all 24 `tests/judge.toml` criteria.

## Mechanical verification (QC-12)

    uv run --quiet --with harbor==0.24.0 .../tools/qc_static.py \
      qcinprogress/34ae17ff-a30d-5df8-a678-de4c59c86241 \
      --corpus qcinprogress \
      --alignment qc_runs/34ae17ff-a30d-5df8-a678-de4c59c86241/alignment.json \
      --json /tmp/lane4check-34ae17ff-a30d-5df8-a678-de4c59c86241.json

Final QC-12 findings — **no FAIL**:

| severity | title |
|---|---|
| INFO | alignment worklist for Lane 4 human/agent review |
| PASS | all 13 TRUTH.md deliverables name a graded group/criterion or precondition |
| PASS | alignment.json: all 47 entries trace to verbatim instruction.md excerpts |
| PASS | all 36 explicit instruction asks trace to an alignment entry |
| PASS | alignment.json covers every test suite/group and rubric item |

Context: QC-14 PASS (2692 words), QC-16 PASS + INFO. Lane verdict WARN
(0 FAIL / 0 INCOMPLETE / 6 WARN), none in Lane 4 scope.

---

## 1. Statement–verifier alignment — **PASS**

The 12 test groups are a 1:1 restatement of the "Behaviour contract" bullets
(instruction.md:158–168) and the 13th is the static migration certificate:

| group | instruction |
|---|---|
| `delegation_resolution` (guard) | 158 |
| `client_end_to_end` (guard) | 159 |
| `size_and_hash_enforcement` | 160 |
| `interop_key_rotation` (guard) | 161 |
| `http_uri_construction` | 162, plus the whole "Percent-encoding of request URIs" section 170–197 |
| `http_request_headers` | 163 |
| `http_fetch_success` | 164 |
| `http_missing_resources` | 165 |
| `http_bad_status` | 166 |
| `http_client_errors` | 167 |
| `http_builder_api` | 168 |
| `repository_error_surface` | 150–151 |
| `migration_contract` | 81–84 (workspace layout) and 93–97 (module layout) |

All 14 `contract_checks` regexes were checked one by one against the instruction:

| contract check | instruction |
|---|---|
| `tuf_hyper_is_workspace_member`, `tuf_hyper_package_exists` | 81 ("must list `tuf`, `tuf-hyper` and `interop-tests` as its members … a Cargo package named `tuf-hyper` whose library crate is `tuf_hyper`") |
| `tuf_hyper_requires_hyper_1`, `tuf_hyper_requires_http_body_util` | 82 verbatim |
| `tuf_declares_no_hyper`, `tuf_src_mentions_no_hyper` | 83 verbatim, incl. "not in code and not in documentation" |
| `no_hyper_014_in_workspace`, `hyper_not_vendored` | 84 verbatim |
| `tuf_util_module_removed` | 93 ("`tuf/src/util.rs` must be gone") |
| `enforce_size_and_hash_module_exists` | 94 (file path, `EnforceSizeAndHash`, "still crate-private") |
| `tuf_lib_declares_enforce_size_and_hash` | 94 gives the exact line `mod enforce_size_and_hash;` |
| `tuf_src_has_no_safe_async_read` | 95 verbatim |
| `enforce_minimum_bitrate_module_exists` | 96 (file path, `EnforceMinimumBitrate`, "crate-private") |
| `tuf_hyper_repository_module_exists` | 97 + the `pub struct HttpRepositoryBuilder` / `pub struct HttpRepository` declarations at 106–123 |

Error `Display` strings the tests compare are published verbatim: `repository backend error
for {uri}` (150), `http error for {uri}`, `error getting {uri}: request failed with status
code {code}`, `metadata {path} at version {version} not found`, `target {path} not found`
(151). The default `User-Agent` `rust-tuf` is published (163). The full public API with
generic parameter order, defaults and bounds is published (106–140), and so is the
`RepositoryProvider<D>` / `Box<dyn RepositoryProvider<D> + Send + Sync>` requirement
(142–146). The dependency requirement strings `IF-07` checks are published as a TOML block
(32–70), and the zero rules (259–261) match `absent_when` exactly, rule for rule.

The one target the instruction deliberately does **not** restate — the percent-encode set —
is nevertheless observable, not hidden: it is pre-existing code in the starting workspace
(`URLENCODE_FRAGMENT` / `URLENCODE_PATH` in `tuf/src/repository/http.rs`, which
`solution/fix.patch` moves across unchanged). The instruction says so explicitly: lines
155–156 ("behaviour that exists today … or is the hyper-0.14 backend's behaviour retyped onto
hyper 1") and warns against re-deriving it from a published table instead of carrying it over
(180–183). A migration that moves the existing code satisfies it by construction.

Residual risk, recorded not failed: `enforce_size_and_hash_module_exists` and
`enforce_minimum_bitrate_module_exists` require the literal spelling
`pub(crate) struct <Name>`. The instruction states the name, the file, the `mod` declaration
and "crate-private", which `pub(crate)` is the canonical encoding of; the alternative
spelling `pub(in crate)` would fail the regex. Low probability, but the check is one token
narrower than the English requirement.

QC-12 INFO worklist reviewed: all flagged identifiers are Rust test-harness plumbing in
`source_files` (`tuf-hyper/tests/http_repository.rs`, `http_corpus.rs`), not strings the
library must produce.

## 2. Ambiguity — **PASS**

- No undefined terms; the target dependency set, module layout, public API and error strings
  are given as literal TOML/Rust blocks rather than prose.
- Success criteria are the two published commands (211–214:
  `cargo build --offline --workspace --lib --bins` and
  `cargo test --offline --workspace --lib --bins --tests --no-fail-fast`), and benchmarks and
  doc tests are explicitly out of scope (208).
- Referenced paths all exist in the bundle/image: `/usr/local/cargo/registry`,
  `tuf/src/repository/http.rs`, `tuf/tests/`, `interop-tests/tests/`. `CARGO_NET_OFFLINE=true`
  with "The container has **no network**" (17) matches the task network mode. "`Cargo.lock` is
  git-ignored … so you do not need to commit one" (21–22) pre-empts the usual lockfile
  ambiguity, and "Your own `.cargo/` configuration is ignored when your work is graded, and so
  is anything under `target/`" (24–25) pre-empts the other.
- The percent-encoding section (170–197) is the model treatment of a potentially ambiguous
  target: it states that the rule is cross-cutting, that the reference behaviour (not a
  specification table) is the target, and exactly where the encoded URI is observable.
- No stated rule lowers reward by being obeyed. The regression-guard gate is stated before it
  can bite ("**If any guard regresses, every scored group is zeroed**", 251–252) and obeying
  it is what a faithful migration does anyway. "Pin the target dependencies at exactly the
  versions given above" (224) agrees with `IF-07`, which also spells out that these are caret
  requirements and that an exact `=1.12.0` pin is *not* what is wanted — the two do not
  conflict.

## 3. Partial credit shape — **PASS (with recorded risk)**

- 13 groups: 3 regression guards registered at **weight 0.0** and 10 scored groups at weight
  1.0 (`test_outputs.py`: `weight=0.0 if _key in GUARD_GROUPS else 1.0`). This matches the
  instruction exactly (248–258: guards "carry no weight in the score … enforced as a gate
  instead"; "The behaviour score is therefore the fraction of the ten **scored** groups").
- The groups do not gate on one identical full condition: each scored group has its own 4–9
  named test functions, and `migration_contract` is measured by a static manifest read rather
  than by the test suite.
- No points for form alone: `absent_when` (no root `Cargo.toml`, no Rust sources under
  `tuf/src/`, `hyper` or `hyper 0.14` still in `tuf/Cargo.toml`) writes reward 0.0 before
  rewardkit runs; published at 259–261.
- One localised fault costs one scored group: 1/10 × 0.8 = **0.08** reward. Correct.
- Recorded risk (waiver needed): percent-encoding is asserted inside 7 of the 10 scored groups
  (`uri_percent_encodes_path_components`, `headers_request_targets_a_percent_encoded_uri`,
  `fetch_target_requests_a_percent_encoded_uri`, `missing_target_request_uri_is_percent_encoded`,
  `bad_status_target_error_carries_a_percent_encoded_uri`,
  `repository_error_carries_a_percent_encoded_uri`,
  `builder_repository_percent_encodes_target_paths`, plus the `http_corpus.rs::corpus_*` cases).
  A single encode-set divergence therefore fails 7/10 scored groups and costs ~0.56 reward.
  This is accepted rather than failed because (a) it is a *global* defect — every request URI
  the backend emits is wrong, so the loss is proportionate to the behavioural damage, not to a
  localised slip; (b) the coupling is disclosed in its own instruction section before it can
  surprise anyone (172–197, "a property of **every** request URI the HTTP backend builds, not
  of one isolated code path" and "Request construction is graded as a whole"); (c) the target
  is carried over from existing repository code, so the fault mode is an unforced rewrite.
- The guard gate is also all-or-nothing, but it gates on pre-existing behaviour that a faithful
  migration keeps for free, carries zero weight of its own, and is published verbatim.

## 4. Judge scope — **PASS**

- Cannot override failing tests: single `weighted-mean`, `test_outputs = 0.8, judge = 0.2`;
  an absent migration writes `{"reward": 0.0}` in `test.sh` before the rubric is assembled.
- Every criterion carries *"Do not judge whether the code passes the task's tests; the tests are
  scored separately."*
- Grades only the evidence it is given, and the narrowest of the four bundles:
  `files = ['/tmp/judge/changes.diff']` and **no** `atif-trajectory` — all 24 criteria are
  `evidence: repo_file`, so there is no agent-writable trajectory in the judge's inputs at all
  (`test.sh:3` "Diff-only variant … the judge reads /tmp/judge/changes.diff and nothing else").
  QC-11's trajectory-as-judge-input WARN does not apply to this bundle.
- No hidden rules: all 24 criteria (IF-01..07, IF-09, CQ-01..10, TS-01..06) ship in
  `tests/judge.toml`, binary, uniform weight 1.0, no negating annotations. Each traces to an
  instruction line — see `alignment.json`. `IF-06` and `IF-07` go further and pre-resolve the
  two places where a judge could otherwise invent a rule: `IF-06` states that the four aliased
  builder constructors are required surface and not a shim, and `IF-07` states that caret
  requirements are wanted and an exact pin is not.
- `CQ-05` excludes pre-existing TODO/FIXME markers that merely moved with the code, which is
  the QC-27 false-positive this criterion class usually trips over.
- Prompt-injection defence present in every criterion.

---

LANE4: PASS
