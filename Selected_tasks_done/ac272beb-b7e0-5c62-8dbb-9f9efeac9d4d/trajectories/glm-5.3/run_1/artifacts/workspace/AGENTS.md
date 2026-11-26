# AI Agent Manual (AGENTS.md)

This file provides critical context for AI assistants maintaining the UKSFTA workspace.

## 🤖 Maintenance Protocol

When performing tasks in this repo, the agent MUST:

1. **Plan First:** Propose a technical plan before writing code.
2. **Linting:** Run `cargo clippy --all-targets -- -D warnings` and `cargo test --offline` before concluding any change.
3. **Commit Signing:** ALL commits must be GPG signed (`-S` flag).
4. **Submodule Parity:** After updating tools, run `uksft-tools workspace_manager update` to sync project submodules.

## 🛠 Tooling Logic

- **`build.sh`**: Our primary wrapper. NEVER call `hemtt release` directly; always go through this wrapper to ensure metadata injection.
- **`publishedid`**: This must be treated as a strict requirement. If a project has an ID in `.hemtt/project.toml`, it MUST be in `meta.cpp`.

## 📁 Source of Truth

Consult the following before suggesting architectural changes:

- `docs/ARCHITECTURE.md`: VFS and Logic/Asset separation rules.
- `docs/WORKFLOW.md`: The 4-step pipeline (Sync -> Test -> Build -> Release).

## 🚀 Modernized Toolset Integration (2026-02-14)

### P3D Debinarizer (v1.2.0)

- **Status:** Integrated into Platinum DevOps Suite.
- **HEMTT Alignment:** Fully compatible with HEMTT project structures and prefix mapping.
- **Integrated Commands:**
  - `debinarize`: High-fidelity ODOL to MLOD conversion with path fixing.
  - `migrate-prefix`: Automated project-wide prefix remapping (uses .hemtt/project.toml).
  - `list-models`: HEMTT-aware asset inventory and metadata reporting.
- **Distribution:** Binary deployed at `bin/linux-x64/debinarizer`, with the `p3d_debinarizer` tool of `uksft-tools` wrapping it.
- **Reverse Engineering:** First comprehensive documentation of ODOL v73 format in `docs/ODOL_v73_SPEC.md` (in debinarizer repo).

## 🦀 Rust Port Notes (2026-11-10)

The toolbox is now a single Rust binary, `uksft-tools`, whose command line and
behaviour match the Python scripts exactly (`uksft-tools <tool> <args>` runs
what `python3 tools/<tool>.py <args>` ran).  Findings worth keeping in mind
when changing it:

- The toolbox's data files live where `UKSFTA_TOOLS_ROOT` points; without it,
  the binary looks for the folder above the working directory.
- Python 3.12's `pathlib` normalises `./` away (`Path('./a').parent` is `a`,
  `Path('.') / 'x'` is `x`), and `Path.rglob` visits directories breadth first.
  `os.path.dirname` differs: `dirname('.')` is `''` — use `PyPath::parent` for
  the semantics a script's `Path` had.
- Python's `re` accepts `\Z`; the engines in the offline cache do not, so the
  port maps `\Z` to `\z` in `src/py/pyregex.rs`.  This affects every
  `fnmatch`-style pattern, since `fnmatch.translate` ends with `\Z`.
- `os.walk` classifies a symlink to a directory as a directory (its
  `entry.is_dir()` follows the link) but does not descend into it; `pathlib`
  rglob does not descend either.
- `json.dumps` escapes non-ASCII by default (`ensure_ascii=True`), including
  surrogate pairs for characters outside the BMP; `DumpOptions::default()` in
  `src/py/json.rs` must keep that.
- `xml.etree` decodes `&quot;` in attribute values and re-escapes `"` on the
  way out, and expat reports an undefined entity in an attribute against
  column 0 (`src/py/xml.rs`).
- Python's `round` rounds the double's exact value, so `round(0.005, 2)` is
  `0.01`, and the sign is applied after the magnitude is rounded
  (`round_f` in `src/py/pynum.rs`).
- `glob.glob` matches hidden names in literal components but never in
  wildcard ones, and an absolute pattern is absolute from its first
  component (`glob_glob` in `src/py/fs.rs`).
- The Python behaviour is the spec: when a ported unit test disagrees with
  the binary, check the original script's own output first — the recorded
  expectation may be the bug.
- An absent `nargs='?'` argument with no default is `None`, not `""`
  (`src/py/arg.rs`), and an option of a fixed `nargs` renders its metavar
  once per value in the usage line — `[-rename OLD NEW]`, never `[[-rename
  OLD NEW]]`.
- The three ported test modules live in `tests/` as integration tests; the
  crate has a lib target so they can call the tools' own functions.  Tests
  that change the working directory or `UKSFTA_TOOLS_ROOT` hold a static
  mutex, because those are the process's own.
