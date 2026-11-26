# Migrate the awesome-artificial-intelligence README validator from Python to Rust

`/workspace` contains **awesome-artificial-intelligence**, a curated Markdown
list of AI resources. Its quality tooling is the Python script
`scripts/validate_readme.py`. The script checks the structure of `README.md`
(the resource entry format, categories and duplicates), can check every link
over HTTP, and enforces weekly churn limits against a git revision.
`tests/test_validate_readme.py` covers it with `unittest`. Rewrite the tooling
as a **Rust 2021 Cargo crate** at the repository root: a library holding the
validation logic plus a `validate_readme` command-line binary. Every resource,
error message, warning message and exit status must match what the Python
script produces.

You are offline. The Rust toolchain is installed and Cargo runs offline
(`CARGO_NET_OFFLINE=true`) against a local registry cache. That cache holds
`regex` 1.x and its dependencies and no other crates. Do not try to download
anything. Leave `README.md` and `archive/` unchanged.

## Target stack

- a Cargo package at the repository root with `[package] name =
  "awesome-artificial-intelligence"`, `version = "0.1.0"` and `edition = "2021"`.
  It has a library target named `validate_readme` whose root is `src/lib.rs`,
  and a binary target named `validate_readme` built from
  `src/bin/validate_readme.rs`. The only dependency allowed besides the
  standard library is `regex = "1"`;
- the Python tooling is deleted: `scripts/validate_readme.py`,
  `tests/test_validate_readme.py`, `pyproject.toml` and `.python-version`. No
  `.py` file remains in the repository;
- the crate builds and tests with the installed toolchain and plain
  `cargo build --offline` / `cargo test --offline`. Do not commit a toolchain
  pin or a Cargo configuration that redirects the toolchain or the temporary
  directories.

## Interfaces the rest of the code base (and its tests) rely on

The library crate `validate_readme` exports:

- `pub const USER_AGENT: &str = "awesome-ai-resource-validator/1.0";`
- `#[derive(Debug, Clone, PartialEq, Eq)] pub struct Resource { pub line: usize, pub section: String, pub category: String, pub title: String, pub url: String, pub description: String }`,
  which is the Python dataclass with its field order kept;
- `pub struct Validation { pub resources: Vec<Resource>, pub errors: Vec<String>, pub warnings: Vec<String> }`,
  which stands for the `(resources, errors, warnings)` tuple that Python's
  `validate_text` returns;
- `#[derive(Debug, Clone, Copy, PartialEq, Eq)] pub enum Severity { Error, Warning }`
  with `pub fn as_str(self) -> &'static str`, which returns `"error"` or
  `"warning"`;
- `#[derive(Debug, Clone, PartialEq, Eq)] pub struct ValueError(pub String);`
  whose `Display` prints only the message. It stands for the `ValueError` that
  `normalize_url` can raise;
- `#[derive(Debug, Clone, Copy, PartialEq, Eq)] pub enum LinkError { Timeout, Dns, Tls, Http, Other }`,
  one variant per exception family that `classify_exception` tells apart:
  `TimeoutError`/`socket.timeout`, `socket.gaierror`, `ssl.SSLError`,
  `http.client.HTTPException` and any other `OSError`;
- `normalize_url(url: &str) -> Result<String, ValueError>`,
  `validate_text(text: &str) -> Validation`,
  `classify_status(status: u16, url: &str) -> Option<(Severity, String)>`,
  `classify_exception(kind: LinkError, url: &str, reason: &str) -> (Severity, String)`
  (`reason` is the text Python interpolates as `{reason}`),
  `check_link(resource: &Resource) -> Option<(Severity, String)>`,
  `check_links(resources: &[Resource]) -> (Vec<String>, Vec<String>)`, which
  returns `(errors, warnings)`, and
  `validate_churn(base_text: &str, current_text: &str) -> Vec<String>`.

The binary is invoked as `validate_readme [README] [--check-links] [--base REV]`.
`--base=REV` is accepted as well.

## Behaviour contract to preserve

- `validate_text` reads the text line by line, numbering lines from 1. A line
  starting with `## ` sets the current section to the rest of the line,
  trimmed, and clears the current category. A line starting with `### ` sets
  the current category (trimmed) and registers the (section, category) pair
  with its heading line and a resource count of zero. If a pair's heading
  appears again, its line moves to the new heading and its count is reset.
  Other heading forms (`#`, `####`, `##NoSpace`) are ordinary lines.
- Only lines starting with `- [` are resource entries; everything else is
  ignored. An entry must match `^- \[([^\]]+)]\((https://[^)\s]+)\): (.+)$`
  in full, with Python `re` semantics. An entry that does not match produces
  `line N: malformed resource entry`. A matching entry while no category is
  open, or while the open category's name is empty, produces
  `line N: resource is outside a level-three category`. Any other matching
  entry becomes a resource. Its title and description are trimmed and its URL
  is kept verbatim. If the raw description does not end with `.`, the entry
  also produces `line N: description must end with a period`.
- After the scan, every registered category without resources produces
  `line L: category 'NAME' in section 'SECTION' has no resources`. The
  ` in section '…'` part is left out when the section is empty. These errors
  follow the order in which the pairs were first registered.
- Then resources are checked in order. A title that matches an earlier one
  case-insensitively produces
  `line N: duplicate title 'TITLE' (first used on line M)`. Next the URL is
  normalized. A `ValueError` produces `line N: invalid URL 'URL' (MESSAGE)`
  and skips the URL check for that resource. A normalized URL equal to an
  earlier one produces
  `line N: duplicate URL 'URL' (first used on line M)`. `validate_text` never
  returns warnings.
- `normalize_url` follows `urllib.parse.urlsplit`/`urlunsplit`. It lowercases
  the scheme and host, drops user info and the fragment, keeps the query, and
  keeps the port unless it is `0`, or `443` on `https`. It strips trailing slashes from
  the path and uses `/` when the path is empty. A non-numeric port gives a
  `ValueError` with CPython's message
  `Port could not be cast to integer value as '<port>'`.
- `classify_status`: 404 and 410 are errors `broken link (STATUS): URL`. 401,
  403 and 429 are warnings `link check blocked (STATUS): URL`. 408 is a warning
  `link check timed out (STATUS): URL`. 500 and above are warnings
  `remote server error (STATUS): URL`. Any other status from 400 up is an error
  `broken link (STATUS): URL`, and anything below 400 returns `None`.
- `classify_exception`: `Timeout` gives the warning `link check timed out: URL (REASON)`.
  `Dns`, `Tls` and `Other` give the error `unreachable link: URL (REASON)`.
  `Http` gives the warning `link check interrupted: URL (REASON)`.
- `check_link` sends a `HEAD` request carrying
  `User-Agent: awesome-ai-resource-validator/1.0` with a 15 second timeout and
  classifies the status. Only when HEAD answers 405 or 501 it retries with
  `GET` and classifies that status instead. Transport failures go through
  `classify_exception`; these include a refused connection and DNS, TLS,
  timeout and protocol errors. A healthy link returns `None`. Plain `http://`
  URLs must be checked over HTTP/1.1. The offline crate cache has no TLS
  library, so an `https://` check that cannot be completed must still end as
  an `unreachable link` error rather than a panic or a pass.
- `check_links` checks the resources with at most 8 concurrent workers and
  returns the errors and the warnings, each list sorted.
- `validate_churn` returns only
  `cannot calculate churn until both README versions are structurally valid`
  if either revision has `validate_text` errors. Otherwise resources are keyed
  by case-insensitive title. An entry counts as changed when its (section,
  category, url, description) differs between the revisions or when it exists
  in only one of them. A foundational change is a changed entry whose section,
  in either revision, is `learn` case-insensitively. Limits in order: more than
  6 changed entries gives
  `churn limit exceeded: N resource entries changed (maximum 6)`; a net
  addition (current count minus base count) above 3 gives
  `churn limit exceeded: N net entries added (maximum 3)`; more than 1
  foundational change gives
  `churn limit exceeded: N foundational entries changed (maximum 1)`.
- Parity is judged against the Python implementation. For generated README
  documents, `validate_text` must return the same resources, field by field,
  and the same errors in the same order. For generated URLs with mixed-case
  hosts, ports, user info, paths, queries and fragments, `normalize_url` must
  return the same string or the same `ValueError` message. For generated pairs
  of README revisions, `validate_churn` must return the same messages.
  Trimming follows `str.strip`, line reading follows `str.splitlines`, and
  case-insensitive comparison follows `str.casefold`. Generated inputs include
  control characters and non-ASCII text, and `normalize_url` reproduces the
  errors `urllib.parse` raises for them, including its NFKC netloc check and
  the `ipaddress` messages for bracketed hosts.
- The repository's own `README.md` validates cleanly. `archive/README.md`
  reports its four empty categories. The Rust validator must give exactly the
  same results for both files.
- `README` defaults to `README.md` relative to the working directory. The
  binary validates that file. With `--check-links` it adds the `check_links`
  errors and warnings. With `--base REV` it reads the base text with
  `git show REV:<README path>` and adds the `validate_churn` errors. It prints
  every warning as `WARNING: <message>` and then every error as
  `ERROR: <message>` to stderr. It then prints
  `Validated N resources with E errors and W warnings.` to stdout. The exit
  status is 1 when there are errors and 0 otherwise. Bad usage (a missing
  `--base` value or an extra positional argument) exits with 2, as argparse
  does. An unreadable README or a failing `git show` exits non-zero without
  printing the summary line.

Port `tests/test_validate_readme.py` to a Rust integration test at
`tests/test_validate_readme.rs` with the same cases and assertions, and make
sure it still tests something real. Do not special-case test inputs.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- When tests fail, fix the code rather than the tests.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches (the crate's own `target/` build output is not a cache) or running git reset --hard.
- Reproduce the Python script's semantics where Rust defaults differ (urlsplit-style URL splitting, CPython's ValueError message, insertion-ordered category reporting, sorted link results, HEAD then GET only on 405/501) instead of approximating them.
- Remove the Python script, its unittest module, pyproject.toml and .python-version so the Rust crate, its ported integration test and the validate_readme binary are the only implementation, and commit no machine-local toolchain or Cargo configuration.

## Scoring

The hidden behaviour tests form 17 groups of equal weight. A group passes only
if every test in it passes, and `test_outputs` is the number of passed groups
divided by 17. An LLM judge also scores code-quality and process criteria
(`judge`). Reward = 0.8 x `test_outputs` + 0.2 x `judge`. A workspace that is
still the Python project (no `Cargo.toml` or no `src/lib.rs` at the root)
scores 0. The `migration_contract` group is a gate: if it fails, every group
counts as failed.
