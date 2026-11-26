# TRUTH - awesome-artificial-intelligence: README validator, Python to Rust

## Provenance

- Upstream: https://github.com/owainlewis/awesome-artificial-intelligence (a curated Markdown list;
  the tooling is `scripts/validate_readme.py`, Python 3.13, standard library only).
- Fork: https://github.com/Zahgon/awesome-artificial-intelligence__
- Base commit: `ab1c3cceef8ab906586505a7a7a293f434280862` (upstream "docs: use neutral resource
  language (#283)").
- Reference commit: `ed349c39a0d5da9e27276edcd41ca37ef80a662f` ("Migrated from Python to Rust"),
  the only commit the fork has on top of the base.
- `solution/fix.patch` is `git diff --binary --full-index base..reference` **without two
  machine-local files** that the fork commit added: `.cargo/config.toml` (an `[env]` table that
  force-sets `TMP`/`TEMP`/`TMPDIR` to `C:\Users\...\AppData\Local\Temp`) and `rust-toolchain.toml`
  (`path = "C:\\Users\\...\\.rustup\\toolchains\\stable-x86_64-pc-windows-gnu"`). On Linux rustup
  refuses the toolchain path ("relative path toolchain"), and with the toolchain overridden the
  forced `TMPDIR` breaks `cargo test` (the doctest step cannot create its temp dir). Every other file
  of the reference commit is in the patch. The environment's cargo-cache stage drops toolchain pin
  files from its throwaway reference checkout before `cargo fetch` for the same reason.

### Corrections on top of the reference tree

The fork's reference commit approximated several CPython string and URL rules rather than
reproducing them. Measured against the base-commit Python module on CPython 3.13.15, the reference
tree was **wrong on 55,589 of 81,773 URL operations and 26,046 of 40,693 `validate_text`
operations**. Because the instruction requires urllib semantics and case-insensitive titles, those
were reference bugs, not permitted latitude, so `solution/fix.patch` now carries the corrected
tree:

- `src/lib.rs` link checking: socket timeout errors are converted into `LinkError::Other`, and a link-check
  result that cannot be delivered to the collector is logged.
- `src/lib.rs`: CPython scheme detection (first `:`, index > 0, ASCII-alpha first character, all of
  `scheme_chars`, lowercased); `lstrip` of `\x00`-`\x20` then removal of every `\t`, `\r`, `\n`;
  `_hostinfo` splitting on the last `@` and the **first** `:` with bracket handling and empty port
  becoming `None`; `SplitResult.port` with the `isdigit() and isascii()` rule, CPython's
  `repr`-based message, the 0-65535 range check and the 4300-digit `int()` limit; falsy port `0`
  dropped; `_checknetloc`'s NFKC check; `_check_bracketed_host` with a faithful port of
  `ipaddress.ip_address`; `urlunsplit`'s exact three-branch structure with the full 27-entry
  `uses_netloc`; and CPython's exact `\s` set in `RESOURCE_RE`.
- `src/pystr.rs` (new): Python `str.splitlines` (11 boundaries, `\r\n` as one, no trailing empty
  line), `str.strip` (which covers `\x1c`-`\x1f` where Rust's `trim` does not), real full
  `str.casefold`, `str.lower`, `repr` and NFKC.
- `src/unicode_tables.rs` (new, generated): the Unicode data those rules need, so the crate still
  depends on nothing but `regex = "1"`. The generator is an authoring-time tool kept **outside** the
  delivered tree, because `migration_contract` forbids any `*.py` file in the submission.

`classify_exception` was deliberately left alone. `str(ssl.SSLError("x"))` renders as `('x',)`, but
`instruction.md` defines `reason` as "the text Python interpolates as `{reason}`" and gives the
plain format, so the reference's verbatim rendering is the contract and the tests pin that.

Verification of the corrected tree: **0 divergences from CPython 3.13.15 across 90,777 independent
oracle operations** (4,777 structured plus 86,000 randomized), with no operation where the old tree
was right and the corrected tree wrong.

## What the reference solution does

- Deletes `scripts/validate_readme.py`, `tests/test_validate_readme.py`, `pyproject.toml` and
  `.python-version`, and switches the CI workflow from `python -m unittest` to `cargo test` plus
  `./target/release/validate_readme` (the workflow is outside the agent's workspace).
- Adds the Cargo package `awesome-artificial-intelligence` 0.1.0 (edition 2021, `regex = "1"`,
  `Cargo.lock` with regex 1.13.1) with `[lib] name = "validate_readme"` and
  `[[bin]] name = "validate_readme"`:
  - `src/lib.rs`: the two regexes (`OnceLock`), `USER_AGENT`, `Resource`, `Validation`, `Severity`,
    `ValueError`, a hand-written `urlsplit`/`urlunsplit` subset and `normalize_url`, `validate_text`
    (insertion-ordered category bookkeeping, then duplicate title/URL pass), `classify_status`,
    `LinkError` + `classify_exception`, `check_link` (minimal std-only HTTP/1.1 client: HEAD, GET
    fallback on 405/501, 15 s timeouts), `check_links` (8 scoped worker threads, sorted output) and
    `validate_churn`.
  - `src/bin/validate_readme.rs`: hand-rolled argument parsing (`README`, `--check-links`,
    `--base REV` / `--base=REV`), `git show`, the `WARNING:` / `ERROR:` / `Validated ...` output and
    exit codes.
  - `tests/test_validate_readme.rs`: the 12 upstream unittest cases, one `#[test]` each.

## Verification

- Profile: `rust`. The verifier copies the submission to a scratch tree, replaces `tests/` with the
  hidden suite, runs `cargo test --no-run --offline`, then one `cargo test --test <stem>` per group.
  `tests/common/mod.rs` (assertion helper, scratch dirs, a closed-port helper and a stub HTTP/1.1
  server on 127.0.0.1) and `tests/fixtures/` (the base README and archive README) belong to no group
  by themselves.
- Hidden tests and where they come from. Every expected value was produced by the **Python script at
  the base commit** (CPython 3.13), not by the Rust reference:
  - `test_validate_readme.rs`: the reference's port of the 12 upstream cases, unchanged.
  - Hand-picked behaviour suites generated from Python results: `entry_grammar_test.rs` (8),
    `categories_test.rs` (7), `duplicates_test.rs` (6), `normalize_url_test.rs` (7),
    `error_order_test.rs` (3), `churn_limits_test.rs` (8), `churn_identity_test.rs` (8).
  - `status_classification_test.rs` (8) and `exception_classification_test.rs` (6): the message
    templates of `classify_status` / `classify_exception`.
  - `link_check_test.rs` (9): `check_link` / `check_links` against the stub server (HEAD statuses,
    GET only after 405/501, User-Agent, refused http/https connections, sorting). The same routes
    were replayed against the Python `check_link` to confirm every message.
  - `cli_test.rs` (9): the binary via `CARGO_BIN_EXE_validate_readme`, including `--check-links`
    against a closed port and `--base` on a throwaway git repository under `CARGO_TARGET_TMPDIR`.
    Each scenario was replayed against `python scripts/validate_readme.py` (identical stdout, stderr
    and exit code; for the unreadable-file and failing-`git show` cases only "non-zero, no summary"
    is asserted).
  - `repository_readme_test.rs` (5): the repository README (77 resources, 33 in Learn, 14
    categories) and the archived README (4 empty-category errors), churn between them.
  - Differential corpora from a seeded generator: `parity_validate_test.rs` (160 documents, 562
    resources, 1710 errors), `parity_normalize_test.rs` (269 normalized URLs + 55 `ValueError`s),
    `parity_churn_test.rs` (100 revision pairs).
  - `migration_contract_test.rs` (4): package name/version, lib + bin targets, Python tooling
    removed (no `.py` outside `tests/` and `target/`), every documented signature and type shape.
- Groups: 17 (`upstream_suite`, `entry_grammar`, `categories`, `duplicates`, `url_normalization`,
  `error_order`, `status_classification`, `exception_classification`, `link_checking`,
  `churn_limits`, `churn_identity`, `cli`, `repository_readme`, `validate_parity`, `url_parity`,
  `churn_parity`, `migration_contract`). `migration_contract` is the gate.
- Excluded: nothing from the reference suite. The CLI `--check-links` path is only exercised against
  a refused port (no TLS is possible offline).
- Absent rule: `Cargo.toml` or `src/lib.rs` missing at the root means every group scores 0.
- Expected: oracle (reference) 1.0 on tests; nop (untouched Python workspace) 0.0.
- All 124 hidden `#[test]` functions pass on the reference (`cargo test --offline`), 17 groups of 17.
- Artifacts: Rust bundles exclude only `target/` (plus caches) from the `/workspace` artifact and
  the judge diff. tar matches exclude names at any depth, so the generic `bin`/`obj` entries would
  drop `src/bin/validate_readme.rs` and the separate verifier could not build the crate.

## Pitfalls

- `RESOURCE_RE` needs `https://`, a non-empty title without `]`, a URL without `)` or whitespace and
  exactly `): ` before a non-empty description. `- [ ] task` and `- [x](http://...)` are malformed
  entries, while `* [..]`, `  - [..]` and `-[..]` are not entries at all.
- The period rule looks at the raw description (`"Done. "` fails) but the stored description is
  trimmed.
- Category bookkeeping is a Python dict keyed by (section, category): a repeated heading keeps the
  first insertion position but takes the new line number and a zero count. Empty-category errors come
  after all per-line errors, and duplicate/invalid-URL errors come last, title before URL per line.
- `normalize_url` is urllib, not a URL crate: user info is dropped, the query is kept, `:443` is only
  dropped for `https`, `00443` is 443, and `example.com:bad` must raise CPython's exact message.
- `check_links` must sort both lists; worker completion order is not the output order.
- `validate_churn` keys by case-insensitive title, so a pure title-case change is not a change, and
  "foundational" means section `learn` case-insensitively, not "contains learn".
- Resolved deviations. The empty port, falsy port `0`, out-of-range and `+1` ports, bracketed IPv6
  hosts, `https:///x`, `str.casefold` title folding and `str.splitlines` line splitting were all
  reference approximations; the corrected tree reproduces CPython exactly and the hidden suite now
  pins every one of them. See "Corrections on top of the reference tree" above.
- Known reference deviations from Python that the hidden suite deliberately does **not** pin (a port
  matching either side passes):
  - The reference HTTP client does not speak TLS (every reachable `https://` link becomes
    `unreachable link ... (TLS not supported by builtin client)`), omits the query from the request
    target, does not follow redirects and reports a read timeout as `link check interrupted`. Link
    tests use plain `http://`, query-free paths, no redirects and no timeouts.
  - An unreadable README or a failing `git show` exits 2 in the reference and 1 (traceback) in
    Python; tests only require a non-zero status without the summary line.

## Hardening pass

A real Opus 5 trajectory scored **0.9357** on this task (17/17 groups, judge 0.6786). The run passed
every group, so the suite was widened in place: the group count stays at 17, no group was split or
renamed, and every pre-existing test is untouched. Each new case is recorded from the base-commit
Python module on CPython 3.13.15 and passes on the corrected reference tree.

Eleven groups gained one recorded table each, drawing on **eight independent root causes** rather
than one defect wearing many hats:

| Group | Added | Why a careful port that reads the source and probes the original still misses it |
|---|---|---|
| `upstream_suite` | — | the 12 ported upstream cases; a correct port passes on merit |
| `entry_grammar` | 84 cases | CPython's `re` `\s` matches `\x1c`-`\x1f` but the `regex` crate's does not, so a URL containing them is a malformed entry in Python and a valid one in Rust; `str.strip` also covers those four where `trim` does not |
| `categories` | 40 cases | the same four characters in a heading change the stored category name, so empty-category bookkeeping and error text diverge |
| `duplicates` | 141 cases | duplicate titles key on `str.casefold`, not `to_lowercase`; the two differ on 125 printable code points (`ß`, final sigma, `ﬁ`, U+0345, the FB00 ligatures). `to_lowercase` looks like the obvious Rust equivalent and passes every ASCII probe |
| `url_normalization` | 202 cases | `urlunsplit`'s three-branch structure, the full 27-entry `uses_netloc` (`rtsps`, `wss`, `itms-services` are easy to miss), `_checknetloc`'s NFKC check, `_check_bracketed_host`, and port shapes such as `""`, `0`, `+80`, `65536`, Arabic-Indic digits and the 4300-digit `int()` limit |
| `error_order` | 72 cases | `str.splitlines` breaks on 11 boundaries, so `\x0b`, `\x0c`, `\x1c`-`\x1e`, `\x85`, U+2028/2029 shift every reported line number; combined with casefold this reorders the whole error list |
| `status_classification` | — | identical in both trees; nothing fair to add |
| `exception_classification` | — | the instruction pins the plain `{reason}` interpolation, which a correct port reproduces |
| `link_checking` | — | no TLS is possible offline, so the surface is already fully pinned |
| `churn_limits` | 54 cases | churn keys use `casefold`, so a casefold-colliding title pair is one resource to Python and two to a `to_lowercase` port, moving the net-additions and foundational counts across their thresholds |
| `churn_identity` | 54 cases | same casefold keying decides whether a title change counts as a change at all |
| `cli` | 45 cases | the binary surfaces the same string rules through stdout, stderr and exit code, so the divergence is observable end to end |
| `repository_readme` | — | the real README contains none of these constructs; a correct port passes |
| `validate_parity` | 54 cases | recorded `validate_text` corpus over the same string rules |
| `url_parity` | 1800 cases | recorded `normalize_url` corpus drawn from an 86,000-op randomized fuzz run, disjoint from `url_normalization`'s structured inputs |
| `churn_parity` | 54 cases | recorded `validate_churn` corpus over casefold-colliding revision pairs |
| `migration_contract` | — | the gate; it must stay passable |

The 125 casefold-divergent code points are split into seven disjoint slices, one per casefold-owning
group, so no two groups can fail for the same input and the groups stay independent.

Measured with the bundle's own `tests/test_outputs.py` against this `tests/config.json`:

| Tree | Groups | Reward (judge 0.6786) |
|---|---|---|
| Reference via `solution/solve.sh` | 17 / 17 | 0.9357 |
| The Opus 5 delivery that scored 0.9357 | **6 / 17** | **0.4181** |
| nop (untouched Python workspace) | 0 / 17 | 0.1357 |

The reference scored 17/17 in three consecutive runs. The delivery fails only the eleven new tests;
every pre-existing test in those same files still passes on it, which is what keeps the widening
honest rather than a rewrite of the task.

## Deliverables

| ID | Deliverable | Verified by |
|---|---|---|
| D1 | Ported upstream unittest suite | test group `upstream_suite` |
| D2 | Resource entry grammar, trimming, heading levels, period rule | test group `entry_grammar` |
| D3 | Section/category tracking and empty-category errors | test group `categories` |
| D4 | Duplicate title / URL detection and invalid URLs | test group `duplicates` |
| D5 | `normalize_url` with urllib semantics and CPython `ValueError` | test group `url_normalization` |
| D6 | Exact error ordering | test group `error_order` |
| D7 | `classify_status` and `Severity` | test group `status_classification` |
| D8 | `classify_exception` and `LinkError` | test group `exception_classification` |
| D9 | `check_link` / `check_links` HTTP behaviour | test group `link_checking` |
| D10 | Churn thresholds and validity guard | test group `churn_limits` |
| D11 | Churn change detection | test group `churn_identity` |
| D12 | `validate_readme` binary | test group `cli` |
| D13 | Repository and archive README results | test group `repository_readme` |
| D14 | `validate_text` parity corpus | test group `validate_parity` |
| D15 | `normalize_url` parity corpus | test group `url_parity` |
| D16 | `validate_churn` parity corpus | test group `churn_parity` |
| D17 | Cargo package, targets, public API, Python removed | test group `migration_contract` |
