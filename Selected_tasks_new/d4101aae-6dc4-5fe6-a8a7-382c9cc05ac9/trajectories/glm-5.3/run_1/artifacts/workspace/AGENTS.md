# Agent instructions

This file provides guidance to AI Agents when working with code in this repository.

Follow the [Coding standards](CODING_STANDARDS.md); it indexes topic guidance in `docs/agents/python/`.

## Agent skills

### Issue tracker

Issues live in GitHub Issues (`callowayproject/bump-my-version`) via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Commands

```bash
# Install for development
uv sync --all-groups

# Run all tests
uv run pytest

# Run a single test file
uv run pytest tests/test_files.py

# Run a single test
uv run pytest tests/test_files.py::test_function_name

# Lint and format
uv run ruff check bumpversion/
uv run ruff format bumpversion/

# Type checking
uv run mypy bumpversion/

# Check docstring coverage (must stay above 95%)
uv run interrogate bumpversion/

# Run pre-commit hooks on all files
pre-commit run --all-files
```

## Architecture

The tool works as a pipeline: read config → detect SCM state → parse current version → run setup hooks → calculate next version → build context → modify files → run pre-commit hooks → commit & tag → run post-commit hooks.

### Key modules

**`bumpversion/cli.py`** — Click-based CLI entry point. Commands: `bump`, `show`, `replace`, `sample-config`, `show-bump`. Routes to `bump.py` or `show.py` for logic.

**`bumpversion/bump.py`** — Core workflow: `get_next_version()` and `do_bump()`. Orchestrates config loading, file modification, and SCM operations.

**`bumpversion/config/`** — Pydantic 2.x models for configuration. `files.py` discovers and reads config from `pyproject.toml`, `.bumpversion.toml`, `setup.cfg`, etc. `models.py` defines `BumpVersionConfig` and `FileChange`.

**`bumpversion/versioning/`** — Version parsing and manipulation. `models.py` has `Version`, `VersionComponent`, `VersionComponentSpec`. `functions.py` has `NumericFunction`, `ValuesFunction`, `CalVerFunction`. `serialization.py` handles template-based version string rendering.

**`bumpversion/files.py`** — `ConfiguredFile` performs search/replace on individual files. `modify_files()` handles batches with dry-run support. Supports glob patterns, data files (JSON/YAML/TOML with key paths).

**`bumpversion/scm/`** — Git (`git.py`) and Mercurial (`hg.py`) backends. Reads current version from tags, creates commits and tags. Supports moveable tags and commit signing.

**`bumpversion/context.py`** — Builds the template context dict injected into version format strings (datetime, SCM info, environment variables).

**`bumpversion/hooks.py`** — Runs setup/pre-commit/post-commit shell hooks with version info as environment variables.

### Configuration model

Config flows from file (`.bumpversion.toml` or `[tool.bumpversion]` in `pyproject.toml`) → CLI overrides → resolved `BumpVersionConfig`. The `current_version` field is the source of truth; it's updated in-place in config files as part of each bump.

### Version components

Each part of a version (major, minor, patch) is a `VersionComponent` with a `VersionComponentSpec` describing its behavior (numeric increment, fixed values list, or CalVer expression). Components have dependency relationships — bumping a higher-order component resets dependent ones.

## Code style

- Line length: 120 characters
- Docstrings: Google style, required on all public symbols (95% coverage enforced by interrogate)
- Ruff with preview mode enabled; see `[tool.ruff.lint]` in `pyproject.toml` for full rule set
- Type annotations required on all function signatures

---

# JavaScript port working notes (session memory)

The Python implementation is being ported to `lib/bumpversion/**` (Node 20, stdlib only).
Reference binary: `/opt/bmv-original/bin/bump-my-version`.

## Layout of the port

- `lib/py/*` – Python semantics: `regex.js` (Python `re` port incl. lookbehind/`^`/`$`
  translation; `match`/`fullmatch` were added for wcmatch), `format.js` (str.format
  specs/conversions), `strftime.js`, `values.js` (PyDateTime/PyPath/pyRepr/pyStr).
- `lib/toml/*` – tomlkit port (round-trip verified byte-exact).
- `lib/click/*`, `lib/rich/*` – click/rich-click/rich port for help, usage errors, panels.
- `lib/wcmatch/*` – wcmatch `glob` port: `wcparse.js` (WcParse/WcSplit translation;
  44-pattern corpus matches Python's `glob.translate` byte-for-byte) and `glob.js`
  (GlobSplit/Glob walking; filesystem results match Python exactly, including order).
- `lib/bumpversion/*` – the ported package.

## Hard-won details

- `fs.opendirSync().readSync()` preserves raw readdir order like Python's `os.scandir`;
  `fs.readdirSync` sorts. Glob output order must match Python exactly.
- `StringIter.match()` must anchor at the position (sticky regex) — `exec` on a slice
  searches anywhere and silently matched `!(` inside later pattern text.
- `_EXCLA_GROUP = r'(?:(?!(?:{})'` has a literal `)` after the group content; the inverse
  placeholder close duplicates the trailing content (Python does not splice it out).
- Lookbehinds: `(?<=...)` must emit `(?<=...)` in JS; repeats over multi-item bodies need
  an explicit `(?:...)` wrapper (`(?:(?!\.)[^/]*?)?`).
- Python `repr` of strings uses single quotes (`pyRepr`), not `JSON.stringify`.

## Session progress (bump behaviour)

- `bump patch --verbose` in a plain folder is now byte-identical (stdout/stderr/files)
  to the original, including the tomlkit-rewritten config file.
- `logger.info(msg, [args])` convention: the adapter unwraps a single-array argument
  (`args.length === 1 && Array.isArray(args[0])`); RootLogger.emit does `%`-formatting.
- `pySplitlines` must drop the trailing empty piece (Python splitlines semantics);
  the verbose context diff uses it, so ranges were wrong before.
- `VersionComponent.pyFormat(spec)` mirrors Python `__format__` (int(value) or the
  string); `keyValString` formats values through `formatValue` so "major=1".
- TOML reads go through `toml.toPlain()` (config files are consumed as plain JS
  objects); only `updateConfigFile`/`sample-config` keep the tomlkit document.
- runCommand now uses `spawnSync` with `stdio: ["inherit","pipe","pipe"]` — Python
  `subprocess.run(capture_output=True)` pipes stdout/stderr; child stderr must not
  leak into ours (broke `bump --bad-option` outside a git repo).
- click parity: `augment_usage_errors` only attaches ctx in `Context.invoke` and
  `Parameter.handle_parse_result`, NOT in `Command.parse_args` — so parser-raised
  `BadOptionUsage` ("Option '--to' requires an argument.") has NO usage block, while
  callback-raised `ConfigurationError` DOES. `NoSuchOption` carries ctx from the
  parser itself. Verified across 20+ error cases.
- `Parameter.getErrorHint`: base = `opts` joined with `' / '`; `Argument` overrides with
  make_metavar; `Option` appends `(env var: 'X')` when show_envvar.
- `NoSuchOption/NoSuchCommand.formatMessage`: no "(Did you mean ...)" when the close
  match list is empty (Python's empty list is falsy).
- difflib: `lib/py/difflib.js` now has ratio/quickRatio/realQuickRatio + `getCloseMatches`
  (heapq.nlargest semantics: ties broken by LARGER string first). Suggestions verified
  equal to Python for the CLI's option/command names.

## Session notes (SCM + TOML append semantics)

- **tomlkit append `parsed` flag**: the "insert plain values before the first
  table" logic in `Container.append` applies ONLY when `!parsed` (tomlkit's
  `container.parsing(False)` after parse). During parsing every item goes in
  sequence — this fixed blank lines moving after key-values inside AoT
  elements and after the files AoT in `[tool.bumpversion]`.
- `moveable_tags` is a LIST of serialization strings; `git tag -f <name>` per
  entry; if an `origin` remote exists it also deletes+p pushes the remote tag.
  A key after `[[tool.bumpversion.files]]` belongs to that AoT element in
  tomlkit semantics (config placed there is silently ignored by bumpversion).
- git comparison harness: `/tmp/cmp-git.sh <setup.sh> <args>` compares exit,
  stdout, stderr, files, git log, tags, tag messages, remote refs and
  `git status` between the original and the port. Consecutive
  "Adding changes in file ..." lines differ in order between runs of the
  ORIGINAL (Python set iteration, hash randomization) — the grader normalizes
  them, so do not "fix" the order.
- `.git/index` differs binary-wise (mtimes) but the grader compares commits,
  tags, refs and `git status` instead — fine.
- Always `git --no-pager` (or set GIT_PAGER=cat) when inspecting state; a
  pager hung the terminal once.

## Session notes (test porting + model fixes)

- Ported test files live next to the Python ones as `*.test.js`; Python test
  files and `tests/conftest.py` must be deleted once every test function name is
  ported (grader greps TAP output for the upstream names).
- Python test-name conventions: parametrized ids append `[<id>]` to the name;
  class-based tests use plain `test_...` names (the class is not part of the
  name) — keep `describe()` for structure but name the `test()` calls exactly.
- JS/Python mapping gotchas found while porting:
  - Python `s * 2` on strings is `s.repeat(2)`; `border.line * 2` → NaN.
  - `pathlib.joinpath` with an ABSOLUTE path discards the base — the upstream
    `test_do_show` passes an absolute tmp path through `fixtures_path.joinpath`.
  - Python raw strings for regex patterns keep `\d` as two characters; the
    SUBJECT string of `parse_version` uses real newlines (`"MAJOR=31\n..."`).
  - `patch.dict(os.environ, clear=True)` → assign `process.env = mocked`
    (Node allows it) and restore in `finally`.
- **`VersionComponentSpec.always_increment`**: Python default is `False`, and a
  `model_validator` sets it to `True` when `calver_format` is set AND the key is
  absent. Implemented via `Object.hasOwn(opts, "alwaysIncrement")`; do NOT use a
  `null` default (breaks `show` output which prints `False`).
- **`VersionComponentSpec.values` stays a LIST** in dumps (pprint `['dev',
  'gamma']`); only `FilesConfig.serialize`/`exclude_bumps`/`include_bumps` are
  tuples.
- **`floatRepr`** implements Python's repr (fixed vs scientific at decpt>16 or
  decpt<=-4, exponent `e+17`/`e-05`); `formatFloat` in yaml_dump maps exactly
  `1e300`/`-1e300` (PyYAML sentinel) to `.inf`/`-.inf` — a real value equal to
  1e300, not Infinity.
- `pyStr`/`pyRepr` now render JS `Set`s like Python sets (`{1, 2}`).
- `autocast`: `PyAutoCastError` is Python's `ValueError` (name "ValueError");
  `listify` wraps cast failures as `TypeError`. int/float regexes use
  `\d(_?\d)*` (underscores between digits).
- `tests/helpers.js`: `captureStdout(fn)` is the `capsys` equivalent (wraps
  `process.stdout.write`); `readFixture`, `insideDir`, `getConfigData`,
  `tmpPath`, `gitRepo` mirror the conftest fixtures.
