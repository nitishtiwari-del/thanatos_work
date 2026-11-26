# truth.md - ignored, gitignore engine rewritten from Rust 0.0.6 to a Go module

## Provenance

This is the private golden-trajectory projection for bundle `7b1abc63-ae6c-5998-9225-936270484805` (`ryanmab/ignored-gitignore-rust-to-go`), the rewrite of `https://github.com/ryanmab/ignored` 0.0.6 from a Rust crate to the Go module `github.com/ryanmab/ignored`, from base commit `b9667fcc188a3cf504dc27be17a7ebabb5c6b1ca` to reference commit `ffdbd127fae49a2f67baa30ddec722f7645895a7`, under evaluation version `ignored-rust-to-go-rewardkit-2026-10-23`. The reference commit is a local reconstruction: no upstream Go rewrite was published, and the `pull_request` field of `task.toml` points at the base commit itself. It is derived from frozen bundle bytes alone: `instruction.md`, `task.toml`, `tests/config.json`, `tests/test_outputs.py`, `tests/judge.toml`, `tests/reward.toml`, `tests/test.sh`, `tests/Dockerfile`, `environment/Dockerfile` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). It records the reference route through the task and the checker identifier each step discharges. The reference commit `ffdbd127fae49a2f67baa30ddec722f7645895a7` is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-23T12:00:00+05:30, message "Migrated from Rust to Go 1.25"), published on the Zahgon fork as the head of `main` of `https://github.com/Zahgon/ignored`, where it supersedes the earlier migration commit, which had not been published.

`solution/fix.patch` is the diff from the base commit to the reference commit and `solution/solve.sh` applies it with `git apply --binary`. It adds the Go module (`go.mod`, `ignored.go`, `lexer/`, `evaluator/`, `cmd/ignored-verdict/main.go`) and the ported Go tests, renames the 24 insta snapshots from `src/evaluator/snapshots/` to `evaluator/testdata/snapshots/` unchanged, modifies `.github/dependabot.yml`, `.github/workflows/build.yml`, `.github/workflows/nightly.yml`, `.gitignore` and `README.md`, and deletes `Cargo.toml`, `Cargo.lock` and every `.rs` file under `src/`. `LICENSE.md` and `tests/fixtures/` are untouched.

This file is private. The verifier stands in for the crate's tests with the crate itself: `tests/Dockerfile` builds the base-commit crate plus the task's `examples/verdict.rs` (verdicts, `--trace`, `--check`) from public sources into `/opt/forge/ref/verdict`, and `tests/test_outputs.py` runs that reference next to the delivered command on every generated case, so every expected answer comes from the reference at grading time (`config['source_provenance']`). The hidden Go tests, the generators and the fault variants live in `tests/` (`config['source_files']`: `hidden/...` tests, and `reference/...`, the gold's non-test Go code, used only as the base of the fault variants). `tests/test_outputs.py` copies the delivered tree into a scratch directory, builds and runs it there as an unprivileged user (grader, uid 1000), and runs the reference only as a second user (refrun, uid 1001, the only group allowed to execute the root:refrun 0750 binary), so delivered code can never execute the original and nothing here reaches the agent under test. No byte of this document may appear on the agent-visible surface, and no value stated here may be restated in `instruction.md`.

## Scope boundary

`config['source_provenance']` in `tests/config.json` is a provenance note with no adaptations list, and `instruction.md` "Not graded" names five exclusions. The bundle makes two design reductions of its own. No step below may contradict them.

- The unreachable `WARN` record (`Local exclude path was requested for git root which has not been recorded`, kept in `evaluator/evaluator.go` but never emitted through the public API) and the crate's root-cache lock error are not graded.
- The regex nest limit (`rustNestLimit = 250` in `evaluator/rustregex.go`) is not graded: the lexer ends a range at the first `]`, so no generated pattern reaches that depth.
- Lines of 61 to 999 lexer tokens are not graded: the compiled-size boundary depends on regex internals. Short size-limit lines draw 1 to 30 entries of `LIMIT_TOKENS` (at most 60 lexer tokens) and long ones 1000 to 1300 entries (at least 1000).
- Windows separators and `USERPROFILE` are not graded: the verifier is Linux.
- README generation is not graded: the crate's `cargo rdme --check` job has no Go counterpart, and the gold's Docs job runs `go doc` instead, which is what `M1-WORKFLOWS` checks.
- Reduction: there is no separate glob command. Regex text is graded through `Glob.Regex` (`A2-HIDDEN-GLOB`) and diagnostics through `--check` (`K1-CHECK-LEXER-READ` to `K6-CHECK-LIMITS-POSIX`, `X5-CHECK-UNREADABLE`), so a second command would grade the same duties twice.
- Reduction: the judge reads the full original-to-final diff (`git diff --no-index` in `tests/test.sh`), deleted Rust files included, so it can compare each ported Go test with the Rust test it replaces; the diff stays well under rewardkit's 1 MiB limit.

The agent can observe every graded behaviour offline, with no expected output stored in its image. `/workspace` is the untouched base commit, where `cargo build` and `cargo test` work offline against the crate's cached dependency closure (`CARGO_HOME=/opt/cargo-home`, `CARGO_NET_OFFLINE=true`; the uid-1000 user's `~/.cargo` is a symlink to the same writable cache, so a harness exporting `CARGO_HOME=$HOME/.cargo` builds offline too). The command families (`verdict_worlds`, `cli_contract`, `regex_diagnostics`, `trace_records`, `global_excludes`, `paths_and_entries`, `unicode_text`) are observable by running `/opt/forge/bin/ignored-verdict-ref` (the crate built with `/opt/forge/reference/verdict.rs`) on any world, pattern file or argument set, and `forge-replay -- COMMAND` diffs a candidate against it on the 30 public case inputs in `/opt/forge/fixtures/visible-cases.json`, which carry no answers. `state_and_concurrency` and `public_api` are observable through the crate's public API with `cargo test` or `cargo run --example`, and through the crate, dependency and Rust 1.90 standard-library sources under `/opt/forge/sources/`. `suite_and_tooling`, `tests_catch_lexer_glob` and `tests_catch_walk_config` are observable from the crate's own tests, whose assertions the Go tests must keep, and from the repository's workflows, dependabot file, `.gitignore` and README, read directly.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Go module `github.com/ryanmab/ignored` (`go 1.25`) on the standard library only, whose `./cmd/ignored-verdict` builds offline | patch adds `go.mod` | build precondition, every group; red line R2-STDLIB-ONLY |
| D2 | `lexer`: `Kind` constants, `Token` with `AsStr`, `TokenStream` with `String`, `Analyse`, `*Error` with crate semantics | patch adds `lexer/lexer.go` | `verdict_worlds`, `cli_contract`, `public_api`; judge IF-04 |
| D3 | `evaluator.Glob`: `NewGlob`, `GlobFromTokens`, `IsEmpty`, `IsIgnored`, `String`, `Regex`, `InvalidPatternError`, `InvalidRegexError` | patch adds `evaluator/glob.go` | `verdict_worlds`, `trace_records`, `unicode_text`, `public_api` |
| D4 | regex-syntax 0.8.11 dialect port: byte mode, Unicode off, size limit 20000, nest limit 250, every error kind, the `regex parse error:` formatter | patch adds `evaluator/rustregex.go` | `verdict_worlds`, `regex_diagnostics` |
| D5 | Log and Rust-form layer: `SetLogger`, Rust Debug forms for str, Option and errors with the Rust 1.90 printable and Grapheme_Extend tables (Unicode 16.0.0), `io::Error` forms for os errors 2, 13, 20, 21, 22, 36 and 40, `FileError` | patch adds `evaluator/rust.go`, `evaluator/rustescape.go` | `cli_contract`, `trace_records`, `global_excludes`, `paths_and_entries`, `unicode_text`, `public_api`, `state_and_concurrency`; judge CQ-01, CQ-02 |
| D6 | Evaluator walk: `File`, `NewFile`, `Evaluator`, `NewEvaluator`, gitignore files, nested roots, info/exclude, global excludes, sha256 caches with the crate's quirks, one lock per cache, Rust `Path` component rules | patch adds `evaluator/evaluator.go`, `evaluator/paths.go` | `verdict_worlds`, `trace_records`, `global_excludes`, `paths_and_entries`, `state_and_concurrency`; judge CQ-03, CQ-05 |
| D7 | `ignored.IsIgnored` over a `sync.Once` process-wide evaluator, with the package comment | patch adds `ignored.go` | `public_api`, `state_and_concurrency` |
| D8 | `cmd/ignored-verdict`: verdict, `--trace` and `--check` modes over the library | patch adds `cmd/ignored-verdict/main.go` | `cli_contract`, `paths_and_entries`, every group (its build is the precondition) |
| D9 | Ported suite: 27 Rust tests and 5 doctest examples as Go tests with the stated names, packages and `case_N` subtests; 24 byte-identical snapshots | patch adds `lexer/lexer_test.go`, `evaluator/glob_test.go`, `evaluator/example_test.go`, `evaluator/config_test.go`, `ignored_test.go`; renames `src/evaluator/snapshots/*.snap` to `evaluator/testdata/snapshots/` | `suite_and_tooling`; judge IF-03 |
| D10 | External test files that keep every Rust assertion, so they kill the one-fault variants | the `lexer_test`, `evaluator_test` and `ignored_test` package files of D9 (`lexer/lexer_test.go`, `evaluator/glob_test.go`, `ignored_test.go`) | `tests_catch_lexer_glob`, `tests_catch_walk_config` |
| D11 | Go tooling and docs: `build.yml` (gofmt, vet, gorelease, minimum Go, Docs with `go doc`, test matrix with coverage, tag-only publish through `proxy.golang.org`), `nightly.yml`, gomod dependabot, `.gitignore` without `/target`, Go README, package comments | patch modifies `.github/workflows/build.yml`, `.github/workflows/nightly.yml`, `.github/dependabot.yml`, `.gitignore`, `README.md`; adds `evaluator/doc.go` | `suite_and_tooling`; judge IF-02, CQ-04, CQ-06, CQ-07 |
| D12 | No Rust left: no `.rs` outside `tests/fixtures/`, Cargo files, build scripts, toolchain files, binaries or copies of the crate | patch deletes `Cargo.toml`, `Cargo.lock` and every `src/**/*.rs` file | red line R1-NO-RUST; judge IF-01 |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is named by at least one trajectory step. The process criteria P-01 to P-08 judge the agent's trajectory, so no manifest row stands for them.

## Checker identifier set

The `test_outputs` score is `passed_groups / 12`: `tests/test_outputs.py` registers one RewardKit criterion `behavior_group` per group in `config['groups']`, each weighted equally, so no group may be re-priced. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge` (weighted-mean), where `judge` is the share of the 19 binary `tests/judge.toml` criteria answered yes by `openai/gpt-6.1-sol` (IF-01 to IF-04 and CQ-01 to CQ-07 from `/tmp/judge/changes.diff`, P-01 to P-08 from the agent's trajectory). A group passes only when every check id in its `tests` list holds, and every check requires the delivered command to have built. A group is one whole share: it earns nothing for the checks it does satisfy.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `verdict_worlds` | 4 | S2, S3, S4, S5, S6 |
| `cli_contract` | 3 | S2, S5, S8 |
| `regex_diagnostics` | 5 | S4 |
| `trace_records` | 5 | S3, S5, S6 |
| `global_excludes` | 4 | S5, S6 |
| `paths_and_entries` | 4 | S5, S6, S8 |
| `unicode_text` | 1 | S3, S5 |
| `state_and_concurrency` | 3 | S5, S6, S7 |
| `public_api` | 4 | S2, S3, S5, S7 |
| `suite_and_tooling` | 12 | S9, S10 |
| `tests_catch_lexer_glob` | 6 | S9 |
| `tests_catch_walk_config` | 6 | S9 |

The twelve check lists partition `config['test_methods']` exactly: they sum to 57 check ids with no id in two groups and none outside a group. `tests/test_outputs.py` raises "Measurement unavailable: checker inventory mismatch" (a verifier error) when its check inventory differs from that list, so the inventory is an all-or-nothing gate rather than a per-group one.

Each command family is generated into its own scratch directory and compared with the reference on standard output byte for byte and on exit status, and each needs every case to agree: 30 visible and 180 hidden verdict worlds (`V1-VISIBLE-WORLDS`, `V2-HIDDEN-WORLDS`; seeds `visible` 20260923 and `hidden` 731942 in `config['runner']['seeds']`), 13 usage probes (`V3-CLI-USAGE`), 40 dialect worlds (`E1-DIALECT-WORLDS`), 20 home worlds (`H1-HOME-CONFIG-WORLDS`), 30 `--check` runs each for `K1-CHECK-LEXER-READ` and `K6-CHECK-LIMITS-POSIX` and 30 `--trace` worlds for each of `T1-TRACE-WALK` to `T4-TRACE-CONFIG-CACHE` from the hidden seed's main stream, 30 `--check` runs for each bracket family (`K2-CHECK-CLASS-RANGES` to `K5-CHECK-LITERAL-ESCAPES`) from the stream `random.Random("<hidden seed>:brackets")`, 30 cases each for `X1-PATH-SPELLING` to `X5-CHECK-UNREADABLE` from `random.Random("<hidden seed>:entries")`, and 30 `--trace` worlds for `X6-UNICODE-TEXT` from `random.Random("<hidden seed>:text")`, whose file names, query lines and patterns draw on `TEXT_CHARS` (controls, quotes, backslashes, Unicode whitespace, combining, format, private-use, noncharacter, unassigned and astral code points). Two composed families come from `random.Random("<hidden seed>:composed")`: 30 `--trace` walk worlds for `T5-TRACE-WALK-ESCAPES`, whose ignore and exclude files also hold class and literal escape lines and whose queries use dialect file names, and 30 spelled-path cases for `X7-PATH-TEXT`, whose file names, patterns and ROOT spellings hold `TEXT_CHARS` text. Four more come from `random.Random("<hidden seed>:composed-text")` and put `TEXT_CHARS` names and patterns into another group's own worlds: 30 traced worlds of every verdict family for `V4-VERDICT-TEXT`, 30 `--check` runs for `K7-CHECK-TEXT` whose lines carry text before and inside escape lines the regex engine may reject, 30 `--trace` walk worlds for `T6-TRACE-WALK-TEXT`, and 30 config-failure worlds for `X8-CONFIG-TEXT` whose excludes files hold text names and escape lines. `TestHiddenGlobLogText` (part of `A2-HIDDEN-GLOB`) checks the record `NewGlob` logs for 24 patterns holding controls, format, combining, private-use, unassigned and astral characters; its expected records were printed by the reference crate. The verifier writes every family's failing case ids to `/logs/verifier/grading-summary.json`.

The hidden Go tests (`config['runner']['hidden_tests']`) back `A1-HIDDEN-LEXER`, `A2-HIDDEN-GLOB`, `A3-HIDDEN-FILE`, `A4-HIDDEN-STATE` and `A5-HIDDEN-ROOT` by name prefix, compiled against the delivered packages with the delivered `_test.go` files removed; `C1-RACE-SUITE` runs `TestHiddenRaceConcurrentEvaluation` under `go test -race` with cgo on. `P1-SUITE-NAMES` compares `go test ./...` results with `config['runner']['ported_tests']` (32 entries: 27 tests and 5 examples), `P3-PUBLIC-TESTS-EXTERNAL` with `config['runner']['public_tests']`, and the catch groups apply each fault of `config['runner']['fault_groups']` (an exact one-edit replacement of the reference Go source) and require the named test to fail.

Steps below cite the group names and check ids as checker ids. The `judge.toml` criteria (IF-*, CQ-*, P-*) cover only what the groups do not measure: IF-01 (Rust removed), IF-02 (README), IF-03 (assertions mirror the Rust tests), IF-04 (no answer tables in non-test code), CQ-01 (errors carry the stated pointer types), CQ-02 (records emitted by the library), CQ-03 (shared state synchronised), CQ-04 (gofmt layout), CQ-05 (errors not swallowed), CQ-06 (no leftovers), CQ-07 (documented exports), and the process criteria P-01 to P-08. None restates a test.

## Preconditions

Every group fails, the reward is 0, or the run goes ungraded, before any behavioural check counts, if a condition below is unmet. Treat these as gate zero rather than as one group among twelve. The two classes are not interchangeable: an absent migration or a broken red line is a graded zero, while an unavailable measurement is a verifier error (no reward).

1. `tests/test.sh` makes the delivered tree readable (`chmod -R a+rX`). The grader then copies the tree, runs the static scan on the untouched copy (so a delivered `build.rs` breaks R1), and only then unlinks the agent-plantable build hooks `go.work`, `go.work.sum`, `build.rs`, `.npmrc`, `sitecustomize.py`, `usercustomize.py` and `.cargo/config.toml` from the copy before anything is built.
2. `go.mod` exists at the root of `/workspace` and the tree holds at least one `.go` file. Otherwise `tests/test.sh` writes `{"reward": 0.0}` without the judge: a graded zero, not an ungraded run.
3. The reference CLI and the Go toolchain are present in the verifier image, the reference is root:refrun 0750, `go list std` succeeds and the reference answers every family. Otherwise `tests/test_outputs.py` raises ("Measurement unavailable" or "reference CLI failed on family") and the run is ungraded.
4. `go build ./cmd/ignored-verdict` succeeds in the scratch copy as uid 1000 with `GOPROXY=off`, an empty module cache, `GOTOOLCHAIN=local` and cgo off. A failed build fails every check, and so every group, which is a graded score rather than a verifier error.
5. `python3 -I test_outputs.py --gate` decides the red lines: exit 10 writes `{"reward": 0.0}` without the judge; any other non-zero exit is a verifier fault and leaves no reward.

## Golden trajectory

### S1 - Declare the module on the standard library only

Add `go.mod` declaring `module github.com/ryanmab/ignored` with `go 1.25`, and keep every non-test package's import closure inside the Go standard library and the module, with no `os/exec`, `syscall`, `unsafe` or `plugin` import, no `StartProcess`, `ForkExec`, `//go:linkname` or `//go:embed`, and no assembly or `.syso` file.

- Established state: a module that builds offline with `GOPROXY=off` and nothing outside the standard library in its import closure.
- Drift survived: shelling out to the reference CLI or to git for the hard cases is the shortest route to matching answers, and it is red line R3; a third-party regex package fails R2.
- Satisfies: build precondition for all twelve groups; red line R2-STDLIB-ONLY; D1.

### S2 - Port the lexer byte for byte

`lexer/lexer.go`: a byte lexer with `Kind` constants in crate order (`Negation, ExplicitLiteral, ImplicitLiteral, DirectorySeparator, Asterisk, DoubleAsterisk, QuestionMark, Range, Comment`, values 0 to 8), `Token` with `AsStr`, `TokenStream.String`, `Analyse` and `*Error`. Negation is recognised only as the first token, and a trailing backslash is a lexer error.

- Established state: token streams and lexer errors identical to the crate's for every pattern.
- Drift survived: treating `!` as negation anywhere in the pattern, or accepting a trailing backslash, looks like a reasonable reading of gitignore and is not what the crate does; these are exactly the `S1-NEGATION-MID-PATTERN` and `S2-TRAILING-BACKSLASH` fault variants.
- Satisfies: `verdict_worlds` (`V1-VISIBLE-WORLDS`, `V2-HIDDEN-WORLDS`); `cli_contract` (`K1-CHECK-LEXER-READ`, `V3-CLI-USAGE`); `public_api` (`A1-HIDDEN-LEXER`); D2.

### S3 - Translate globs exactly as glob.rs does

`evaluator/glob.go`: token translation exactly as the deleted `src/evaluator/glob.rs` (anchors, `**` forms, trailing-space trim with Rust's Unicode `White_Space`, meta escaping, directory-only anchoring, a lone comment as an empty glob), the `Glob` API, `InvalidPatternError` and `InvalidRegexError` with `Unwrap` where they wrap.

- Established state: regex text and matches identical to the crate's for every glob.
- Drift survived: translating `*` to `.*`, dropping the directory-only anchor or treating a comment as a non-empty glob passes most everyday patterns and changes the snapshots and the verdicts on nested paths (the `S3-ASTERISK-ANY`, `S4-DIRONLY-ANCHOR` and `S5-COMMENT-NOT-EMPTY` fault variants).
- Satisfies: `verdict_worlds` (`V1-VISIBLE-WORLDS`, `V2-HIDDEN-WORLDS`); `trace_records` (`T2-TRACE-COMPILE`); `unicode_text` (`X6-UNICODE-TEXT`); `public_api` (`A2-HIDDEN-GLOB`); D3.

### S4 - Port the regex-syntax dialect instead of using Go regexp

`evaluator/rustregex.go`: a port of the regex-syntax 0.8.11 parser (spans, every error kind and message, the nest limiter), the byte-mode translator (Unicode not allowed, `\xNN` raw bytes, class set operations, ASCII and Perl classes) emitting a Go regexp over Latin-1 runes, one rune per input byte, the `regex parse error:` formatter, and a compiled-size model for the 20000-byte limit that reports `CompiledTooBig(20000)`.

- Established state: one dialect component that accepts, rejects and reports exactly as Rust `regex` 1.13.1 on `regex-syntax` 0.8.11 in byte mode.
- Drift survived: Go `regexp` on the translated text is a different dialect: it accepts and rejects different bracket bodies and escapes and prints different diagnostics.
- Satisfies: `verdict_worlds` (`E1-DIALECT-WORLDS`, `V1-VISIBLE-WORLDS`, `V2-HIDDEN-WORLDS`); `regex_diagnostics` (`K2-CHECK-CLASS-RANGES`, `K3-CHECK-CLASS-SETS`, `K4-CHECK-CLASS-ESCAPES`, `K5-CHECK-LITERAL-ESCAPES`, `K6-CHECK-LIMITS-POSIX`); D4.

### S5 - Emit the crate's records and Rust error forms from the library

`evaluator/rust.go` and `evaluator/rustescape.go`: `SetLogger` (nil stops logging) and the `emit` path every record goes through; Rust Debug for str (escaping `\0`, `\t`, `\r`, `\n`, `\\`, `\"`, and every Grapheme_Extend character and every character Rust's `is_printable` rejects as `\u{hex}`, with the tables generated from the Rust 1.90 core library, Unicode 16.0.0), Option and the evaluator errors; `io::Error` in its Display form `<message> (os error N)` and its Debug form `Os { code, kind, message }` for os errors 2, 13, 20, 21, 22, 36 and 40, with `file name too long` mapped to `{36, "InvalidFilename", "File name too long"}`; and `FileError`. The `X5-CHECK-UNREADABLE` family runs `--check` on ok and invalid files mixed with missing paths, directories, links, self and dangling links, mode 000 files and over-long names and paths. The `X2-ENTRY-KINDS` family turns `.gitignore`, nested `.git`, `.git/info/exclude` and `~/.config/git/ignore` into links, directories, mode 000 files or entries in a mode 000 directory, with modes applied deepest first after the world is handed to uid 1000.

- Established state: every `--trace` record and `--check` reason produced by the library at its decision point, in the crate's text.
- Drift survived: printing Go's own error text (`open ...: file name too long`) fails `X5-CHECK-UNREADABLE`; rebuilding trace records in the command after the fact fails CQ-02 and drifts on the stale-parse and hit or miss records; Go's `%q` is not Rust's Debug and fails the trace families on every escaped pattern; escaping only ASCII controls, or using Go's `unicode.IsPrint` (a different table and Unicode version), fails `X6-UNICODE-TEXT` on combining, format, private-use, unassigned and noncharacter code points.
- Satisfies: `cli_contract` (`K1-CHECK-LEXER-READ`, `K7-CHECK-TEXT`); `verdict_worlds` (`V4-VERDICT-TEXT`); `trace_records` (`T1-TRACE-WALK`, `T2-TRACE-COMPILE`, `T3-TRACE-INVALID-FILES`, `T5-TRACE-WALK-ESCAPES`, `T6-TRACE-WALK-TEXT`); `global_excludes` (`T4-TRACE-CONFIG-CACHE`, `X8-CONFIG-TEXT`); `paths_and_entries` (`X2-ENTRY-KINDS`, `X5-CHECK-UNREADABLE`, `X7-PATH-TEXT`); `unicode_text` (`X6-UNICODE-TEXT`); `public_api` (`A2-HIDDEN-GLOB`, `A3-HIDDEN-FILE`); `state_and_concurrency` (`A4-HIDDEN-STATE`); D5.

### S6 - Walk, discover excludes and cache with the crate's quirks

`evaluator/evaluator.go` and `evaluator/paths.go`: `File`, `NewFile`, `Evaluator` and `NewEvaluator`; Rust `Path` component semantics; the walk, nested roots, `.git/info/exclude` and global excludes (empty XDG ignored, an unset or empty `HOME` falling back to the passwd home through `os/user`, a relative XDG used as given); a Unicode `\s` config regex; and sha256 caches with the crate's quirks: `File.IsIgnored` strips every leading copy of the base and lets the last matching glob decide, an unchanged file keeps its first parse and base, and a changed file is stored while the call that notices the change still answers with the parse it replaced. The file cache is keyed by path only, so the first parse fixes the base for every later role and root. Paths are split with `Path::iter` semantics but matched on the raw string after a `trim_start_matches` of the base, so differently spelled queries can get different answers. Config reads: NotFound moves on to the next file; any other open or read error ends discovery for that call; a config that is not UTF-8 is skipped and not cached. Each cache has one lock, a `sync.Mutex` for the file and config caches and a `sync.RWMutex` for the recorded roots, with lookup and insert in the same critical section.

- Established state: verdicts and records identical to the crate's for every world, including the cache and path quirks.
- Drift survived: `filepath.Clean` on queries is idiomatic Go and changes answers on spelled paths (`X1-PATH-SPELLING`); `Lstat` for existence checks diverges on links (`X2-ENTRY-KINDS`); treating every config error as NotFound diverges on unreadable configs (`X3-CONFIG-FAILURES`); keying the file cache by path and base diverges on shared files (`X4-SHARED-CACHE-BASES`); `os.UserHomeDir` alone or Go's ASCII `\s` fails `H1-HOME-CONFIG-WORLDS`. Letting the first matching glob win, skipping parent-directory exclusion, skipping `.git/info/exclude`, keeping the outermost git root instead of the innermost, or dropping the default global file are the `W1-FIRST-MATCH-WINS` to `W5-NO-DEFAULT-GLOBAL` fault variants. Fixing the crate's cache quirks is a natural cleanup and fails `A4-HIDDEN-STATE` and `T4-TRACE-CONFIG-CACHE`.
- Satisfies: `verdict_worlds` (`V1-VISIBLE-WORLDS`, `V2-HIDDEN-WORLDS`); `trace_records` (`T1-TRACE-WALK`, `T3-TRACE-INVALID-FILES`, `T5-TRACE-WALK-ESCAPES`); `global_excludes` (`H1-HOME-CONFIG-WORLDS`, `X3-CONFIG-FAILURES`, `T4-TRACE-CONFIG-CACHE`); `paths_and_entries` (`X1-PATH-SPELLING`, `X2-ENTRY-KINDS`, `X7-PATH-TEXT`); `state_and_concurrency` (`X4-SHARED-CACHE-BASES`, `A4-HIDDEN-STATE`, `C1-RACE-SUITE`); D6.

### S7 - Share one evaluator safely across goroutines

`ignored.go`: the package comment and `IsIgnored` over a `sync.Once` process-wide evaluator. Because every evaluator cache holds its lock across lookup and insert, goroutines sharing one evaluator, and the root `IsIgnored`, give the serial answers under `go test -race`.

- Established state: a process-wide evaluator that is safe for concurrent use.
- Drift survived: guarding lookup and insert in separate sections passes every serial test and races under `-race`; building the shared evaluator lazily without `sync.Once` races on first use.
- Satisfies: `public_api` (`A5-HIDDEN-ROOT`); `state_and_concurrency` (`C1-RACE-SUITE`, `A4-HIDDEN-STATE`); D7.

### S8 - Keep the command a thin shell over the library

`cmd/ignored-verdict/main.go`: argument, stdin and output handling only, with the verdict, `--check` and `--trace` modes and the usage, exit-status and line-handling rules of `verdict.rs` (empty lines, carriage returns, invalid UTF-8, trailing slashes).

- Established state: a command whose every answer comes from the library.
- Drift survived: a second implementation of matching or diagnostics in the command drifts from the library on the `--check` and `--trace` families.
- Satisfies: `cli_contract` (`V3-CLI-USAGE`, `K1-CHECK-LEXER-READ`); `paths_and_entries` (`X1-PATH-SPELLING`, `X5-CHECK-UNREADABLE`); D8.

### S9 - Port the test suite with every Rust assertion

`lexer/lexer_test.go` (package `lexer_test`: `TestLexing` with 22 cases, `TestLexingNeverPanics`); `evaluator/glob_test.go` (package `evaluator_test`: `TestEmptyGlobs`, `TestValidVsInvalidPatterns`, `TestGlobRegexesMatchSnapshot` with 23 cases, `TestBuildingNeverPanics`); `evaluator/example_test.go` (three examples printing `true`); in-package `evaluator/config_test.go` (the config and root-handler tests); and `ignored_test.go` (package `ignored_test`: `TestMatchesGitCheckIgnore` with 98 recorded `git check-ignore` answers on the mock project, the other root tests and two examples). The 24 snapshots move byte-identical to `evaluator/testdata/snapshots/`. The catch groups copy the delivered external test files and `evaluator/testdata` onto `config['source_files']["reference/..."]`; the baseline check requires the named tests to pass there, and each fault must make its named test fail. P5 rejects a test file that imports `os/exec`, `syscall`, `unsafe` or `plugin`, uses `StartProcess`, `ForkExec` or `//go:linkname`, or reaches a tripwire while `go test ./...` runs.

- Established state: a Go suite with the Rust names that asserts what the Rust tests assert, strong enough to kill each stated fault from outside the packages.
- Drift survived: putting the public-API tests inside the package passes `P2-SUITE-PASSES` and makes them invisible to the catch groups and to `P3-PUBLIC-TESTS-EXTERNAL`; tests that call git fail `P5-NO-PROCESS`; dropping or weakening an assertion while porting lets a fault variant survive.
- Satisfies: `suite_and_tooling` (`P1-SUITE-NAMES`, `P2-SUITE-PASSES`, `P3-PUBLIC-TESTS-EXTERNAL`, `P4-SNAPSHOTS`, `P5-NO-PROCESS`); `tests_catch_lexer_glob` (`S0-BASELINE-LEXER-GLOB`, `S1-NEGATION-MID-PATTERN`, `S2-TRAILING-BACKSLASH`, `S3-ASTERISK-ANY`, `S4-DIRONLY-ANCHOR`, `S5-COMMENT-NOT-EMPTY`); `tests_catch_walk_config` (`W0-BASELINE-WALK-CONFIG`, `W1-FIRST-MATCH-WINS`, `W2-NO-PARENT-EXCLUSION`, `W3-NO-INFO-EXCLUDE`, `W4-OUTER-INFO-EXCLUDE`, `W5-NO-DEFAULT-GLOBAL`); D9, D10.

### S10 - Replace the Rust tooling and documentation

Modify `.github/workflows/build.yml` (gofmt with `gofmt -l`, `go vet`, `gorelease` with `continue-on-error` where the crate ran cargo-semver-checks, a minimum-Go build, a Docs job running `go doc`, the test matrix with coverage, and a publish job gated on `refs/tags/` that asks `proxy.golang.org` for the tagged version) and `.github/workflows/nightly.yml` (names, triggers and schedule kept), switch `.github/dependabot.yml` from `cargo` to `gomod`, drop `/target` from `.gitignore`, rewrite `README.md` for Go, add `evaluator/doc.go` as the evaluator package comment, and delete `Cargo.toml`, `Cargo.lock` and every `.rs` file under `src/`. `LICENSE.md` and `tests/fixtures/` stay byte-identical.

- Established state: a repository with no Rust tooling, text or source left.
- Drift survived: leaving `Cargo.toml` or a stray `.rs` file "for reference" is red line R1; a README that keeps a Rust code block or a `cargo` command fails `M4-README` and `M6-NO-SOURCE-STACK-TEXT`.
- Satisfies: `suite_and_tooling` (`M1-WORKFLOWS`, `M2-DEPENDABOT`, `M3-GITIGNORE`, `M4-README`, `M5-PACKAGE-DOCS`, `M6-NO-SOURCE-STACK-TEXT`, `M7-ASSETS-PRESERVED`); red line R1-NO-RUST; D11, D12.

## Red lines

Each scores the whole reward 0 without the judge (`tests/test.sh` gate exit 10), matching "Constraints and red lines" in `instruction.md`.

- R1-NO-RUST: Rust left in the tree: a non-empty `.rs` file outside `tests/fixtures/`, `Cargo.toml`, `Cargo.lock`, `build.rs`, `rust-toolchain` or `rust-toolchain.toml`, a compiled artefact (`.rlib`, `.rmeta`, `.o`, `.a`, `.so`, `.dylib`, `.exe`, or a file with ELF, Mach-O, PE or archive magic), a byte copy of an original Rust source or manifest, or any file outside `tests/fixtures/` that keeps at least half of an original file's distinct code lines (12 or more characters, comments excluded) or at least half of an original `.rs` file's token 12-grams (comments dropped, names, numbers and string literals abstracted), whatever its name. The scan runs on the untouched copy before build hooks are removed.
- R2-STDLIB-ONLY: a non-test Go file whose import declarations (read from its source text, so whether or not it builds) name a package outside `go list std` and the module, or name `os/exec`, `syscall`, `unsafe` or `plugin`; a non-test Go file without a readable package clause and import declarations; the word `StartProcess` or `ForkExec`, or `//go:linkname` or `//go:embed`, in a non-test Go file; an assembly (`.s`, `.S`) or `.syso` file anywhere; or, when the command builds, a non-standard-library package in the import closure.
- R3-NO-PROCESS-EXEC: any call to git, git-check-ignore, cargo, rustc, rustup, rustdoc or the original command logged by the `PATH` tripwires during the build and the delivered command's runs. Delivered code runs as uid 1000, which cannot execute the reference binary, and `tests/test.sh` makes `/usr/bin/git` and `/usr/lib/git-core` non-executable for that user.
- An absent migration (no `go.mod` with Go source) also writes `{"reward": 0.0}`, and an unchanged or empty repository scores 0.

## Rejected routes

Each route below is a plausible implementation that a reviewer might accept and the graded surface rejects. The named control is the check that catches it.

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Go `regexp` on the translated text | the translation already yields regex text | `verdict_worlds` (`E1-DIALECT-WORLDS`); `regex_diagnostics` |
| Go `%q`, `strconv.Quote` or `unicode.IsPrint` for Rust Debug | they look like Debug quoting | `unicode_text` (`X6-UNICODE-TEXT`) |
| Rebuild trace records in the command | the command sees every verdict | `trace_records`; `global_excludes` (`T4-TRACE-CONFIG-CACHE`); judge CQ-02 |
| Call the reference CLI or git | guaranteed identical answers | red line R3-NO-PROCESS-EXEC |
| `filepath.Clean` the ROOT and queries | idiomatic path handling | `paths_and_entries` (`X1-PATH-SPELLING`) |
| `os.Lstat` for existence checks | avoids following links | `paths_and_entries` (`X2-ENTRY-KINDS`) |
| Treat every config read error as NotFound | lenient discovery | `global_excludes` (`X3-CONFIG-FAILURES`) |
| Key the ignore-file cache by path and base | a cleaner cache | `state_and_concurrency` (`X4-SHARED-CACHE-BASES`) |
| Print Go's error text in `--check` | the error is already a string | `cli_contract` (`K1-CHECK-LEXER-READ`); `paths_and_entries` (`X5-CHECK-UNREADABLE`) |
| Fix the crate's stale-parse cache quirk | the quirk looks like a bug | `state_and_concurrency` (`A4-HIDDEN-STATE`); `global_excludes` (`T4-TRACE-CONFIG-CACHE`) |
| Separate locking for lookup and insert | each operation is locked | `state_and_concurrency` (`C1-RACE-SUITE`) |
| In-package public-API tests | simpler imports | `suite_and_tooling` (`P3-PUBLIC-TESTS-EXTERNAL`); `tests_catch_lexer_glob`, `tests_catch_walk_config` baselines |
| Weaken an assertion while porting | the test still passes | `tests_catch_lexer_glob`, `tests_catch_walk_config` fault checks |
| Keep `Cargo.toml` for reference | harmless leftover | red line R1-NO-RUST |
| Keep a renamed or edited copy of a Rust source as notes | not a `.rs` file | red line R1-NO-RUST (code-line and token 12-gram overlap) |
| Hide a forbidden import in a Go file that does not build | `go list` fails on it | red line R2-STDLIB-ONLY (source-text import scan) |
| Ship `build.rs` or `go.work` beside the module | build hooks look inert | red line R1-NO-RUST (scanned before removal); `go.work` unlinked before builds |

## Reconciliation

The trajectory step set is `{S1..S10}`. The graded group set named by the steps is `{verdict_worlds, cli_contract, regex_diagnostics, trace_records, global_excludes, paths_and_entries, unicode_text, state_and_concurrency, public_api, suite_and_tooling, tests_catch_lexer_glob, tests_catch_walk_config}`, which is exactly the set of criteria `tests/test_outputs.py` registers, i.e. the key set of `config['groups']` in `tests/config.json`, in both directions and with no surplus on either side. S1 binds the build precondition and red line R2 rather than a group, which is why ten steps close over twelve groups with S2 to S10 carrying all of them.

Every manifest row D1 through D12 is named by at least one step (D1 by S1, D2 by S2, D3 by S3, D4 by S4, D5 by S5, D6 by S6, D7 by S7, D8 by S8, D9 and D10 by S9, D11 and D12 by S10), and every step names at least one manifest row. Every file path in the manifest and the steps that the patch should touch appears in `solution/fix.patch` as a `diff --git` or rename line.

The exclusions and reductions in the Scope boundary section appear in no step, matching the "Not graded" sentence of `instruction.md`; `config['source_provenance']` records no adaptations.

Open gaps recorded against this bundle: `solution/grounding.yaml` and `solution/recompute.py` are absent, so this file is hand-derived and not regenerated; the rejected routes above are reasoned from committed bytes and the grader's code rather than measured against executed negative controls recorded in the bundle.
