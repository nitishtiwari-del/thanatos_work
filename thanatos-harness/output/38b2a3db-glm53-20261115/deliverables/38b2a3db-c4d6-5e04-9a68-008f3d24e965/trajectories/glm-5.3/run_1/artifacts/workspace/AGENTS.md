# AGENTS.md

Repository memory for agents working in this tree.

## Stack

Rust Cargo workspace (edition 2021, toolchain 1.88) rooted at `Cargo.toml`, one
library crate per published package of the original npm monorepo plus one
private helper:

| Crate | Library | Purpose |
| --- | --- | --- |
| `change-case` | `change_case` | Case functions, `Options`, `PascalCaseOptions`, `keys` module |
| `sponge-case` | `sponge_case` | Random capitalisation |
| `swap-case` | `swap_case` | Inverted capitalisation |
| `title-case` | `title_case` | English title case |
| `js-compat` | `js_compat` | Internal, `publish = false`: shared `Locale` and case conversion helpers |

Dependency versions live once in the root `[workspace.dependencies]` table and
are inherited by every crate with `<crate>.workspace = true`. `Cargo.lock` is
committed and must stay in sync: the verifier runs
`cargo test --locked --offline --no-fail-fast`.

The environment is offline (`CARGO_NET_OFFLINE=true`) and the crates.io cache
is prefilled, so never add a dependency that is not already pinned.

## Layout and tests

- Sources are `packages/<crate>/src/*.rs`; unit tests live in `#[cfg(test)]`
  modules inside those files. `packages/*/tests/` is owned by the external
  verifier suite and must be left empty.
- `change-case` splits its code into `src/lib.rs` (case functions and options)
  and `src/keys.rs` (JSON key renaming).

## Migration notes worth remembering

- Behaviour was ported from the TypeScript sources one to one, including the
  quirks: `\d` means `[0-9]` (not Unicode digits), the JS lookahead
  `/\p{Ll}(?=[\p{Lu}])/u` is expressed as the equivalent `[\p{Ll}][\p{Lu}]`
  class because the `regex` crate has no lookaheads, and the published spec
  table's `pascalSnakeCase` column for `"aNumber2in"` contradicts the
  implementation (which is why the original suite never asserted it).
- `Locale` has two variants, `Ignore` and `Tag(LanguageIdentifier)`. `Ignore`
  covers both the TypeScript `locale: false` and the default `undefined`,
  because a Rust program has no host locale; it maps to the root (`und`)
  locale of ICU case mapping. Invalid locale tags fall back to `Ignore`, like
  `toLocaleLowerCase` does.
- `Options::split` takes `Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>`, so a
  custom splitter wins over the default splitter and over
  `separate_numbers`, and empty words are joined as is.
- `Options` has a hand written `Debug` that prints a set splitter as
  `split: Some("<fn>")`.
