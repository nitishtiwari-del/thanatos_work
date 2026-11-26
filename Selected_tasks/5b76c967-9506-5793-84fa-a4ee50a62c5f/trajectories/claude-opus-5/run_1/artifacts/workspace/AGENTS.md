# vivid (JavaScript port) — repository notes

`vivid` generates `LS_COLORS` from a filetype database (`config/filetypes.yml`) and a theme
(`themes/*.yml`). This repository is a port of the original Rust program (v0.11.1) to Node.js 24;
behaviour must stay byte-identical to the Rust build, so the ports of the third-party crates below
are deliberately literal.

## Layout

- `bin/vivid.js` — entry point, calls `src/main.js`.
- `src/main.js` — `run()` plus the single place where errors become output and an exit status.
- `src/errors.js` — every user-facing runtime error message (`Error: …`), with two kinds:
  `recoverable` (what the Rust code modelled as `VividError`, swallowed by `preview`) and `fatal`
  (what the Rust code reached by `panic!`, never swallowed).
- `src/yaml.js` — port of `yaml-rust` 0.4.5 (scanner, parser, loader, scalar typing, `ScanError`
  text). Shared by theme and database loading.
- `src/theme.js`, `src/filetypes.js`, `src/color.js`, `src/font-style.js` — ports of `src/*.rs`.
- `src/cli/` — port of the `clap` 4.6.6 subset the program uses: `command.js` (definition),
  `parser.js`, `help.js`, `error.js`, `usage.js`, `textwrap.js`, `similarity.js` (`strsim::jaro`).
- `src/os.js` — Rust-flavoured OS access: raw argv/env bytes, `Path::exists`, `PathBuf::push`,
  `io::Error` display text.
- `scripts/lint.mjs`, `scripts/format.mjs` — the CI gates (no dependencies).

## Behaviour notes worth remembering

- Paths and env values are handled as byte buffers; raw bytes come from `/proc/self/cmdline` and
  `/proc/self/environ` when available (Node decodes `process.argv`/`process.env` lossily).
  `env::var` ignores non-UTF-8 values; clap rejects non-UTF-8 option values.
- `clap`'s `write_help_err` ands `use_long` with `long_help_exists()`, which is false here, so
  `-h` and `--help` print the same compact help. Width = `min(COLUMNS or 100, 100)`.
- Help/version go to stdout with status 0; usage errors to stderr with status 2; runtime errors
  print `Error: …` to stderr with status 1.
- The database is loaded before any subcommand runs, so `themes` also reports database errors.
- Database order (document order) decides which duplicate/missing-style error wins and the order
  of `preview` entries inside a category; `generate` sorts by (byte length, bytes).
- The 8-bit conversion rule is spelled out in `src/color.js` (the `ansi_colours` crate is not
  available offline).
- `yaml-rust` quirks that the port keeps: a lone `\r` is a line break but does not advance the
  marker's line; a byte order mark stays in the first scalar; `<<` is an ordinary key (no merge
  keys); re-inserting a mapping key moves it to the end; themes use the **last** document of a
  file, the database the **first**.
- Style resolution: a `font-style` name that is unknown and a `foreground`, `background` or
  `font-style` of the wrong type are fatal (they were panics); a missing category and an unknown
  colour name are recoverable, so `preview` shows "0" for them.

## Checks

- `npm test` runs `node --test`; `npm run lint` and `npm run format` are the ported CI gates.
- The lint gate works on a token stream: it checks syntax with `node --check`, bindings that are
  never used and never exported, and identifiers that nothing in the file declares.  When touching
  it, try it against both clean files and planted faults, as `scripts/` is linted too.
