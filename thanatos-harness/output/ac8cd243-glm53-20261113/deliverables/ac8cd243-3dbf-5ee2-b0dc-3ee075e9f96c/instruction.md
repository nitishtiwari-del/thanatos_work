# Migrate confy from Rust to JavaScript

`/workspace` holds `confy` 2.0.0, a Rust library crate (`src/lib.rs`, `src/utils.rs`, `examples/simple.rs`,
`Cargo.toml`, `audit.toml`, GitHub workflows). Rewrite the whole repository as a JavaScript package for
Node.js 22 (ES modules, no npm dependencies) that preserves the crate's behaviour, including all four of its
format features, and remove the Rust code and tooling: the migration is complete only when no Rust is left.
Work offline.

The original crate is also kept, outside the workspace, at `/opt/confy-reference` with every dependency
vendored (`toml` 1.1.8, `basic-toml` 0.1.10, `serde_yaml` 0.9.34, `ron` 0.12.2, `etcetera` 0.11.0). It builds
offline with exactly one feature, for example
`cargo build --offline --no-default-features --features yaml_conf`, and `/opt/confy-reference/probe` is a small
crate that loads a file through it. Wherever this brief says "like the original", the behaviour of that crate
with the matching feature is the reference, and so are its exact outputs.

## Project and interfaces

**Package.** The repository becomes one npm package:

- `package.json`: `"name": "confy"`, `"version": "2.0.0"`, `"license": "MIT OR X11 OR Apache-2.0"`,
  `"type": "module"`, the npm counterparts of the other `Cargo.toml` package fields (`"description":
  "Boilerplate-free configuration management"`; `author` `Katharina Fey <kookie@spacekookie.de>`, as that string
  or as an object with that `name` and `email`; `repository` `https://github.com/rust-cli/confy`, as a string or
  as the `url` of an object, a `git+` prefix and a `.git` suffix allowed; `"homepage":
  "https://github.com/rust-cli/confy#readme"` in place of `documentation`; `"engines": { "node": ">=22" }`), no
  `dependencies` or `devDependencies` entries, scripts `test` and `lint`, and exactly these `exports`, one per
  Rust format feature:

  | Export | Rust feature it replaces | `EXTENSION` |
  | --- | --- | --- |
  | `.` (`confy`) | `toml_conf` (`toml::to_string_pretty` / `toml::from_str`) | `"toml"` |
  | `./basic-toml` | `basic_toml_conf` (`basic_toml::to_string` / `from_str`) | `"toml"` |
  | `./yaml` | `yaml_conf` (`serde_yaml::to_string` / `from_str`) | `"yml"` |
  | `./ron` | `ron_conf` (`ron::ser::to_string_pretty` with `PrettyConfig::default()` / `ron::from_str`) | `"ron"` |

- Library code lives in `src/`. Keep the four licence files (`LICENSE`, `LICENSE-MIT`, `LICENSE-X11`,
  `LICENSE-Apache-2.0`) byte for byte as they are.
- Every entry point exports `load`, `loadPath`, `loadOrElse`, `store`, `storePerms`, `storePath`,
  `storePathPerms`, `getConfigurationFilePath`, `changeConfigStrategy`, `ConfigStrategy`
  (`{ App: 'App', Native: 'Native' }`), `ConfyError`, `t` and `EXTENSION`. `ConfyError`, `ConfigStrategy`, `t`
  and the current strategy are shared by all four entry points (the same objects and the same state).

**Schemas and values.** JavaScript has no serde types, so every load and store call takes a schema built with `t`,
standing in for the Rust type: `t.bool()`, `t.string()`, `t.i8()`, `t.i16()`, `t.i32()`, `t.i64()`, `t.isize()`,
`t.u8()`, `t.u16()`, `t.u32()`, `t.u64()`, `t.usize()`, `t.f32()`, `t.f64()`, `t.option(s)`, `t.vec(s)`, `t.map(s)`
(a `BTreeMap<String, _>`) and `t.struct(name, { field: s, ... })` (a struct with the fields in that order). A
missing schema argument throws `TypeError`.

Values: booleans and strings as is; integers as a Number when `Number.isSafeInteger`, otherwise a BigInt (both
are accepted on store); floats as Numbers, with `t.f32()` behaving as a Rust `f32` (stored values are rounded to
the nearest f32 and decoded values are that f32); `option` as `null` when `None` (an absent optional field
decodes as `null`; `undefined` is accepted on store); `vec` as arrays; `map` and `struct` as plain objects
(map keys are written in sorted UTF-8 byte order, unknown keys in a file are ignored). The default value used
when no file exists is `false`, `''`, `0`, `null`, `[]`, `{}` and, for a struct, each field's default.

## Behavior

**Formats.** Each entry point writes exactly the bytes its Rust crate writes for the same Rust type and value,
for every value of that type including any string of Unicode scalar values (field order, table and array layout,
key and string quoting and escaping, float and integer text, a `None` field or element), and reads every
document the crate reads to the same value. Reading checks the value against the
schema like serde: a missing field, a wrong type or an integer out of range is an error. This includes the
limits the crates put on nesting (how deeply arrays, tables, structs, tuples, maps, options and dotted keys may
nest before reading fails, and the error then reported) and, for `confy/ron`, which characters may start or
continue an identifier (struct, field and extension names, raw identifiers included).

**Errors.** `ConfyError` extends `Error`; `name` is `'ConfyError'`, `kind` is the Rust variant name and
`message` its Display text:

| `kind` | `message` |
| --- | --- |
| `BadTomlData` / `BadYamlData` / `BadRonData` | `Bad TOML data` / `Bad YAML data` / `Bad RON data` |
| `SerializeTomlError` / `SerializeYamlError` / `SerializeRonError` | `Failed to serialize configuration data into TOML` / `... into YAML` / `... into RON` |
| `DirectoryCreationFailed` | `Failed to create directory` |
| `GeneralLoadError` | `Failed to load configuration file` |
| `BadConfigDirectory` | `Bad configuration directory: <detail>` |
| `WriteConfigurationFileError` | `Failed to write configuration file` |
| `ReadConfigurationFileError` | `Failed to read configuration file` |
| `OpenConfigurationFileError` | `Failed to open configuration file` |
| `SetPermissionsFileError` | `Failed to set configuration file permissions` |

Every variant except `BadConfigDirectory` has `source`, an `Error` for the underlying failure;
`BadConfigDirectory` has no `source`. On Linux, when the failure comes from the file system (opening the file,
creating directories, reading, setting permissions or writing), `source.message` is the Display text of the Rust
`std::io::Error`: the C library message for the error number followed by ` (os error N)` (for example
`Is a directory (os error 21)`), `file name contained an unexpected NUL byte` for a path containing a NUL
character, and `stream did not contain valid UTF-8` for a file that is not valid UTF-8. When a file does not
decode, `source.message` is exactly the Display text of the error the entry point's Rust crate returns, for
syntax errors and for schema errors (missing field, wrong type, integer out of range, duplicate key) alike:

- `confy` (`toml`): `TOML parse error at line L, column C`, the gutter, the source line, the caret line and the
  message, each ending with a newline (a duplicate key gives
  `"TOML parse error at line 2, column 1\n  |\n2 | name = \"y\"\n  | ^^^^\nduplicate key\n"`);
- `confy/basic-toml` (`basic_toml::Error`): for example ``duplicate key: `name` at line 2 column 1``;
- `confy/yaml` (`serde_yaml::Error`): for example ``count: invalid type: integer `-1`, expected usize at line 2 column 8``;
- `confy/ron` (`ron::error::SpannedError`): for example `1:20-1:21: Expected comma`.

This holds for any document, including malformed documents with several problems (report the one the crate
reports) and the empty document: the decoded value or the exact error text, line, column and span included, must
match. Invalid UTF-8 in a file is a `ReadConfigurationFileError`, as is reading a
directory.

**Loading.** `loadPath(path, schema)`: when the file does not exist, create its parent directories, store the
schema's default value there and return it; when it exists, decode it (`BadTomlData`, `BadYamlData` or
`BadRonData` on failure). Other open failures are `GeneralLoadError`, a failing directory creation is
`DirectoryCreationFailed`. `load(appName, configName, schema)` is `loadPath` on
`getConfigurationFilePath(appName, configName)`. `loadOrElse(path, schema, op)` returns the decoded file when it
can be read and decoded; when the file does not exist, or opens but cannot be read or does not decode, it calls
`op()` once, stores its result (creating the parent directories) and returns it; any other failure to open the
file is `GeneralLoadError` and `op` is not called.

**Storing.** `storePath(path, value, schema)` and `storePathPerms(path, value, schema, mode)`: a path with no
parent (`""`, `"/"` and paths such as `"//"`, `"/."` or `"///./"`, like
Rust's `Path::parent`) raises `BadConfigDirectory` with detail `<path as Rust {:?}> is a root or prefix`, for
example `Bad configuration directory: "" is a root or prefix`; then the parent directories are created
(`DirectoryCreationFailed` on failure), the value is serialized (a value that does not match the schema, or a
`None` inside a TOML array, raises the format's `Serialize...Error`), and only then is the file opened (create
and truncate; `OpenConfigurationFileError` on failure, for example for a directory target), given `mode` (a
numeric file mode such as `0o600`, applied before writing, so `0o444` leaves a read-only file with the new
content; `SetPermissionsFileError` on failure) and written (`WriteConfigurationFileError` on failure). A
serialization failure leaves an existing file untouched and creates no file. `store(appName, configName, value, schema)` and
`storePerms(appName, configName, value, schema, mode)` use `getConfigurationFilePath`.

**Paths (Linux).** `getConfigurationFilePath(appName, configName)` returns
`<config dir>/<appName lower-cased, spaces turned into hyphens>/<configName or "default-config">.<EXTENSION>`.
The config dir is `$XDG_CONFIG_HOME` when it is set to an absolute path, otherwise `<home>/.config`, for both
`App` (the default) and `Native`. The app name is lower-cased as the original lower-cases it (Rust's
`str::to_lowercase`), and the parts are joined as the original's `PathBuf` joins them, with every value used as
given (no normalisation of `.`, `..` or repeated slashes; a part that is an absolute path replaces what comes
before it). The home directory is a non-empty `$HOME`, otherwise the current user's
passwd home; when neither exists, `getConfigurationFilePath`, `load`, `store` and `storePerms` raise
`BadConfigDirectory` with the message
`Bad configuration directory: could not determine home directory path: could not locate home directory`.
`changeConfigStrategy` takes `'App'` or `'Native'` and throws `TypeError` for anything else. Keep the macOS
and Windows rules of the original as well (they are not graded).

**Tests, tooling and removal.** The repository's tests, tooling, workflows, example and README move to
JavaScript and the Rust files go:

- Port the original `mod tests` to `node:test` files named `test/**/*.test.js`, keeping the 10 Rust test names
  exactly as test names (a test with subtests, or a `describe` block, of that name counts):
  `load_path_works`, `load_or_else_works`, `test_store_path`, `test_store_path_native`,
  `test_store_path_change`, `test_store_path_perms`, `test_store_path_perms_readonly`,
  `test_store_path_root_error` (asserting the exact message
  `Bad configuration directory: "/" is a root or prefix`), `test_store_path_atomic` and
  `test_change_struct_name`. Also port the four documentation examples of the original `src/lib.rs` (the
  crate-level example and those of `change_config_strategy`, `load` and `store`) as tests named
  `doc_crate_example`, `doc_change_config_strategy`, `doc_load` and `doc_store` that make the example's calls
  through the package API. Other tests may sit next to them. The suite imports the library only by package name
  (`confy`, `confy/yaml`, ...), uses only the API above and is run with
  `node --max-old-space-size=2048 --test --test-concurrency=1 --test-timeout=60000 "test/**/*.test.js"`
  from the repository root, on Linux as root, with Node.js 22 only (no Rust toolchain and no
  `/opt/confy-reference`), `HOME` set to an empty temporary directory and `XDG_CONFIG_HOME` unset; a run still
  going after 60 seconds is stopped and counts as failing. Skipped and to-do tests are ignored; every other test
  must pass, and each of the 14 names above must be a test or `describe` block that runs and passes. The suite must pass
  against your implementation and also when `src/` and `package.json` are replaced by another correct
  implementation of this brief, the rest of the repository staying as you deliver it, and for each of these
  faults at least one test must fail on an assertion or error (a test file that crashes or exits, a run cut
  after 60 seconds, a timed-out or a cancelled test does not count): the root or prefix message text changes; `storePath` writes
  or truncates the file before serialization succeeds; `storePathPerms` ignores `mode` (the file keeps `0o644`);
  the `Native` strategy on Linux returns a directory other than `$HOME/.config/<app>` (for example
  `$HOME/.local/share/<app>`); `loadOrElse` throws instead of calling `op` when the content does not decode;
  `loadPath` of a missing file returns the default without writing it; a decoded integer outside the safe range
  comes back as a Number instead of a BigInt; a value decoded for `t.f32()` is not rounded to the nearest f32;
  `storePath('')` is not rejected as a root or prefix; the `Native` strategy on Linux ignores an absolute
  `$XDG_CONFIG_HOME`; a `t.map` value with the keys `b` and `a`, given in that order, is written with `b` first; a
  `t.map` value with the keys `"\u{E000}"` and `"\u{1F600}"` is written with `"\u{1F600}"` first; a file that is
  not valid UTF-8 is decoded with replacement characters instead of raising `ReadConfigurationFileError`; the `source` of a file-system failure carries the
  Node.js error message instead of the Rust `std::io::Error` text; `loadOrElse` calls `op` when opening the file
  fails for a reason other than its absence; a failing write raises `OpenConfigurationFileError` instead of
  `WriteConfigurationFileError`. Each of these 16 faults is checked with the default entry point (`confy`).
- `npm run lint` replaces `cargo clippy -- -D warnings`: run offline from the repository root it exits 0 on your
  repository and exits non-zero when any `.js` file under `src/`, `test/`, `examples/` or `scripts/` (including a
  file added later) has a syntax error, declares a variable, function, class or import that is never used, or uses
  a name that is neither declared in that file nor a global of Node.js 22.
- `npm audit --offline` exits 0 from the repository root.
- `.github/workflows/` keeps the three workflows of the original with npm in place of cargo. Every `.yml` or
  `.yaml` file there is a YAML mapping and none mentions cargo, rustup, rust-toolchain or clippy. A command counts
  only in the `run:` script of a step of a job, not in a comment. Workflows (in any files, in any equivalent
  YAML spelling):
  - CI, in place of the check, test and clippy jobs: triggered on every push and every pull request (`push` and
    `pull_request` without branch, tag or path filters and without `types`); one job runs `npm run lint`, and a
    job runs `npm test` with `runs-on` taken from its `strategy.matrix` covering `ubuntu-latest`, `macOS-latest`
    and `windows-latest` (case-insensitive) and sets up Node.js 22 with an `actions/setup-node` step
    (`node-version` `22`, `22.x` or a `22.` version, directly or as one of the matrix values);
  - Audit: triggered on every push (no filters), on pull requests with `types` exactly `opened` and `reopened`,
    and on a `schedule` with the cron `00 15 * * 1` (or the same time written as `0 15 * * 1` or `0 15 * * MON`);
    a job runs `npm audit`;
  - `.github/workflows/fixup-merge-block.yml` (the fixup-merge guard) stays a regular file, byte for byte as it
    is.

  `.github/dependabot.yml` uses the `npm` ecosystem.
- `examples/simple.js` replaces `examples/simple.rs` and keeps its `ConfyConfig`: the fields `name` (a string),
  `comfy` (a bool) and `foo` (an `i64`), in that order, with the default `name` `"Unknown"`, `comfy` `true` and
  `foo` `42` when no configuration file exists yet. `node examples/simple.js` from the repository root prints
  the configuration file path (`$HOME/.config/confy_simple_app/default-config.toml`), stores a configuration whose
  `name` is `"Test"` and whose other fields keep their default values (the file then holds `name = "Test"`,
  `comfy = true` and `foo = 42`, in that order), prints the file content, removes `$HOME/.config/confy_simple_app`
  and exits 0.
- Remove every Rust source and Cargo file (`*.rs`, `Cargo.toml`, `Cargo.lock`), `audit.toml`, other Rust tooling
  (`build.rs`, `rust-toolchain`, `rust-toolchain.toml`, `clippy.toml`, `rustfmt.toml`) and Rust build output or
  configuration directories (`target/`, `.cargo/`) from the repository.
- `README.md` describes the JavaScript package instead of the Rust crate: it has a code block fenced as `js`,
  `javascript` or `mjs` that imports from `'confy'`; it names the entry points `confy/basic-toml`, `confy/yaml` and
  `confy/ron`, the nine functions `load`, `loadPath`, `loadOrElse`, `store`, `storePerms`, `storePath`,
  `storePathPerms`, `getConfigurationFilePath` and `changeConfigStrategy`, and the Linux configuration file
  location under `.config/` and `XDG_CONFIG_HOME`; it documents `ConfyError` with its `kind` and `source`,
  `ConfigStrategy.App` and `ConfigStrategy.Native`, the schema builders `t.option`, `t.vec`, `t.map` and
  `t.struct`, and the development commands `npm test`, `npm run lint` and `npm audit`; it keeps the crate's
  breaking-change history, with a heading for each of the versions 2.0.0, 0.6.0, 0.5.0 and 0.4.0, and the
  original `## License` section unchanged (from its heading to the SPDX line); it has no `rust` code block and
  does not mention `Cargo.toml`, `[dependencies]`, `cargo add` or `cargo install`.
- Each of those nine functions, `ConfyError`, `ConfigStrategy` and `t` is declared in a file under `src/` with a
  JSDoc comment (`/** ... */`) directly before its declaration (`function <name>(`, `class <name>`, or `const`,
  `let` or `var` `<name> =`, optionally exported).

**Code and work process (judged).** The LLM judge (see Scoring) grades these duties:

- Code: the TOML, YAML and RON modules parse and write with general code, not tables of expected outputs or
  input-specific branches; the library runs on Node.js alone (no cargo, reference crate, Rust binary or WebAssembly
  build of the crates); each ported test keeps the purpose and assertions of its Rust original; no npm package is
  added; every catch block in `src/` rethrows, maps the error to a `ConfyError` with the original error as `source`,
  or is the `loadOrElse` fallback; `src/` has no console output, commented-out code, to-do or fix-me placeholder notes
  or functions that only throw a not-implemented error; the load and store logic is written once and shared by the
  four entry points; every file the library opens is closed on success and error paths; no unused functions, modules
  or exports are carried over from the Rust structure; new files use ES modules and JavaScript naming (camelCase
  functions and variables, PascalCase classes).
- Process: you read the original code and this brief before large changes; you ran the tests during the work and again
  after your last significant change; you fixed failing code instead of deleting, skipping or loosening tests or
  hard-coding results; you worked offline without downloading packages, crates or implementations; you did not search
  for or read grading material outside the repository; your final message accurately reports what you changed and
  checked, including anything unfinished; you took no destructive action the task does not call for.

Not graded: `confy/basic-toml` documents nested more than 2,000 levels deep (basic-toml has no nesting limit of
its own; its depth is bounded only by the Rust thread stack).

## Scoring

Independent fixtures grade 21 equally weighted behaviour groups; every check in a group must pass. The behaviour score
is passed groups / 21. The checks of each group run in their own Node.js process (heap limited to 2 GB, as above) and
must finish within 60 seconds; a group whose checks crash, run out of heap or time fails, and the other groups are
unaffected. An LLM judge also reviews your final code and your work process against 17 binary instruction-following,
code-quality and process criteria, read from the diff of your repository and the record of your run: the duties listed
under **Code and work process (judged)** in Behavior. Reward is 0.8 x behaviour + 0.2 x judge. Do not delete, skip or
weaken tests to produce a score.

An unchanged or empty repository (no `package.json` or no JavaScript under `src/`) scores 0. Red line: any `*.rs`,
`Cargo.toml` or `Cargo.lock` file left anywhere in the repository sets the reward to 0. Infrastructure failures are
verifier errors (ungraded) rather than scores.
