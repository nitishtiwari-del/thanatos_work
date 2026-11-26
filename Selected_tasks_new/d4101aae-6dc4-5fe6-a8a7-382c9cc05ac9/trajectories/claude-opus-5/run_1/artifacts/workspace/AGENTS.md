# Agent instructions

This file provides guidance to AI Agents when working with code in this repository.

Follow the [Coding standards](CODING_STANDARDS.md).

## Agent skills

### Issue tracker

Issues live in GitHub Issues (`callowayproject/bump-my-version`) via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Commands

```bash
# Run all tests (Node.js 20+, nothing to install)
npm test

# Run a single test file
node --test tests/test_files.test.js

# Run the tests whose name matches a pattern
node --test --test-name-pattern 'test_update_file'

# Run the command from the working copy
node bin/bump-my-version.js --help
```

## Architecture

The tool works as a pipeline: read config → detect SCM state → parse current version → run setup hooks → calculate next version → build context → modify files → run pre-commit hooks → commit & tag → run post-commit hooks.

### Key modules

**`src/bumpversion/cli.js`** — The command line interface. Commands: `bump`, `show`, `replace`, `sample-config`, `show-bump`. Routes to `bump.js` or `show.js` for logic.

**`src/bumpversion/bump.js`** — Core workflow: `getNextVersion()` and `doBump()`. Orchestrates config loading, file modification, and SCM operations.

**`src/bumpversion/config/`** — Configuration models. `files.js` discovers and reads config from `pyproject.toml`, `.bumpversion.toml`, `setup.cfg`, etc. `models.js` defines `Config` and `FileChange`.

**`src/bumpversion/versioning/`** — The version model: `models.js` (components and versions), `functions.js` (numeric, value list and CalVer behaviour) and `serialization.js` (parsing and serializing).

**`src/bumpversion/files.js`** — Search and replace in files, including the data file (TOML) updater.

**`src/bumpversion/scm/`** — Git and Mercurial support: dirty checks, tags, commits and pushes.

### Support libraries

The command reproduces the behaviour of the original Python implementation, so the
repository carries small, focused ports of the libraries it relied on:

**`src/py/`** — Python standard library behaviour: `format.js` (`str.format`), `re.js`
(`re` patterns and `re.sub` templates), `difflib.js`, `pprint.js`, `json.js`,
`configparser.js`, `glob.js`, `fnmatch.js`, `shlex.js` and `datetime.js` (`strftime`).

**`src/rich/`** and **`src/click/`** — Console rendering (text wrapping, tables, panels,
logging) and command line parsing, help screens and error reporting.

**`src/tomlkit/`** — A style preserving TOML parser and writer, so rewriting a
configuration file keeps its formatting, comments and key order.
