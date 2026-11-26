# Repository notes

`awesome-artificial-intelligence` is a curated Markdown list. `README.md` is the
list itself and `archive/README.md` keeps the historical version; both are
content, not code.

## Tooling

The quality tooling is a Rust 2021 Cargo package at the repository root:

- library target `validate_readme` (`src/lib.rs`) with the validation logic;
- binary target `validate_readme` (`src/bin/validate_readme.rs`) for the CLI;
- integration test `tests/test_validate_readme.rs`.

`regex` is the only dependency. Build and test with `cargo build` and
`cargo test`; the crate cache is local, so pass `--offline` when the network is
unavailable.

### Module map

- `src/structure.rs` - entry parsing, categories, duplicates (`validate_text`);
- `src/url.rs` - `urllib.parse`-compatible URL splitting and `normalize_url`;
- `src/links.rs` - severities, classification, `check_link`, `check_links`;
- `src/http.rs` - minimal HTTP/1.1 client used by the link checks;
- `src/churn.rs` - weekly churn limits between two README revisions.

### Behaviour worth remembering

- The validator is a port of a Python script, so a few CPython details are
  reproduced on purpose: `urlsplit`/`urlunsplit` component handling, the
  `Port could not be cast to integer value as '<port>'` message, the line
  boundaries of `str.splitlines`, insertion-ordered empty-category reporting and
  sorted link-check results.
- Link checks send `HEAD` first and retry with `GET` only on 405 and 501.
- `src/http.rs` speaks plain HTTP/1.1 only; `https://` links therefore end as
  `unreachable link` errors unless TLS support is added.
- `README.md` must validate without errors; `archive/README.md` is expected to
  report its four empty categories.
