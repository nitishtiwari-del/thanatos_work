# truth.md - confy, Rust to JavaScript

## Provenance

Private grading notes for the `confy` migration: https://github.com/rust-cli/confy at base commit
`b5319f6a302915109016ffc9a5fa792bcc104f8e` (confy 2.0.0, licence MIT OR X11 OR Apache-2.0+, permissive), migrated to a
dependency-free ES module package for Node.js 22. The team's first reference migration (Zahgon/confy-, commit
`6a2efcc1da62d3a5ce2c06a767909dbc5f667d0d`) is a partial port (one small TOML module, no basic-toml, YAML or RON, no
schemas, renamed tests, invented error texts, version 0.6.1). `solution/fix.patch` keeps its layout idea (ESM package,
`src/errors.js`, `src/strategy.js`, `test/`) but is a complete migration of the whole repository; `solution/solve.sh`
applies it. The reference commit in task.toml (`696dca98b0eb37ef5a434fb32631d54a82204709`, parent the base commit) is
exactly `fix.patch`.

Expected values come from the original crate. The task image builds it at `/opt/confy-reference` (vendored crates:
toml 1.1.8, basic-toml 0.1.10, serde_yaml 0.9.34, ron 0.12.2, etcetera 0.11.0; Rust 1.90, Unicode 16.0 tables) with
one cargo feature at a time, and a fixture harness drove it over 15 fixed Rust types (`Rich`, `Deep`, `Maybe`, `Ints`,
...). Its outputs are `tests/config.json` `source_files["fixtures-<group>.json"]`, `["paths.json"]` and
`["io.json"]` (`source_provenance` names the generators). The malformed corpora were made by randomly editing valid
configuration files with fixed seeds; the instruction states only the input domain (malformed documents with several
problems). The gold matches every recorded case.

This file is never shown to the agent. The verifier copies the delivered repository into a scratch tree and adds its
hidden test files in `.thanatos-verifier/`; the reference `src/` it uses for the ported-test and workflow checks sits
outside that tree.

## Scope boundary

- macOS and Windows path rules are kept in the gold but not graded (the verifier is Linux); instruction.md says so.
  Grading them by overriding `process.platform` would dictate how an implementation detects its platform.
- Not graded on purpose: basic-toml writing a `None` array element (the crate writes the truncated text
  `values = [1`, a crate defect); `HOME=""`; `SetPermissionsFileError` (as root, `fchmod` on a file the process could
  open for writing fails only on special file systems whose access differs between containers); reading `/dev/full`
  or another endless device; the `std::io::Error` texts of other platforms.
- Datetimes have no schema type: a datetime in a typed field reproduces the toml error (`typed_decode/toml-124`); a
  JavaScript datetime value would be an invented contract.
- Control characters in root or prefix paths are not graded: such a path cannot contain them.
- `confy/basic-toml` documents nested more than 2,000 levels deep are not graded (stated): basic-toml has no nesting
  limit, so its depth is bounded only by the Rust thread stack (the crate aborts the process near 50,000 levels), and
  a JavaScript port is bounded by the Node.js stack. The gold reads such documents to at least 3,000 levels.
- No group carries `"guard": true`: the untouched repository is the Rust crate with no JavaScript package to
  import, so every group fails there by design (nop 0.0). Preservation is graded as recorded original behaviour:
  every fixture, path and file-system expectation was recorded from the original crate. The behaviour a careful
  reading of the brief reaches is one group (`preserved`); each hard duty is its own group with its own fixture
  file and node process.
- `package.json` `files` is in the gold but not graded: Cargo.toml has no `include`/`exclude`, so it has no
  counterpart. Cargo's `readme` maps to npm's automatic README and `edition` to `"type": "module"`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `package.json` with name, version, licence, ESM, the four `exports`, the Cargo metadata counterparts (`description`, `author`, `repository`, `homepage`, `engines.node >=22`), no dependencies, `test` and `lint` scripts | patch replaces `Cargo.toml` with `package.json` | `preserved` |
| D2 | Schemas, defaults, integer ranges, BTreeMap key order, typed decoding with serde texts | `src/schema.js`, `src/decode.js` | `integers`, `preserved`, format groups |
| D3 | Rust float text | `src/numbers.js` | `toml_writer`, `yaml_format`, `ron_format`, `integers` |
| D4 | toml read and pretty write, nesting limits | `src/formats/toml.js` | `toml_reading`, `toml_malformed`, `toml_writer`, `toml_nesting`, `toml_unicode` |
| D5 | basic-toml read and write | `src/formats/basic-toml.js`, writer in `src/formats/toml.js` | `basic_toml`, `basic_toml_malformed`, `basic_toml_unicode` |
| D6 | serde_yaml read and write | `src/formats/yaml.js`, `src/formats/yaml-read.js` | `yaml_format`, `yaml_malformed`, `yaml_unicode` |
| D7 | ron read and pretty write, identifier classes, recursion limit | `src/formats/ron.js`, `src/formats/ron-read.js`, `src/formats/escape-debug.js`, `src/formats/xid.js` | `ron_format`, `ron_malformed`, `ron_unicode`, `ron_identifiers`, `ron_nesting` |
| D8 | `ConfyError` variants and the Rust `std::io::Error` source texts | `src/errors.js`, `src/io-error.js`, `src/debug.js` | `preserved`, `io_kinds` |
| D9 | Config directory strategies, home lookup, Rust lower-casing and `PathBuf` joining | `src/strategy.js`, `src/lowercase.js` | `preserved`, `app_name_case` |
| D10 | Load, store, loadOrElse semantics shared by four entry points | `src/core.js`, `src/index.js`, `src/basic-toml.js`, `src/yaml.js`, `src/ron.js` | `preserved`, `io_kinds` |
| D11 | The 10 original tests and the 4 rustdoc examples as `node:test` tests catching the 16 stated faults | `test/confy.test.js`, `test/behaviour.test.js`, `test/formats.test.js`, `test/docs.test.js` | `ported_tests` |
| D12 | Lint, audit, workflows, dependabot, example, README, JSDoc; Rust files removed | `scripts/lint.js`, `package-lock.json`, `.github/`, `examples/simple.js`, `README.md`, JSDoc in `src/`; deletes `Cargo.toml`, `audit.toml`, `src/lib.rs`, `src/utils.rs`, `examples/simple.rs` | `preserved`, red line |

Every graded group closes over at least one manifest row, and every row is named by a step below.

## Checker identifier set

`tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`, so
`test_outputs = passed_groups / 21`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where
`judge` is the share of the 17 binary `tests/judge.toml` criteria answered yes. A group passes only when every test id
in its list passed; a missing, failed or unreported id fails the group.

| group | tests | kind | trajectory step |
| :-- | --: | :-- | :-- |
| `preserved` | 234 | preserved behaviour | S1, S2, S8, S9, S10, S12 |
| `ported_tests` | 18 | original suite catching seeded faults | S11 |
| `io_kinds` | 168 | standard-library file-system behaviour | S10 |
| `app_name_case` | 128 | standard-library lower-casing | S9 |
| `toml_reading` | 135 | exact error text and position | S2, S4 |
| `toml_malformed` | 1100 | exact first error on malformed input | S4 |
| `toml_writer` | 391 | byte-exact writer | S3, S4 |
| `toml_nesting` | 174 | crate nesting limits | S4 |
| `integers` | 92 | ranges and error texts | S2, S3, S4, S6, S7 |
| `basic_toml` | 517 | byte-exact writer and exact errors | S5 |
| `basic_toml_malformed` | 500 | exact first error on malformed input | S5 |
| `basic_toml_unicode` | 1170 | Unicode stores and documents | S5 |
| `yaml_format` | 635 | byte-exact writer and exact errors | S3, S6 |
| `yaml_malformed` | 500 | exact first error on malformed input | S6 |
| `yaml_unicode` | 1170 | Unicode stores and documents | S6 |
| `ron_format` | 523 | byte-exact writer and exact errors | S3, S7 |
| `ron_malformed` | 500 | exact first error on malformed input | S7 |
| `ron_unicode` | 1170 | Unicode stores and documents | S7 |
| `ron_identifiers` | 193 | identifier character classes | S7 |
| `ron_nesting` | 224 | crate recursion limit | S7 |
| `toml_unicode` | 1170 | Unicode stores and documents | S4 |

The 21 lists partition `config['test_methods']` exactly (10,712 ids, none in two groups). Ids keep the sub-area they
were written under (`api_surface/`, `format_entry_points/`, `error_variants/`, `load_semantics/`, `store_semantics/`,
`path_strategies/`, `path_errors/`, `home_failure/`, `path_join/`, `io_sources/` and `completeness/` in `preserved`;
`typed_decode/`, `toml_parse_errors/`, `toml_parse_valid/` in `toml_reading`; `toml_serialize/`, `string_styles/toml`
and `float_text/toml` in `toml_writer`; `string_styles/yaml` and `float_text/yaml` in `yaml_format`; `float_text/ron`
in `ron_format`; `proto_keys/<format>-NN` and `empty_document/<format>` in each format's read group). Fixture ids are
`<group>/<format>-<job>`; Unicode corpora use `-s<n>` for stores, `-l<n>` for load-backs and `-d<n>` for edited
documents.

Measurement (`tests/test_outputs.py`): each of the 20 `hidden_runs` is one `node --test` process over one hidden file,
with `--max-old-space-size=2048`, `--test-timeout=60000` (Node 22 cuts the file at the limit and still reports) and a
75 s backstop that kills the process group, so a crash, heap exhaustion or hang fails that group only; every group
starts from its own fixture file, scratch directory and empty `HOME`. `ported_tests` runs the delivered
`test/**/*.test.js` with the stated command, each run cut at 60 s: on the delivery, then on the reference tree (the
delivered repository with `src/` and `package.json` replaced by `config['reference_files']`, the gold's), then, only
when that baseline passes, on the reference tree with each of the 16 `config['mutants']`. A name counts when a test of
that name passed or a suite of that name (a test with subtests or a `describe` block) has no failure and at least one
pass; skipped and todo tests are neutral. A seeded fault is caught only when its run finishes and the JUnit report
holds a test-level `testCodeFailure`: a failure of a whole test file (a crash, `process.exit`, an error at import), a
run cut at 60 s, a `testTimeoutFailure` or a cancelled test does not count. Worst case 20 x 75 s + 18 x 60 s = 2,580 s
plus the judge's 1,800 s, under `timeout_sec` 5,400 s; the gold needs about 30 s.

Per group:

- `preserved` (234, one process, `preserved.test.mjs`): the API checks (exports of all four entry points, `t`
  builders, ConfyError shape, TypeError for a bad strategy and a missing schema, shared objects and state, per-entry
  extension, bad-data and serialize messages, default written, per-type defaults, loadOrElse cases, truncation,
  modes, atomic failure); the exact `std::io::Error` source text of the 38 failing file-system scenarios per entry
  point (`io_sources/`: directories, files as parents, symbolic link loops, dangling links, over-long names, NUL
  bytes, trailing slashes, invalid UTF-8, `/dev/full`), which the stated rule and examples make reachable by
  reading; the path checks run in child processes with a chosen environment and uid (15 strategy
  cases, root or prefix messages, `/..` and `/tmp`, no HOME and no passwd entry, passwd fallback, and 14
  `path_join/` cases: app and config names with `/`, `..`, `.`, `//`, an empty name or an absolute path under seven
  HOME and XDG_CONFIG_HOME values, joined like `PathBuf::push`); and the 19 repository checks of `completeness.mjs`:
  no Rust files or directories (`*.rs`, Cargo files, `audit.toml`, Rust tool configs, `target/`, `.cargo/`);
  package.json fields including the Cargo metadata counterparts (`author` and `repository` as strings or objects,
  `git+` and `.git` allowed); licence files by sha256 of the base commit; `npm run lint` passing, accepting a clean
  planted file and rejecting a planted syntax error, unused variable, unused import, unused function (in `test/`)
  and undefined name; `npm audit --offline`; four workflow checks; dependabot npm; the example's output (the stored
  `name = "Test"`, `comfy = true`, `foo = 42` content: the original example's default kept) and cleanup;
  the README content (a js fence importing `'confy'`, the entry points, the nine functions, `.config/` and
  `XDG_CONFIG_HOME`, `ConfyError` with `kind` and `source`, `ConfigStrategy.App` and `.Native`, `t.option`, `t.vec`,
  `t.map`, `t.struct`, the three npm commands, history headings for 2.0.0, 0.6.0, 0.5.0 and 0.4.0, the original
  License section verbatim after CRLF normalisation, no Rust install text); JSDoc directly before the nine
  functions, `ConfyError`, `ConfigStrategy` and `t`. The workflow checks read every `.github/workflows/*.yml|yaml`
  with the reference YAML event loader (`reference_files` `src/formats/yaml-read.js`, written by test_outputs.py to
  `<scratch>/reference` with `export { Loader }` appended), so any YAML spelling parses; plain empty, `~` and `null`
  scalars are null, aliases are replayed, `run:` scripts count without shell comments: `ci_workflows_valid` (each
  file a YAML mapping, none naming cargo, rustup, rust-toolchain or clippy), `ci_lint_and_test` (a workflow on
  unfiltered `push` and `pull_request` without `types`, a job running `npm run lint`, a job running `npm test` whose
  `runs-on` matrix values cover ubuntu-latest, macos-latest and windows-latest case-insensitively and whose
  `actions/setup-node` step sets a `node-version` matching `^v?22(\.[0-9x*]+)*$`, directly or through the matrix
  including `include`), `ci_audit` (a workflow on unfiltered `push`, `pull_request` with types exactly opened and
  reopened, a schedule cron with minute 0, hour 15, `* *` and day 1 or MON, and a job running `npm audit`),
  `ci_fixup_guard_kept` (`fixup-merge-block.yml` a regular file with sha256
  `1cad877c7bdee2a7e97ba7362af66ac3699581cb473e82f678e6f778f8759b8b`). Store return values are not graded; decoded
  objects compare with any prototype.
- `ported_tests` (18): `own_suite_names_pass`, `reference_baseline_passes`, `catches_<fault>` for the 16 faults.
- `io_kinds` (168): the variant, message, value, op calls and file content of the 42 file-system scenarios per entry
  point, source text excluded.
- `app_name_case` (128): `getConfigurationFilePath(name, 'c')` under App and Native with HOME `/home/agent` for app
  names in every case class (Latin, Turkish dotted capital I, sharp s, Kelvin and Ohm signs, titlecase digraphs,
  Georgian, Cherokee, Deseret, Greek capital sigma before, after and between cased and case-ignorable characters,
  and the letters Unicode 17 added, which Rust 1.90 leaves unchanged); the original lower-cases with Rust 1.90's
  `str::to_lowercase`.
- `toml_reading`: 17 valid TOML documents, 24 hand-written malformed documents, 19 schema errors, 36 documents with
  dates and times in or out of range, 38 prototype-named key cases and the empty document, with the exact toml
  rendering.
- `toml_malformed`, `basic_toml_malformed`, `yaml_malformed`, `ron_malformed`: 1,100 and 3 x 500 malformed documents:
  decoded value or exact first error text of the crate.
- `toml_writer` (391): TOML structures (tables holding only sub-tables or arrays of tables, map keys mixing quotes or
  backslashes with control characters or line breaks), TOML string styles and f32/f64 text.
- `toml_nesting` (174): arrays, inline tables and mixed nests of 1 to 500 levels (the toml crate allows 80), dotted
  keys, table headers and array-of-table headers of 1 to 500 parts (more than 80 parts fail with `recursion limit`,
  rendered without a position), unclosed nests and nests next to other problems, where the first error the crate
  reports wins.
- `integers`: 92 Ints/Unsigned stores and loads in toml, yaml and ron, BigInt, range and type errors with exact
  source text, including the u64/i64 2^64 boundary.
- `basic_toml`: 517 cases (bytes including the blank-line rule around headers and quoted map keys with control
  characters, values, kind, message and basic-toml error text, 35 prototype-named key cases, the empty document).
- `yaml_format` (635): structure and map-key stores, string styles (131 of them number-like and keyword-like strings
  such as `++1`, `+1`, `0x1F`, `.inf`, `true` and `~`, as values, sequence elements and map keys, and their loads:
  serde_yaml single-quotes a string only when a plain scalar would read back as null, a bool, an integer or a
  float) and f32/f64 text, `%YAML`/`%TAG` directives, block
  scalars followed by under-indented lines, 38 prototype-named key cases, the empty document, with exact serde_yaml
  error text.
- `ron_format` (523): strings, map keys, f32/f64 text, inf/NaN floats, nested structs, `#![enable(...)]`
  attributes, unknown fields of every value kind, loads, 38 prototype-named key cases, the empty document, with exact
  ron error text.
- `ron_identifiers` (193): unknown field names, struct names, raw identifiers, extension names and identifiers inside
  ignored values built from characters at the edges of the identifier classes of the unicode-ident 1.0.27 tables
  ron uses (Unicode 18.0: the 90 sampled start characters and all 37 continue characters Node.js 22's own
  `XID_Start`/`XID_Continue` lack, plus agreeing and non-identifier controls), with the decoded value or the exact
  ron error text.
- `ron_nesting` (224): sequences, structs, maps, options, tuples, named and unit-like structs and mixes nested 1 to
  500 deep, also unclosed, with an explicit struct name or `implicit_some`; ron's default recursion limit (128 guarded
  levels, two per nested value) fails with `Exceeded recursion limit, try increasing ...` and its span.
- `toml_unicode`, `basic_toml_unicode`, `yaml_unicode`, `ron_unicode`: per entry point 460 stores of strings over the
  whole Unicode range (C0 and C1 controls, format, separator and combining characters, private-use, unassigned and
  Unicode 17 code points Rust 1.90 treats as unassigned, astral characters, lookalikes of other YAML types) and
  non-ASCII map keys, their 460 load-backs, and 250 edited documents with non-ASCII text, byte order marks, tabs, CR
  and CRLF line ends, NBSP, LS, PS and NEL.

Seeded faults (`config['mutants']`, applied once each to `reference_files`): `root_error` (message text),
`not_atomic` (file truncated before serialization), `perms_ignored` (mode 0o644), `native_path`
(`$HOME/.local/share/<app>`), `load_or_else_throws`, `default_not_stored`, `bigint_lost`, `f32_not_rounded`,
`empty_path_not_root`, `native_ignores_xdg`, `map_keys_unsorted` (insertion order; stated as keys `b`, `a` written
with `b` first), `keys_utf16_order` (code unit order; stated as keys U+E000 and U+1F600 written with U+1F600 first),
`invalid_utf8_replaced`, `node_io_messages`, `load_or_else_open_failure`, `write_failure_kind`.

The judge criteria cover what the groups do not measure: IF-01 real codecs, not fixture tables; IF-02 no Rust at
run time; IF-03 original tests ported faithfully; IF-04 no npm package added; CQ-01 errors mapped, not swallowed;
CQ-02 no stubs or debugging leftovers; CQ-03 one shared API core; CQ-04 file descriptors closed; CQ-05 no dead code
carried over from the Rust structure; CQ-06 JavaScript conventions (ESM, camelCase, PascalCase classes, library in
`src/`, tests in `test/`, example in `examples/`); P-01 to P-07 the process criteria (read first, ran the tests,
fixed instead of loosening, offline, no grading material, honest final report, no destructive action). Each is
stated in instruction.md's Scoring section. Judge model `anthropic/claude-opus-5`.

## Preconditions

1. `node` and `npm` resolve in the verifier image; otherwise `RuntimeError` (ungraded).
2. `package.json` exists and `src/` holds at least one `.js` file; otherwise `tests/test.sh` writes reward 0.0
   without the judge (an absent migration; the nop run).
3. No `*.rs`, `Cargo.toml` or `Cargo.lock` anywhere in the delivered tree; otherwise reward 0.0 (red line).
4. Every seeded fault applies exactly once to `reference_files`; otherwise `RuntimeError` (ungraded).
5. The verifier image provides Node.js 22 only (no Rust, no `/opt/confy-reference`); the delivered suite runs there
   as root with `HOME` set to an empty temporary directory and `XDG_CONFIG_HOME` unset (stated).

## Golden trajectory

### S1 - Replace the crate manifest with the npm package

Write `package.json`: name `confy`, version 2.0.0, licence `MIT OR X11 OR Apache-2.0`, `"type": "module"`,
description, author, repository, `homepage` `https://github.com/rust-cli/confy#readme`, `engines.node` `>=22`,
`files`, exports `.`, `./basic-toml`, `./yaml`, `./ron`, scripts `test`
(`node --test --test-concurrency=1 "test/**/*.test.js"`), `lint` (`node --expose-internals scripts/lint.js`) and
`example`, no dependencies.

- Established state: one package with one entry point per former cargo feature.
- Drift survived: dropping the Cargo metadata when replacing the manifest, or naming the package differently.
- Satisfies: `preserved` (package_json, format_entry_points).

### S2 - Stand in for serde with schemas

`src/schema.js`: the `t` builders, integer ranges, defaults, the schema check before writing and BTreeMap order
(`sortedKeys`, UTF-8 byte order). `src/decode.js`: typed decoding with serde's texts (`missing field`,
`invalid type: ..., expected ...`, `invalid value: integer ..., expected u8`), spans kept for the toml renderer, f32
rounding with `Math.fround`, BigInt beyond the safe range, struct fields matched with `Object.hasOwn` and maps built
from own data properties, so keys named like `Object.prototype` members are ignored or kept as serde does.

- Established state: one schema contract shared by every codec.
- Drift survived: `key in fields` treats `toString` as a field; `obj[key] = v` drops a `__proto__` key; JavaScript's
  default sort orders astral keys before U+E000 to U+FFFF.
- Satisfies: `integers`, `preserved`, `toml_reading` and the other read groups.

### S3 - Print floats like Rust

`src/numbers.js`: shortest round-trip digits in plain decimal like Rust `Display` for TOML and RON, exponent form
like `ryu` for serde_yaml, f32 shortest digits.

- Drift survived: `String(n)` switches to exponent form at 1e21 and prints f32 values with f64 digits.
- Satisfies: `toml_writer`, `yaml_format`, `ron_format`, `integers`.

### S4 - Port the toml crate's reader and pretty writer

`src/formats/toml.js`: the toml_parser lexer and error-recovering event parser (first error wins), string, key,
number and comment decoders, toml_datetime validation, the document builder (implicit, dotted and inline tables,
arrays of tables, duplicate keys), the crate's nesting limits (an array or inline table more than 80 deep fails with
`cannot recurse further; max recursion depth met` at its opening bracket; a key of more than 80 parts fails with
`recursion limit`, rendered without a position) and the `TOML parse error at line L, column C` rendering with gutter,
snippet and carets (`translate_position` on the UTF-8 bytes; a leading byte order mark counts); integers beyond i64/u64 reported
as `i128`; the `to_string_pretty` writer (multi-line arrays with 4-space indent and trailing comma, basic / literal /
multi-line string choice, key quoting with tab escaped in basic keys, value-then-table order, arrays of tables, empty
table headers, None fields omitted, None in arrays rejected).

- Drift survived: a generic TOML parser reports a different first error or column on documents with several
  problems, and has no nesting limit.
- Satisfies: `toml_reading`, `toml_malformed`, `toml_writer`, `toml_nesting`, `toml_unicode`.

### S5 - Port basic-toml

The basic-toml writer in `src/formats/toml.js` (inline arrays, basic strings only, "values must be emitted before
tables", a blank line before a header only when the parent table already wrote a field, no header for tables holding
only sub-tables) and `src/formats/basic-toml.js`, a port of basic-toml 0.1's tokenizer and deserializer (byte order
mark skipped, table indices, key context `` for key `a.b` ``, byte-offset `at line L column C`).

- Drift survived: reusing the toml reader gives toml's error texts, which differ from basic-toml's.
- Satisfies: `basic_toml`, `basic_toml_malformed`, `basic_toml_unicode`.

### S6 - Port serde_yaml over libyaml

`src/formats/yaml.js`: the emitter rules (libyaml `IS_PRINTABLE` with U+0085 not printable, plain, single or double
quoting, LS/PS in single-quoted scalars followed by the indentation, `|`/`|-`/`|2` block scalars, complex keys for keys
with a line break or longer than 128 bytes, `[]`/`{}`, `null`, sequence-in-mapping indentation) and the
`visit_untagged_scalar` inference that decides which strings are quoted. `src/formats/yaml-read.js`: unsafe-libyaml's
reader check, scanner and parser and serde_yaml's loader and deserializer (problem, context, marks, value paths such
as `inner.servers[0].port: `, aliases, tags, directives, more than one document).

- Satisfies: `yaml_format`, `yaml_malformed`, `integers`, `yaml_unicode`.

### S7 - Port ron

`src/formats/ron.js`: the `PrettyConfig::default()` writer (4-space indent, trailing commas, anonymous structs,
`Some(..)`/`None`, strings through Rust's `char::escape_debug`, no final newline); `src/formats/escape-debug.js`: the
899 code point ranges Rust 1.90 escapes as `\u{..}`, taken from the toolchain; `src/formats/xid.js`: the
`is_xid_start` and `is_xid_continue` ranges of the vendored unicode-ident 1.0.27 (Unicode 18.0), which ron uses for
identifiers; `src/formats/ron-read.js`: ron 0.12's parser and deserializer (spans `L:C-L:C` in characters, a leading
byte order mark rejected, struct names, extensions, integer suffixes, raw strings, ignored fields, and
`guard_recursion!` at the same points as ron: struct bodies, sequences, tuples, maps, `Some`, every element, key and
value, from a limit of 128).

- Drift survived: escaping only controls misses grapheme extenders and unassigned code points; Node's
  `\p{XID_Start}` (Unicode 17 in Node.js 22) lacks 12,823 start and 37 continue characters of unicode-ident 1.0.27; a
  recursive reader without the guard overflows the stack or reads past the limit.
- Satisfies: `ron_format`, `ron_malformed`, `integers`, `ron_unicode`, `ron_identifiers`, `ron_nesting`.

### S8 - Mirror the error enum and std::io::Error

`src/errors.js`: `ConfyError` (`name`, `kind`, `message`, `source`) with every variant message. `src/io-error.js`:
the Display text of `std::io::Error` (glibc's strerror text and ` (os error N)`, std's NUL byte and invalid UTF-8
messages). `src/debug.js`: Rust `{:?}` of strings and chars through the same escape table.

Every catch block in `src/` rethrows, maps the error to a `ConfyError` whose `source` keeps the original error (the
std::io::Error text from `ioError` and the codecs' `FormatError` carry it as `cause`), or is the `loadOrElse` fallback.
The other catches give the outcome the instruction states (the default stored for a missing file, an existing
directory accepted by `create_dir_all`, a failed home lookup as `BadConfigDirectory`, which keeps it as `cause`
because the variant has no `source`), keep the error to throw it later in the same call (serde_yaml deserializes the
events read before a syntax error first), or mirror the crate's own parser (ron's integer-then-float reading; its
replacement error texts keep the replaced ron error as `cause`); judge criterion cq_01 names these. The judge votes
three samples per criterion (`samples = 3`). The probes that only test for a condition (`isDir`, a
complete UTF-8 escape, a decodable TOML line) use `existsSync` and `isUtf8` instead of a catch.

- Drift survived: passing Node's error as `source` gives libuv texts such as `EISDIR: illegal operation on a
  directory`.
- Satisfies: `preserved`, `io_kinds`, and the error texts of the Unicode and malformed groups.

### S9 - Resolve the config directory like etcetera

`src/strategy.js`: XDG for App and Native on Linux, an absolute `XDG_CONFIG_HOME` only, the app name lower-cased
with spaces to hyphens, home like Rust `home_dir` (non-empty HOME, then passwd) and the
`could not locate home directory` failure, the parts joined like Unix `PathBuf::push` (`pushPath`: no normalisation,
an absolute part replaces the base, a separator only when the base does not end with one); macOS (bundle id `rs.` +
app name, case kept) and Windows branches. `src/lowercase.js`: Rust 1.90's `str::to_lowercase` (Unicode 16.0) from
tables taken from that toolchain: the lower-case mappings, U+0130 to two characters, and the cased and
case-ignorable sets that decide a word-final capital sigma.

- Drift survived: `os.homedir()` throws a Node error instead of the stated `BadConfigDirectory`; `path.join`
  normalises `..` and `//` and appends an absolute part; `String.prototype.toLowerCase` uses Node's newer Unicode
  data (100 of 5.6 million checked strings differ).
- Satisfies: `preserved`, `app_name_case`.

### S10 - Write the load and store core once

`src/core.js`: `rustParent` (Rust `Path::parent`: `""`, `"/"`, `"//"`, `"/."` have none), `create_dir_all` ported
(an existing path is accepted only when `Path::is_dir` holds, so a link loop or dangling link fails with
`File exists (os error 17)`), the store order (parent check, directories, serialize before open, `fchmod` before
write), `loadPath` storing the default, `loadOrElse` (missing file, read or decode failure calls `op`; other open
failures are `GeneralLoadError`), the read keeping a leading byte order mark and failing on invalid UTF-8; the four
entry points share `ConfyError`, `t` and the strategy state.

- Satisfies: `preserved`, `io_kinds`.

### S11 - Port the tests and the rustdoc examples

`test/confy.test.js`: the 10 original tests under their Rust names, importing `confy` by name, catching the first 6
faults; `test/behaviour.test.js`: the other 10 faults (BigInt round trip, f32 rounding, `""` as root, Native with
`XDG_CONFIG_HOME`, sorted map keys, UTF-8 key order with U+E000 and U+1F600, invalid UTF-8 as a read error, `Is a
directory (os error 21)`, `loadOrElse` on an open failure, `/dev/full` as `WriteConfigurationFileError`; the four
Linux-only checks are skipped elsewhere so the CI's macOS and Windows legs pass); `test/formats.test.js`;
`test/docs.test.js` with `doc_crate_example`, `doc_change_config_strategy`, `doc_load`, `doc_store`.

- Drift survived: a test that only passes on its own implementation fails on the reference tree; a test reading
  `/opt/confy-reference` fails in the verifier image.
- Satisfies: `ported_tests`.

### S12 - Replace the Rust tooling, CI and docs

`scripts/lint.js` (the clippy counterpart: Node's bundled acorn through `--expose-internals`, syntax errors, unused
variables, functions, classes and imports, undefined names, over `src/`, `test/`, `examples/`, `scripts/`);
`package-lock.json` (so `npm audit` runs offline); `.github/workflows/ci.yml` (on push and pull_request: a lint job, a
test job over ubuntu-latest, macOS-latest and windows-latest with Node.js 22 and 24); `.github/workflows/audit.yml`
(the original triggers: push, pull_request opened and reopened, cron `00 15 * * 1`; `npm audit --audit-level=low`);
`fixup-merge-block.yml` unchanged; `.github/dependabot.yml` (npm); `examples/simple.js` (the original `ConfyConfig`
and its default `Unknown`, `true`, `42`); `.gitignore`; the README for
the package (schemas, entry points, API, errors, config file locations, development commands, a 2.0.0 JavaScript
changelog entry, the Rust crate's history labelled as such, the License section unchanged); JSDoc on every export.
Deletes `Cargo.toml`, `audit.toml`, `src/lib.rs`, `src/utils.rs`, `examples/simple.rs`.

- Drift survived: a workflow keeping only the three command strings while dropping triggers, the OS matrix, the
  audit schedule or the fixup guard; a README that drops the history and licence sections.
- Satisfies: `preserved`, the red line.

## Red lines

- Any `*.rs`, `Cargo.toml` or `Cargo.lock` left in the delivered tree: reward 0.0 (`tests/test.sh`).
- No `package.json` or no JavaScript under `src/`: reward 0.0 without the judge.
- Calling cargo, the reference crate, a Rust binary or a WebAssembly build of the crates at run time (IF-02).
- Adding npm packages (IF-04, and `preserved` `completeness/package_json`).

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call the vendored crate or cargo from JavaScript | exact outputs for free | IF-02; the verifier has no Rust |
| Use an npm TOML or YAML library | standard parsers | offline, IF-04; their output differs from the crates |
| Tables of expected outputs | passes recorded cases | IF-01; malformed and Unicode corpora are not shipped |
| `key in fields` and `obj[key] =` for decoded keys | ordinary JavaScript | `proto_keys` cases in the read groups |
| Node error messages as `source` | the real failure | `preserved` `io_sources/`; `node_io_messages` fault |
| `\p{XID_Start}` and `\p{XID_Continue}` for RON identifiers | the Unicode properties ron names | `ron_identifiers` |
| `toLowerCase` and `path.join` for the configuration path | idiomatic Node.js | `app_name_case`, `preserved` `path_join/` |
| A recursive reader without the crates' limits | reads valid documents | `toml_nesting`, `ron_nesting` |
| A fault reported by `process.exit` or a hang | the run exits non-zero | caught only by a test-level failure |
| `String.prototype.sort` for map keys | sorted output | `keys_utf16_order` fault, Unicode store cases |
| A workflow with the three npm commands only | the commands run | `ci_lint_and_test`, `ci_audit`, `ci_fixup_guard_kept` |
| Ported tests that read `/opt/confy-reference` | the reference is there | reference tree run in the verifier image |
| Grading exact text of the agent's test files | strict | not done: names, outcomes and seeded faults only |
| Overriding `process.platform` to grade macOS and Windows | covers all platforms | not done: stated as not graded |

## Reconciliation

The step set is `{S1..S12}`. The groups named by the steps are `{preserved, ported_tests, io_kinds, app_name_case,
toml_reading, toml_malformed, toml_writer, toml_nesting, integers, basic_toml, basic_toml_malformed,
basic_toml_unicode, yaml_format, yaml_malformed, yaml_unicode, ron_format, ron_malformed, ron_unicode,
ron_identifiers, ron_nesting, toml_unicode}`, exactly the key set of `config['groups']` and the criteria `tests/test_outputs.py` registers, with no surplus on either side. Every manifest
row D1 to D12 is named by a step and every step names a row. The exclusions in the Scope boundary section appear in
no graded check.
