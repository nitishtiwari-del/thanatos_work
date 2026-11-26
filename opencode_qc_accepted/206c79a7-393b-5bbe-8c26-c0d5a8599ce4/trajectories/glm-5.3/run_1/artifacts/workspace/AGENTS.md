# AGENTS.md

## Repository purpose

`awesome-artificial-intelligence` is a curated Markdown list of AI resources.
Its quality tooling is the Rust crate at the repository root, which validates
`README.md` (entry format, categories, duplicates), optionally checks every
link over HTTP, and enforces weekly churn limits against a git revision.

## Layout

- `Cargo.toml` — package `awesome-artificial-intelligence`, edition 2021, the
  only dependency is `regex = "1"` (works offline from the local registry
  cache; do not try to download anything).
- `src/lib.rs` — the public `validate_readme` library: `USER_AGENT`,
  `Resource`, `Validation`, `Severity`, `ValueError`, `LinkError`,
  `normalize_url`, `validate_text`, `classify_status`, `classify_exception`,
  `check_link`, `check_links`, `validate_churn`.
- `src/py_text.rs` — Python string semantics (`casefold`, `lower` with the
  final-sigma rule, `strip`, `splitlines`, `repr`, `int` parsing).
- `src/url_parse.rs` — `urllib.parse` semantics (`urlsplit`, `urlunsplit`,
  `urljoin`, netloc and bracketed-host validation with CPython's messages).
- `src/http_client.rs` — a std-only HTTP/1.1 client mirroring
  `urllib.request`/`http.client` for link checks: HEAD then GET on 405/501,
  redirects with `urljoin`, the same `ValueError`/exception texts, and the
  `FTPHandler` connect/greeting/login exchange for `ftp://` links. There is no
  TLS stack in the offline cache, so `https://` requests are reported as
  `unreachable link` errors instead of panicking.
- `src/unicode_tables.rs` — generated character tables. Regenerate with the
  CPython build in use and keep the generator's comments in sync.
- `src/bin/validate_readme.rs` — the CLI, a faithful argparse port
  (abbreviations such as `--chec`, short-flag clusters like `-hh`, the `--`
  separator, negative numbers, `Path`/`as_posix` normalisation).
- `tests/test_validate_readme.rs` — the integration tests mirroring the old
  unittest module.

## Behaviour contract

The crate is a byte-for-byte port of the deleted Python script
`scripts/validate_readme.py`; error and warning texts, ordering
(insertion-ordered category reporting, sorted link results), exit statuses and
the summary line must not drift. `README.md` validates cleanly;
`archive/README.md` reports four empty categories. Leave `README.md` and
`archive/` unchanged.

## Verification habits

- `cargo build --offline` and `cargo test --offline` must stay warning-free.
- The port was verified with differential tests against the reference Python
  implementation (URL normalisation, generated README documents, churn pairs,
  `urljoin`, text primitives and live link checks). When changing
  `py_text.rs`, `url_parse.rs` or `lib.rs`, re-run those comparisons rather
  than trusting the unit tests alone.
- Python's `\s` in the resource-entry regex covers U+001C-U+001F and
  U+00A0/U+1680/U+2000-U+200A/U+2028/U+2029/U+202F/U+205F/U+3000, which the
  Rust `regex` crate omits; the class is spelled out in `RESOURCE_ENTRY`.
