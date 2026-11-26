# Notes for agents working on vivid

*vivid* is a JavaScript program for Node.js 24 with no dependencies, ported from the
original Rust implementation. It must behave exactly like that implementation did,
so the port follows the structure of the Rust code and of the crates it used.

## Layout

| Path | Contents |
| --- | --- |
| `bin/vivid.js` | entry point; the only place that writes output and sets the exit status |
| `src/main.js` | the program: lookup of the database and the theme, the three subcommands |
| `src/errors.js` | every user-facing runtime error message (`src/error.rs` of the original) |
| `src/filetypes.js`, `src/theme.js`, `src/font-style.js`, `src/color.js` | the parts of the original with the same names |
| `src/ansi256.js` | the 24-bit to 8-bit color conversion of the `ansi_colours` crate |
| `src/yaml/` | a port of yaml-rust 0.4.5: `scanner.js`, `parser.js`, `loader.js`, `yaml.js` |
| `src/yaml-file.js` | the one YAML reader used by both the database and the themes |
| `src/cli/` | a port of the parts of clap 4.6.6 the command uses: parsing, help, usage, errors |
| `scripts/` | the `lint` and `format` checks, which have no dependencies either |

## Things that are easy to get wrong

- Rust compares strings by bytes: sorting of `LS_COLORS` keys, of categories and of
  theme names goes through `Buffer.compare`, not through JavaScript string order.
- A repeated key in a YAML mapping keeps its value's new position at the *back* of the
  mapping, because `linked_hash_map` moves re-inserted entries (see `Hash` in
  `src/yaml/yaml.js`).
- The database is the *first* document of its file, a theme the *last* one.
- Errors that replace a crash of the original (`VividError` with `fatal`) abort
  `preview`; all other errors make `preview` fall back to the style `0`.
- Arguments and environment variables are read as bytes (`/proc/self/cmdline` and
  `/proc/self/environ`), because the original distinguishes them from text that is not
  valid UTF-8.
- clap renders help for the width of `COLUMNS`, capped at 100 columns, and uses the
  short layout everywhere because vivid defines no long help.

## Checks

`npm test`, `npm run lint` and `npm run format` must all pass; they need no network and
no installation.
