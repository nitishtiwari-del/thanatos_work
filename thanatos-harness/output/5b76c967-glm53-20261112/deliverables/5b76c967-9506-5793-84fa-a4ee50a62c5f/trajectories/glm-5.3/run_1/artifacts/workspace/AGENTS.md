# vivid (Node.js port)

vivid 0.11.1 generates `LS_COLORS` from a YAML filetype database and colour
themes. The original Rust implementation was ported to Node.js 24 (ES modules,
no dependencies); the Rust stack is gone.

## Running and checks

- Program: `node bin/vivid.js [OPTIONS] <COMMAND>` (bundled assets: `config/filetypes.yml`,
  `themes/`, found relative to the program).
- Tests: `npm test` (`node --test`, 11 tests under `test/`).
- Gates: `npm run lint` (syntax, unused bindings, undeclared identifiers over
  `bin/`, `src/`, `test/`, `scripts/`), `npm run format` (CR, tab, trailing
  space, >120 columns, exactly one final newline over `.js`, `.mjs`, `.json`
  and `package.json`). Both must stay green.

## Behaviour notes (parity with the original)

- clap 4.6.6: help wrapping follows `TAB_WIDTH = 2` (`TAB = "  "`) and
  `SHORT_SIZE = 4`; `next_line_help` fires when `term_w >= longest + 4`,
  `(longest + 4)/term_w > 0.40` and the help is longer than `term_w - (longest + 4)`.
  `COLUMNS` parsing is Rust's `usize::from_str` (optional `+`, digits only,
  `usize::MAX` rejected), capped by `max_term_width(100)`.
- Suggestions use `strsim::jaro` (NOT jaro_winkler) with threshold > 0.7;
  `did_you_mean` sorts ascending by confidence (`.pop()` takes the best), and
  invalid-value errors carry a `tip: a similar value exists` line.
- Env vars: `VIVID_DATABASE`/`VIVID_THEME` follow `env::var` (invalid UTF-8
  means unset); `HOME`/`XDG_CONFIG_HOME` follow `var_os` (raw bytes), so paths
  are byte paths (`Buffer`) throughout (`src/env.js`, `src/paths.js`).
- yaml-rust 0.4.5: `flow_level` is a `u8` ("recursion limit exceeded" at 256
  nested flow levels); plain scalars fold tabs/quotes mid-token; errors are
  `<info> at line L column C` (1-based).
- Crash paths became errors: `UnknownFontStyle`, `UnexpectedYamlType` (marked
  fatal so `preview` still fails on them). `preview` renders a missing style
  as an empty style (ESC[m) and swallows non-fatal errors as "0"; `generate`
  fails on the first error in database order.
- rust_embed lookups are exact-name (a theme name only matches an embedded
  file with that exact relative name).
