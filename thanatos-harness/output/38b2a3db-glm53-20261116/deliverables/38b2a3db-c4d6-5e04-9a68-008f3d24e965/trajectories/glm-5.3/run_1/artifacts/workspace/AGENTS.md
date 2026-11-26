# Repository Notes

## Stack

Rust 2021 Cargo workspace (toolchain 1.88, `rust-version = "1.88"`), migrated from
the original Node/TypeScript `change-case` monorepo. There is no Node toolchain
left in the tree: no `package.json`, lockfiles, `tsconfig*.json`, or `*.ts`
sources may be reintroduced.

## Layout

One library crate per published npm package, plus the private `js-compat` shim:

- `packages/change-case` (lib `change_case`) — case functions, `Options`,
  `PascalCaseOptions`, `split`, `split_separate_numbers`, and the `keys` module.
- `packages/sponge-case` (lib `sponge_case`) — randomised casing.
- `packages/swap-case` (lib `swap_case`) — case inversion.
- `packages/title-case` (lib `title_case`) — English title case.
- `packages/js-compat` (lib `js_compat`, `publish = false`) — the shared `Locale`
  type, locale-aware case mapping (`icu_casemap`/`icu_locale_core`), and the
  JavaScript-shaped `trim` helper.

`Locale` is re-exported at the root of all four public crates, so always `pub use
js_compat::Locale;` there rather than a private `use`.

## Conventions

- Public functions take `&str` plus `Option<&Options>` and return `String`; the
  package names are `kebab-case`, the library and symbol names are `snake_case`.
- Optional knobs of the original packages map to `Option<T>`, except booleans
  (`separate_numbers`, `sentence_case`, `merge_ambiguous_characters`), which stay
  plain `bool` with a `Default` of `false`.
- Unit tests live in `#[cfg(test)] mod tests` inside `src/`. The `packages/*/tests/`
  directories belong to the external verification suite and must stay empty.
- Dependencies are pinned exactly in the root `[workspace.dependencies]`
  (`icu_casemap`, `icu_locale_core`, `rand`, `regex`, `serde_json` with the
  `preserve_order` feature) and the environment is offline, so the lockfile must
  be committed and no new dependency can be fetched.

## Behavioural notes

- `regex` crate repeated capture groups report the last iteration, exactly like
  JavaScript. This matters for `title_case` acronyms: for `U.N".` the acronym
  suffix group is `.` (not `".`), which is why sentence case restarts after that
  token. Do not "fix" this by accumulating the group.
- JavaScript `\d` is ASCII only; use `[0-9]` in the ported regexes, not `\d`.
- Errors use `Result` (`Locale::parse` returns `InvalidLocaleError`); panics are
  reserved for `.expect()` on programmer errors such as invalid regex literals.
- Two upstream spec fixtures were stale and never asserted by their own suite:
  the `pascalSnakeCase` value for `aNumber2in` (`ANumber_2_In` in the fixture,
  `A_Number_2_In` in reality) and the sentence-case expectation of
  `"The U.N.". a quote.` (which matches the real behaviour). The ports assert the
  behaviour of the code, not those stale values.
