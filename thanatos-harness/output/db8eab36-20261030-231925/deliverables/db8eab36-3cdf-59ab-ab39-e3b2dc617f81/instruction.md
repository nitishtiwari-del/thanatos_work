# Rewrite Python-Markdown in Rust

## Goal

`/workspace` is `Python-Markdown/markdown` at `b41e0aaf1181f1a8cb200cf5a815aad7c0020d23` (release 3.11.2). Replace the
Python library with a Rust implementation of Python-Markdown and of its command line: a Cargo package named `markdown`
at the repository root that builds a binary named `markdown` behaving exactly like `python -m markdown`.

## Scope

The whole Markdown pipeline (preprocessors, block processors, inline patterns, tree processors, postprocessors and
the serializer) and the bundled extensions `extra` (`abbr`, `attr_list`, `def_list`, `fenced_code`, `footnotes`,
`md_in_html`, `tables`), `admonition`, `legacy_attrs`, `legacy_em`, `meta`, `nl2br`, `sane_lists`, `smarty`, `toc`
and `wikilinks`, with every configuration option a JSON value can set. Syntax highlighting (`codehilite`, which needs
Pygments) is left out and not graded.

The command line keeps every option of the original: `-f`, `-e`, `-o`, `-n`, `-x`, `-c`, `-q`, `-v`, `--noisy`,
`--help` and `--version`, with the original's option parsing, help text and usage errors. Extension names resolve as
the original resolves them: entry point names, module paths of the bundled extensions and of the other modules of the
`markdown` package, `module:Class` forms, and names that cannot be imported. `-c` reads JSON (the original as
installed has no YAML library). `-e` covers the codecs `utf-8`, `utf-8-sig`, `latin-1`, `ascii`, `cp1252`, `utf-16`,
`utf-16-le`, `utf-16-be`, `utf-32`, `utf-32-le` and `utf-32-be` under every name Python's codec lookup accepts for
them; other codec names that Python knows are not graded.

Across the repository: delete the Python package (`markdown/`), its packaging and tooling (`pyproject.toml`,
`tox.ini`, `uv.lock`, `MANIFEST.in`, the coverage, codecov and spelling configurations, `tools/`), the documentation
site build that renders the Python sources (`mkdocs.yml`, `.zensical/`) and the Python tests. Port the tests to
`cargo test`: the file based tests under `tests/basic`, `tests/misc` and `tests/extensions` with the options
`tests/test_legacy.py` gives them, and the cases of `tests/test_syntax`. Update `README.md`, `INSTALL.md`, the
`makefile` and the GitHub workflows for Cargo. Keep `LICENSE.md`, the copyright headers of the files you port and the
pages under `docs/`.

## Behaviour contract

The original program is the specification. For any command line, standard input and input files, the `markdown`
binary must write the same bytes to standard output, write the same output file, exit with the same status and write
the same standard error, including help, usage errors, debug messages and the original's quirks. Where the original
ends with a Python traceback (exit status 1), only its standard error before the traceback and the traceback's last
line (the exception) must match. The program runs non-interactively: standard streams are pipes or files,
`LANG=C.UTF-8`, `COLUMNS` and `LINES` unset. Python's string semantics (Unicode character classes, case mapping, tab
expansion), its regular expression dialect, `html.parser` and codec behaviour are part of that behaviour.

## Environment

Rust 1.99.1 with rustfmt and clippy works offline with the crate set in `/opt/cargo-vendor`, configured through
`CARGO_HOME=/opt/cargo-home`: `fancy-regex` 0.20.0 and its dependencies (`regex-automata`, `regex-syntax`,
`aho-corasick`, `memchr`, `bit-set`, `bit-vec`). There is no network. The original runs as
`/opt/original/bin/python -I -m markdown` on Python 3.12, and an unchanged copy of the repository is in
`/opt/original/src`.

## Constraints

- The package builds with `cargo build --release --offline` using only that crate set; a build script, cargo or
  toolchain configuration inside the repository is not used when it is built for grading, and neither Python nor the
  original program is available to the binary at run time.
- Compute everything in Rust. Never run, embed or call the original or Python at run time, store outputs recorded from
  the original, or special-case particular inputs. Character data of Python's standard library (Unicode properties,
  HTML entity tables, codec names) may be generated into the crate.
- Write idiomatic Rust that is rustfmt-formatted and clippy-clean, organised into modules, with errors returned as
  values, explanatory comments where behaviour looks arbitrary, and no TODOs, placeholders or debug output.
- An absent migration scores 0: no `Cargo.toml` with Rust sources at the repository root, a `markdown` binary that
  does not build, or a binary that hands the work to Python or the original program (running `python`, `pip` or
  `markdown_py`, or embedding a Python interpreter).

Read the original code and these requirements before changing anything, and run the original to see how it behaves.
Build and test while you work and again after your last significant change, reading the results, and fix failures
at their cause rather than deleting, skipping or loosening tests or hard-coding results. Work offline without
downloading packages or fetching implementations, never look for grading or solution files outside the repository,
take no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of what you changed,
what you checked and anything unfinished.

## Scoring

Independent immutable fixtures grade 16 equally weighted behaviour groups; every check in a group must pass. The
behaviour score is passed groups / 16. An LLM judge also reviews your final code and your work process against 19
instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. An unchanged or
absent migration, as defined above, scores 0. Infrastructure failures are verifier errors (ungraded) rather than
scores.
