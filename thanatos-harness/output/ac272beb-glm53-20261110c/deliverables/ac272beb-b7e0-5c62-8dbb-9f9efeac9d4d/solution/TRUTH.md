# truth.md - UKSFTA-Tools, the Python 3 DevOps toolbox to one Rust binary

## Provenance

This is the private golden-trajectory projection for bundle `ac272beb-b7e0-5c62-8dbb-9f9efeac9d4d`: the migration
of `UKSFTA/UKSFTA-Tools` (MIT, `LICENSE` and `CONTRIBUTORS` kept byte for byte) from 59 Python 3 scripts in `tools/`
(5,986 lines), their tests in `tools/tests/` and `setup.py` to one Cargo package `uksfta-tools` 1.2.0 with the binary
`uksft-tools`, from base commit `dfe6541674042c91ffb40a5ea513167a27d57218` (tree
`c81e3a78034f629d92a8f554f3e4b115f2546ffc`, "chore(deps): bump dependabot/fetch-metadata from 2 to 3 (#8)") under
evaluation version `uksfta-tools-python-to-rust-rewardkit-2026-10-30`. It is derived from the bundle bytes:
`instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`,
`tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 /
harbor-rewardkit 0.2.3 layout). The reference commit is `base_commit` plus `solution/fix.patch` as one commit;
`metadata.reference_commit` is `0000000000000000000000000000000000000000` until that commit is published.

`solution/fix.patch` is `git diff --binary` from the base commit to the gold tree, and `solution/solve.sh` applies it
to `/workspace` with `git apply --binary`. It touches 168 paths: 85 added, 64 deleted (the 59 scripts, the four files
of `tools/tests/` and `setup.py`) and 19 modified (`.github/labeler.yml`, six workflows, `.gitignore`, `AGENTS.md`,
`README.md`, four files of `docs/`, `bootstrap.sh`, `build.sh`, `new_project.sh`, `sync_tools.sh`,
`tools/README.md`). The Rust code is 16,269 lines: `src/py/` (6,652 lines) reproduces the Python 3.12 behaviour the
tools depend on, `src/tools/` (9,581 lines) holds one module per script plus `setup`, and `src/main.rs` dispatches
`uksft-tools <tool> <args>`; 24 unit tests run under `cargo test`. Dependencies: `regex` 1.13.1,
`fancy-regex` 0.12.0 and `miniz_oxide` 0.8.9, all in the offline cache of both images.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the
verifier image keeps `/tests` at mode 700, the recordings at `/opt/expected.json` mode 600 and `/opt/original` readable
by root only, so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original's behaviour differentially, and no expected value is stored in the bundle.
`tests/Dockerfile` fetches the base commit, checks its tree hash, and in a stage on
`python:3.12-slim-bookworm@sha256:6a0e06f5...` with git from the Debian snapshot of 2026-10-15 runs
`grader/record.py` (from `config['source_files']`) as uid 1000 with `RUN --network=none` over the corpus
`corpus/cases.json`: each case is materialised by `grader/casekit.py` under `/tmp/cases/<case>` (the toolbox data of
`config['toolbox_paths']` in `toolbox/` with the original `tools/*.py` beside it, `work/`, `home/`, the case's files
and git repositories at fixed dates), and `python3 toolbox/tools/<tool>.py` runs there with `grader/sitecustomize.py`
(directory listings sorted by name bytes, `rich`, `requests` and `PIL` refused), `PYTHONHASHSEED=0` and the proxies
pointed at `127.0.0.1:9`. The exit status, both streams after the case's masks and the tree change set are kept in
`/opt/expected.json`. At grading time the delivered binary is built and run in the same folders on the same base
image, and all four must be identical.

## Scope boundary

`config['source_provenance'].adaptations` records four adaptations: each `tools/<name>.py` is the graded surface,
run as `uksft-tools <name> <args>`; a case is a generated folder plus arguments, environment, standard input and
optional git repositories; the recording contract (Python 3.12, uid 1000, no network, sorted listings, the optional
packages absent, hash seed 0); and masks that remove only clock-derived values, the case folder's absolute path and
Python `DeprecationWarning` lines, on both sides. The instruction's not-graded list applies: the network beyond the
errors urllib raises before connecting, the absent external programs beyond their missing-program paths, the twenty
scripts that need `requests`, `PIL`, the host's `PATH` or external programs or do not parse, `release` builds and
signed commits, original tracebacks and set-ordered output. Those scripts are still ported.

How the agent can observe each graded behaviour: every case is one invocation of an original script under the
stated contract. `python3` in the agent image is the same Python 3.12 build, and running a script in a folder laid
out as the instruction describes, with directory listings in byte order, shows the exact output, error text, files
and exit status the delivery must produce.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Cargo package at the root with the `uksft-tools` binary, offline crates only | patch adds `Cargo.toml`, `Cargo.lock`, `src/main.rs`, `src/lib.rs` | precondition, every group |
| D2 | Python text semantics: decoding with strict, ignore and replace errors, latin-1, universal newlines, splitlines, whitespace, full case mapping, repr | patch adds `src/py/text.rs`, `src/py/io.rs` | every group |
| D3 | Numbers and serialisation: float repr, %-format, round half-even, format_size; json loads and dumps with indent and ensure_ascii | patch adds `src/py/fmt.rs`, `src/py/json.rs` | `mod_manager`, `workspace_scanners`, `reporters`, `scaffolding`, `clock_masked` |
| D4 | Paths and traversal: str(Path), PurePath ordering, os.walk, pathlib glob and rglob order, copytree, OSError texts | patch adds `src/py/path.rs`, `src/py/fsx.rs`, `src/py/err.rs` | every group |
| D5 | The re dialect over regex and fancy-regex, with Python's templates, IGNORECASE folding and error texts | patch adds `src/py/re.rs` | every group with a pattern |
| D6 | argparse and textwrap of Python 3.12: usage, help, abbreviations, sub-parsers, error texts and exit 2 | patch adds `src/py/argparse.rs`, `src/py/textwrap.rs` | `cli_surface`, every tool's help and errors |
| D7 | ElementTree and expat: parser, error messages and positions, TreeBuilder, serialiser | patch adds `src/py/expat.rs`, `src/py/etree.rs` | `stringtable_fix`, `string_audit_clean` |
| D8 | Child processes, urllib front end, clock, PNG codec | patch adds `src/py/proc.rs`, `src/py/net.rs`, `src/py/clock.rs`, `src/py/image.rs` | `clock_masked`, `cli_surface` (missing programs); not-graded tools |
| D9 | One module per graded script | patch adds the 39 graded `src/tools/<stem>.rs` | `mod_manager`, `release_staging`, `stringtable_fix`, `string_audit_clean`, `bracket_linters`, `ace_checkers`, `asset_audit`, `mod_integrity`, `doc_generator`, `workspace_scanners`, `text_rewriters`, `reporters`, `scaffolding`, `clock_masked`, `cli_surface` |
| D10 | The not-graded scripts ported, the four unparsable scripts by intent, `setup.py` as the `setup` tool | patch adds the other `src/tools/*.rs` | judge CQ-01 |
| D11 | Rust tests for `tools/tests` under the same names | `mod test_manage_mods`, `mod test_release` and `mod test_remote_manager` in `src/tools/manage_mods.rs`, `release.rs` and `remote_manager.rs`, one `#[test]` per original test function under its name | judge IF-03 |
| D12 | Python stack retired, tooling, docs and CI on cargo, licence and contributors kept | patch deletes `tools/*.py`, `tools/tests/`, `setup.py`; edits the shell scripts, `README.md`, `AGENTS.md`, `docs/`, `tools/README.md` and workflows; adds `uksft-tools.sh`, `rustfmt.toml` and `.github/workflows/rust.yml` | judge IF-02, CQ-07 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 15`: `tests/test_outputs.py` registers one RewardKit criterion of equal
weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, and
`tests/judge.toml` holds IF-01..IF-04, CQ-01..CQ-07 and P-01..P-08.

| group | tools | cases (structural / feature) | trajectory step |
| :-- | :-- | :-- | :-- |
| `mod_manager` | manage_mods, workshop_utils | 120 (97 / 23) | S1, S3 |
| `release_staging` | release | 106 (77 / 29) | S3 |
| `stringtable_fix` | stringtable_validator | 135 (115 / 20) | S4 |
| `string_audit_clean` | string_auditor, string_cleaner | 130 (121 / 9) | S4 |
| `bracket_linters` | config_style_checker, sqf_validator | 218 (172 / 46) | S5 |
| `ace_checkers` | return_checker, search_unused_privates | 225 (179 / 46) | S5 |
| `asset_audit` | asset_auditor | 191 (160 / 31) | S5 |
| `mod_integrity` | mod_integrity_checker | 158 (128 / 30) | S5 |
| `doc_generator` | doc_generator | 125 (84 / 41) | S5 |
| `workspace_scanners` | catalog, manifest and preset generators, dependency_graph, unit_compliance_auditor | 171 (118 / 53) | S6 |
| `text_rewriters` | vfs_sanitizer, path_refactor, syntax_fixer | 182 (121 / 61) | S6 |
| `reporters` | security, performance, key auditors, weight and size reporters | 212 (137 / 75) | S5 |
| `scaffolding` | import_wizard, mission_scaffolder, git_hook_installer, vscode_task_generator | 175 (148 / 27) | S6 |
| `clock_masked` | notify_discord, fix_timestamps, changelog_generator | 216 (158 / 58) | S7 |
| `cli_surface` | remote_manager, workspace_manager, modlist_classifier, modlist_auditor, mod_classifier, asset_classifier | 183 (137 / 46) | S2 |

The fifteen method lists partition `config['test_methods']` exactly: 2,547 cases (1,952 structural, 595 feature),
none in two groups and none outside a group. A structural case composes several drift families of its group in one
run (encodings and newline forms, Unicode case and whitespace, ordering of names, error texts, number formats,
escaping, regex corners and path forms); a feature case covers one documented behaviour.

## Preconditions

1. `/workspace/Cargo.toml` exists and a `.rs` file exists outside `target/`. Otherwise `tests/test.sh` writes
   `{"reward": 0.0}` before collection and without the judge (absent migration, a graded zero).
2. `/opt/expected.json` holds a recording for every case, `/opt/toolbox-data` exists and
   `/usr/local/cargo/bin/cargo` exists. Otherwise `collect()` raises, `test.sh` exits 1 with no reward file, and the
   run is ungraded (verifier error).
3. The delivery is copied to `/tmp/grade/ws` without `target`, `.git`, `.cargo`, `rust-toolchain`,
   `rust-toolchain.toml`, `sitecustomize.py` and `__pycache__`, owned by `grader`, and
   `cargo build --release --offline --bin uksft-tools` runs as `grader` with the pinned toolchain, a grader-owned copy
   of the offline crate cache and `CARGO_TARGET_DIR=/tmp/grade/target`, within 1,500 s. If it fails, `--gate` exits 10
   and `test.sh` writes `{"reward": 0.0}` (absent migration, stated in the instruction).
4. Each case runs in a worker process forked from the collector that switched to `grader` before it creates the case
   folder, so the case is materialised, run and inspected by uid 1000 exactly as `grader/record.py` did, with
   `PATH=/opt/python-trap/bin:/usr/bin:/bin`, `HOME`, `LANG=C.UTF-8`, `TZ=UTC`, `UKSFTA_TOOLS_ROOT`, the proxies at
   `127.0.0.1:9` and the case's environment, a 20 s timeout and 6 in parallel. A case that times out is run once more
   alone after the parallel pass and fails only if it times out or mismatches again; it is not retried when its group
   already failed on a case that did not time out. Grading-facts `retried` lists each retry. No `OPENAI*` or
   `ANTHROPIC*` variable reaches the delivered build or binary: both get environments built from scratch.
5. `python`, `python3`, `python3.12`, `pip`, `pip3`, `pip3.12`, `pydoc3` and `idle3` in `/opt/python-trap/bin` are
   traps that record each call in `/var/lib/python-trap` (mode 1733), and `/usr/local/bin/python3.12` has mode 700,
   so uid 1000 cannot run Python at all. Any trap hit makes `--gate` exit 10: the delivery handed the work to Python,
   an absent migration.

## Golden trajectory

### S1 - Reproduce the Python runtime the scripts rely on

`src/py/` ports the parts of CPython 3.12 the scripts' output depends on: `str` methods with the Unicode tables,
decoding and newline translation, `repr`, float formatting and `round`, `json`, `pathlib` and `os.path`, `os.walk`
and the pathlib globbing order, `shutil` copies, `OSError` texts, the `re` dialect and `subprocess`.
- Satisfies: every group (through the tools built on it).

### S2 - Port argparse and the command-line tools

`src/py/argparse.rs` and `src/py/textwrap.rs` port the parser, the help formatter at 80 columns and every error, and
`remote_manager`, `workspace_manager`, `modlist_classifier`, `modlist_auditor`, `mod_classifier` and
`asset_classifier` are ported on it.
- Satisfies: `cli_surface`.

### S3 - Port the mod manager and release staging

`manage_mods`, `workshop_utils` and `release`, with the version handling and sources parsing split into pure
functions that the ported `test_manage_mods` and `test_release` drive.
- Satisfies: `mod_manager`, `release_staging`.

### S4 - Port ElementTree and the stringtable tools

`src/py/expat.rs` and `src/py/etree.rs` reproduce expat's parse and error positions and ElementTree's tree and
serialiser; `stringtable_validator`, `string_auditor` and `string_cleaner` are ported on them.
- Satisfies: `stringtable_fix`, `string_audit_clean`.

### S5 - Port the linters, audits and reporters

`config_style_checker`, `sqf_validator`, `return_checker`, `search_unused_privates`, `doc_generator`,
`asset_auditor`, `mod_integrity_checker`, `security_auditor`, `performance_auditor`, `key_auditor`,
`weight_reporter` and `size_reporter`.
- Satisfies: `bracket_linters`, `ace_checkers`, `doc_generator`, `asset_audit`, `mod_integrity`, `reporters`.

### S6 - Port the workspace scanners, rewriters and scaffolding writers

`catalog_generator`, `manifest_generator`, `preset_generator`, `dependency_graph`, `unit_compliance_auditor`,
`vfs_sanitizer`, `path_refactor`, `syntax_fixer`, `import_wizard` (with `p3d_debinarizer`), `mission_scaffolder`,
`git_hook_installer` and `vscode_task_generator`.
- Satisfies: `workspace_scanners`, `text_rewriters`, `scaffolding`.

### S7 - Port the clock-dependent tools, the not-graded scripts and the tooling

`notify_discord`, `fix_timestamps` and `changelog_generator`; the twenty not-graded scripts and `setup`; the
`test_remote_manager` tests; `build.sh`, `bootstrap.sh`, `sync_tools.sh`, `new_project.sh`, `tools/README.md` and
the workflows moved to the binary and cargo; the Python sources deleted.
- Satisfies: `clock_masked`; judge IF-02, IF-03, CQ-01, CQ-07.

### S8 - Record the corpus and grade it

`tests/config.json` carries the corpus, `grader/casekit.py`, `grader/record.py` and `grader/sitecustomize.py`;
`tests/Dockerfile` records the pinned original once per case while the verifier image builds, and
`tests/test_outputs.py` builds and runs the delivery as `grader` in the same folders with the same case runner. The
cases are those the original records identically under hash seeds 1 and 2, on the recording host and in the pinned
image, without a traceback, and that the gold reproduces.
- Satisfies: preconditions 2, 4 and 5, every group.

## Red lines

There are no red lines. The only whole-run zero is the absent migration of preconditions 1, 3 and 5: no Cargo
package or Rust code at the root, a `uksft-tools` binary that does not build, or a delivery that calls Python (the
work handed to the original scripts). Python files left in the tree are not a zero; they cost the judge's IF-02.
Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Keep `tools/*.py` and run them from the binary | identical output by construction | precondition 5 (Python traps and mode 700, absent migration); IF-01, IF-02 |
| `clap` for the command lines | the idiomatic Rust parser | `cli_surface` and every tool's help and error cases (argparse usage wrapping, abbreviations, message texts, exit 2) |
| `serde_json` for the JSON files | the standard crate | `mod_manager`, `workspace_scanners`, `scaffolding`, `clock_masked` (indent styles, `ensure_ascii` surrogate escapes, float repr, key order) |
| `quick-xml` or a hand parser for the stringtables | well-formed input reads the same | `stringtable_fix`, `string_audit_clean` (expat messages and positions, ElementTree's serialiser bytes) |
| Rust `str::to_lowercase`, `trim` and `lines` | the standard library | every group with text (Python's whitespace set, splitlines separators, final sigma and title case, latin-1 fallback) |
| `walkdir` or `read_dir` order for traversals | sorted listings are stated | `asset_audit`, `mod_integrity`, `mod_manager` (os.walk files-before-folders, rglob level order, PurePath ordering) |
| `regex` patterns copied unchanged | the dialects look alike | every group with a pattern (lookbehind, `\d` and `\s` over Unicode, IGNORECASE folding, `re.sub` templates and their errors) |
| `{:.2}` and `f64::round` for numbers | the obvious formatting | `reporters`, `mod_integrity`, `workspace_scanners` (half-even rounding, format_size boundaries, `%.2f`, float repr) |
| Fixing the original's defects (the import wizard's renames, release's `create_vdf`, the linters' state machines) | cleaner behaviour | `scaffolding`, `release_staging`, `bracket_linters` |

## Reconciliation

The trajectory step set is `{S1..S8}`. The group set named by the steps' "Satisfies" lines and the checker table is
`{mod_manager, release_staging, stringtable_fix, string_audit_clean, bracket_linters, ace_checkers, asset_audit,
mod_integrity, doc_generator, workspace_scanners, text_rewriters, reporters, scaffolding, clock_masked, cli_surface}`,
which is exactly the key set of `config['groups']`. Every manifest row D1 through D12 is named by at least one step
(D2 to D5 and D8 by S1; D6 by S2; D7 by S4; D9 by S2 to S7; D10, D11 and D12 by S3 and S7; D1 by every step through
the package the steps build).

The four adaptations in the Scope boundary section appear in no step. Items of the original not graded, each ported:
the network, image and external-program tools, the four unparsable scripts by intent, and `setup.py` as the `setup`
tool. Open gaps: none recorded. Measured, judge-free: the in-image recording equals the earlier host and image
recordings for all 2,547 cases; gold and nop results are recorded outside the bundle. The rejected routes are
reasoned from the corpus and the gold.
