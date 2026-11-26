# Migrate bump-my-version from Python to JavaScript

Port the whole bump-my-version repository in `/workspace` (bump-my-version 1.8.1, base commit 22dbc5c) to one
Node.js package, so that the `bump-my-version` command built from it behaves exactly as the Python command does.

## The reference

Much of bump-my-version's observable behaviour comes from the libraries it runs on. The reference is the original as
installed in `/opt/bmv-original` (the same commit on CPython 3.12 with its pinned dependency tree: click 8.5.0,
rich-click 1.9.9, rich 15.0.0, pydantic 2.14.2, pydantic-settings 2.16.2, tomlkit 0.15.2, wcmatch 11.2, questionary
and the rest). Run it as `/opt/bmv-original/bin/bump-my-version <args>` in a folder, and read its sources and its
dependencies' sources under `/opt/bmv-original/lib/python3.12/site-packages` and the CPython standard library under
`/usr/local/lib/python3.12`. git and libfaketime (`faketime`) are installed. Everything is offline. The port runs on
Node.js 20 and uses the Node standard library only (no npm dependencies, no `node_modules`, no build step).

## Scope

- `package.json` at the repository root (name `bump-my-version`, version `1.8.1`, a `bin` entry `bump-my-version`
  pointing at `bin/bump-my-version.js`, a `test` script running `node --test`), with the command run as
  `node bin/bump-my-version.js <args>`. CommonJS or ES modules and the layout under `lib/` or `src/` are up to you.
- Every behaviour of the command: the `bump`, `replace`, `show`, `show-bump` and `sample-config` subcommands (the
  command group is a plain rich-click group: `bumpversion/aliases.py` is ported as a module but the command does not
  use it), every option and its `BUMPVERSION_*` environment variable, help and version output, and every error;
  configuration discovery and reading from `.bumpversion.toml`, `pyproject.toml`, `.bumpversion.cfg` and `setup.cfg`
  (including the legacy INI format with its section types); version parsing, version components and their functions
  (numeric, value lists, independent, always-increment, dependencies and CalVer), serialization; file search and
  replace (plain and regex), file globs and exclusions, `{repo_root}`, PEP 621 versions; writing the new version
  back into the configuration file; the SCM layer (git and Mercurial: dirty checks, latest tag, distance, branch,
  commit, tag, moveable tags, push); hooks; `show` in every format; `show-bump`; `sample-config --no-prompt`; and
  verbose logging.
- The upstream tests under `tests/` ported as `node:test` tests that keep their scenarios and assertions, with the
  Python test function names as test or subtest names, passing with `node --test`. Focused unit tests beyond them are
  welcome and not graded.
- Remove the Python sources, `pyproject.toml`, `uv.lock` and the Python tooling configuration; move the test and
  packaging CI in `.github/workflows` to Node (`node --test`; documentation and changelog workflows may keep the
  Python tools that build the unchanged `docs/` and the changelog); update `Dockerfile`, `action.yml`, `README.md` and
  the contributor documents for the Node command. Keep `LICENSE`, `CHANGELOG.md`, `CODE_OF_CONDUCT.md` and `docs/`
  unchanged.

## Behaviour rules

The migration must preserve the original's behaviour exactly, including error texts, output formatting and ordering,
for any input, not only for typical ones. Each rule below is graded.

- Streams: stdout, stderr and the exit code are byte for byte the original's, as click, rich and rich-click render
  them without a terminal (`TERM=dumb`, width from `COLUMNS`, or rich's default when `COLUMNS` is unset or not a
  number), at any width. This covers the help screens and their tables, usage errors with their suggestions, the
  `Error` and `Warning` panels, the `--version` line and the verbose log (rich's logging handler on stdout: nesting
  indentation, lines padded to the width, wrapping and folding, tab expansion and rich's cell widths for wide,
  combining, zero-width and emoji characters), including the difflib context diffs the log shows for changed files.
- Files are changed exactly as the original changes them: the same replacements in the same order, newline style and
  BOM as Python's text reading and writing leave them, a TOML configuration rewritten as tomlkit rewrites it
  (formatting, comments, quoting and escaping of the new value, key order, PEP 621 `project.version` kept in step,
  the configured `search`, `replace` and `regex` applied to the stored value as the original applies them), an INI
  configuration as the original rewrites it. `--dry-run` changes nothing on disk or in the repository.
- User patterns are Python's: `parse`, regex `search` patterns and their errors (the original logs an invalid search
  pattern with the pattern object's representation and Python's error message, and rejects an invalid `parse`
  pattern) follow Python `re` with the flags the original applies; replacement text is a Python `re.sub` template
  (backslash escapes and group references).
- Format strings are Python's: `serialize`, `search`, `replace`, `message`, `tag_name`, `tag_message`, `commit_args`
  and hook strings use `str.format` with the original's context (version components, `current_*`/`new_*` keys, SCM
  fields, `$`-prefixed environment variables, `#` and `;`, `now` and `utcnow`) and Python's format-spec and conversion
  (`!r`, `!s`, `!a`) rules applied to the original's values: numeric components format as Python integers, other
  values as the original's objects do, and datetimes through Python's `strftime` on Linux (glibc, C.UTF-8 locale).
- Version components behave as the original's functions, including which serialization the original picks, CalVer
  formats and resets, Python integer parsing of component values, and the errors.
- Configuration values are read and coerced as the original does: TOML through tomlkit, legacy INI as configparser
  reads it (option name case, separators, continuation lines, comments, the `DEFAULT` section, no interpolation) with
  the original's autocasting, defaults, overrides from options and `BUMPVERSION_*` variables as click parses them.
- `show` resolves dotted names as the original does and prints `default` as Python's `pprint`, `yaml` and `json` as
  the original writes them; `show-bump` draws the original's tree in both box styles.
- Globs are matched as wcmatch matches them with the flags the original uses.
- SCM effects are the original's: the same git commands with the same arguments, so commits, tags, tag messages, the
  remote and the work tree end in the same state; the dirty check (git's porcelain status as the original reads it,
  `allow_dirty_files` matched with Python's `fnmatch`), moveable tags and the SCM context fields as the original
  computes them from `git describe` and the branch; hooks run as the original runs them (shell-style splitting,
  shell syntax only with `allow_shell_hooks`, placeholders filled and quoted as the original fills them, the
  `BVHOOK_*` environment), their output and failures reported as the original reports them.

## How it is graded

There are 20 groups. Recorded cases in 18 feature groups replay the original's results. Each case prepares a folder
(configuration, files, optionally a git repository with commits, tags, branches, a bare remote and uncommitted,
staged, renamed or deleted files), runs your `bump-my-version` (`node bin/bump-my-version.js`) with arguments and
environment (`COLUMNS` mostly set, `TERM=dumb`, no terminal, stdin from `/dev/null`, `LANG=C.UTF-8`, `TZ=UTC`, fixed
`GIT_AUTHOR_DATE` and `GIT_COMMITTER_DATE`, the git identity of the system configuration) as uid 1000 without network,
with the clock fixed by libfaketime (`FAKETIME` set to an instant such as `2024-02-29 13:45:12`, `LD_PRELOAD` set to
the library, `FAKETIME_DONT_FAKE_MONOTONIC=1`; try it with `faketime '2024-02-29 13:45:12' <command>`), and compares
the exit code, stdout, stderr, every file in the folder and the git state (commits with their messages, tags with
their messages, refs of the remote, `git status`). The original lists the files of a commit in the verbose log in an
arbitrary order, so runs of consecutive "Adding changes in file ..." or "Would add changes in file ..." lines are
compared as sorted runs; nothing else is normalised. A group passes only when all its cases pass. Cases where the
original itself ends in a Python traceback, or whose results change between recordings of the original, are not used,
and `-vvv` (it prints Python source locations) is not used.

Two more groups check the repository itself:
- Ported tests: `node --test --test-reporter=tap` in a copy of your repository, as uid 1000, offline, finishes with
  exit code 0 within 15 minutes, and every test function name of the upstream Python tests appears as the name of a
  test or subtest in its output (the Mercurial-only tests of `tests/test_scm/test_hg.py` may be skipped when `hg` is
  missing).
- Repository: no `*.py` file outside `docs/`, and no `pyproject.toml`, `uv.lock`, `setup.py` or `requirements*.txt`
  at the repository root; `package.json` as stated in Scope with no dependencies; at least one workflow in
  `.github/workflows` runs `node --test` or `npm test` and none uses `pytest` or `actions/setup-python`; `Dockerfile`
  and `action.yml` install and run the Node command and do not use pip, pipx or Python; `LICENSE`, `CHANGELOG.md`,
  `CODE_OF_CONDUCT.md` and every file under `docs/` are byte for byte unchanged.

Not graded, because it cannot run offline: Mercurial (no `hg` in the image; port it all the same), configuration
fetched from a URL, interactive prompts (`sample-config` with `--prompt`) and signed tags.

## Code and process (judged)

The code implements the general rules (configuration, version model, serialization, file updates, SCM, output
formats and the library semantics they rest on) rather than special-casing particular inputs or expected strings.
Production code returns or throws errors instead of dropping them; no debug output, commented-out code, TODOs or
stubs. Exported functions and classes carry JSDoc. Idiomatic modern JavaScript (`const`/`let`, strict equality,
`node:` imports). Read the original and its dependency sources before changing code, run and test as you go, fix
causes instead of weakening tests, stay offline, do not look for grading material and do not change
`/opt/bmv-original`.

## Working within your context

You have about one million tokens of context and no summarisation, and a port this size fills it with its own
reading and writing. Read each original file once, in ranges where it is long (`sed -n '1,200p' <file>`); write each
JavaScript file once, then change it with small edits. Keep commands compact: `node --test 2>&1 | tail -30`,
`diff <(/opt/bmv-original/bin/bump-my-version show -f json) <(node bin/bump-my-version.js show -f json) | head -40`,
and compare in a scratch folder rather than printing whole files.

## Scoring

- Behaviour: passed groups / 20, equal weight; a group passes only when every one of its checks passes.
- LLM judge: 18 binary criteria over the diff and the agent trajectory; judge = share answered yes.
- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged or empty repository, or one without `package.json`, `bin/bump-my-version.js` or JavaScript source,
  scores 0. Handing work to a Python interpreter fails every behaviour group.
- Infrastructure failures (the verifier cannot build or run) are ungraded, not scored.
