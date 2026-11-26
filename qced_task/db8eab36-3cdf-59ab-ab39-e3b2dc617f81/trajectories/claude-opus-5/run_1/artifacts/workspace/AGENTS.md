# Repository notes

This repository holds a Rust port of Python-Markdown 3.11.2. The Cargo package
at the root builds the `markdown` library and a `markdown` binary that behaves
exactly like `python -m markdown` did.

## Layout

| Path | Contents |
| ---- | -------- |
| `src/core.rs` | the `Md` parser: registries, `convert`, output format |
| `src/preprocessors.rs`, `src/blockparser.rs`, `src/blockprocessors.rs` | block level pipeline |
| `src/inlinepatterns.rs`, `src/inlinepatterns/delimiters.rs` | inline patterns, emphasis |
| `src/treeprocessors.rs`, `src/postprocessors.rs`, `src/serializers.rs` | tree pass and output |
| `src/htmlparser.rs`, `src/html.rs` | port of `html.parser` plus `HTMLExtractor` |
| `src/extensions/` | one module per bundled extension |
| `src/pyre.rs`, `src/pystr.rs` | Python `re` and `str` semantics |
| `src/etree.rs` | the element arena |
| `src/cli/` | `optparse` and `textwrap` emulation for the command line |
| `src/codecs.rs`, `src/json.rs`, `src/modules.rs` | `-e`, `-c` and `-x` support |
| `src/data/` | generated character data from the Python standard library |
| `tests/` | ported tests plus the original `.txt`/`.html` fixtures |

Each module names the Python module it mirrors in its doc comment, so the
Python source remains the reference for anything that looks arbitrary.

## Things that bite

* **`\<` and `\>`** are word boundary assertions in this regex dialect but
  ordinary characters in Python. `pyre::escape` therefore escapes exactly the
  characters `re.escape` escapes, and transcribed patterns must drop the
  backslash. Getting this wrong turns `\<\<` into a zero width match and the
  inline loop never terminates.
* **Anchored patterns** must be applied to a slice, not through `match_at`:
  `^` means the start of the subject, not the start of the search position.
  `htmlparser::blank_line_at` is the one place that matters.
* **`$` without `re.MULTILINE`** also matches before a trailing newline in
  Python. Use `pyre::EOS` instead of `$`.
* **`\w`, `\s`, `\b`** are defined over different code point sets than in
  Python. Use `pyre::W`, `pyre::S`, `pyre::B` and `pyre::NOT_B`.
* **Offsets are byte offsets** everywhere. Python-Markdown only ever uses an
  index to slice the same string again, so this is safe, but comparisons
  against character counts are not.
* **Quirks are deliberate.** `-n`/`--no_lazy_ol` does nothing because
  `Markdown.__init__` never reads the keyword; the program name in the help is
  `__main__.py`; `md_in_html` re-adds the text around a placeholder.

## Checking against the original

`/opt/original/bin/python -I -m markdown` is the reference implementation and
`/opt/original/src` an unmodified copy of the Python sources. Compare the two
programs on the same arguments, standard input and files; a Python traceback
means only the text before it and its last line are comparable.

## Commands

```bash
export CARGO_HOME=/opt/cargo-home   # vendored crates, offline
cargo build --release --offline
cargo test --release
cargo fmt --all --check
cargo clippy --all-targets -- --deny warnings
```
