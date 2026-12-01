# pastel — Node.js port of sharkdp/pastel (Rust)

This repository is a from-scratch JavaScript (Node.js 22, ESM) port of
`pastel` 0.12.0. The reference command lives at `/opt/reference/bin/pastel`;
the original Rust sources are at `/opt/original/src` (a copy of the Rust code
was removed from this repository as part of the migration).

## Layout

- `bin/pastel.js` — the command's entry point (`#!/usr/bin/env node`).
- `src/*.js` — the library, the port of the Rust `src/*.rs` and its
  `lib.rs`: `index.js` (the library root), `color.js` (`Color`, the color
  spaces, `ColorScale`, `ColorSpace`), `helper.js` (interpolation,
  `mod_positive`, `MaxPrecision`), `named.js` (the color-name table),
  `numbers.js` (Rust float parsing and formatting), `parser.js` (the
  color-string grammar), `random.js`, `types.js` (`Hue`), `ansi.js` (styles,
  brushes and color modes), `delta-e.js` (CIE76/CIEDE2000), `distinct.js`
  (the distinct-color optimizer).
- `src/cli/*.js` — the command, the port of `src/cli/*.rs` (with `main.rs` as
  `bin/pastel.js`): `cli.js` (the command definitions), `clap.js` (a port of
  the clap 4.5 command-line library: parsing, help rendering, error
  messages), `colorpicker.js`, `colorspace.js` (the mixing spaces),
  `config.js`, `error.js`, `hdcanvas.js`, `output.js`, `utility.js`, and
  `commands/*.js` — one module per subcommand, like the original's
  `src/cli/commands/`.
- `tests/*.test.js` — `node --test` port of the Rust unit tests plus
  integration tests. `npm test` runs them offline; there are no dependencies.

## Verification state

Differential suites in `/tmp` (`harness.mjs` + `diffrun*.mjs`, `diffhelp*.mjs`,
`finalgrade.mjs`): ~30,000 comparisons, all matching except the explicitly
ungraded random-output commands (`random -n`, `distinct`, `pick`, `sort-by
random`, `list --sort random`). The harnesses run the port through a symlink
named `pastel` so usage lines match. `npm test` (88 tests) runs offline.

## Hard-won behavioural details (verified against the reference)

- **`jaro` (used for "did you mean" suggestions)** counts transpositions the
  standard way: the matched characters of both strings are compared in order
  and *half of the differing positions, with integer division*, are the
  transpositions. This differs from the counting in the `strsim` crate
  (backwards jumps), which the reference does **not** use. Suggestions are
  filtered with `score > 0.7` and ordered by increasing confidence; callers
  take the best one with `pop()`. Verified with 151 reference observations.
- **The program name in usage lines** is the file name of the executable
  (`argv[0]` for the original, `process.argv[1]` for the Node port, which the
  shebang passes the invoked path, including through a symlink): a symlink
  named `foo` prints `Usage: foo mix …`. `--version` stays `pastel 0.12.0`.
- **`wrapText`** (the `--help` wrapping): the trailing whitespace of the last
  word of a wrapped line counts towards the line width; when it does not fit,
  it moves to a line of its own, which renders as an empty line (visible for
  `COLUMNS=0..13 pastel colorblind --help`).
- **`--` (the end-of-options marker)** does not resolve or drop an argument
  that is still waiting for its value: the value is validated when the
  pending argument is resolved by the next argument or at the end of the
  arguments. `list -s , -- red` therefore reports the unexpected `red`
  before the invalid `-s` value.
- **Smart usage lines in errors** list the arguments that were given: options
  in command-line order as `--long <value-name>`, and the positional
  arguments of the command with the given or required ones in angle brackets
  (`<color>`) and the others in their normal form (`[text]...`); `[OPTIONS]`
  is dropped. An argument counts as given only once its value has been
  consumed: an option that is still waiting for its value does not appear
  (`mix red blue -f --1` shows `Usage: pastel mix <color> <color>...`), and
  for the `--flag=value` ("no more were expected") error the still-pending
  argument is excluded as well. Nothing given reverts to the full usage.
- **`interpolate`** is `a + f * (b - a)` (not `a * (1 - f) + b * f`), which
  matters at the .5 rounding boundary.
- **`interpolateAngle`** (hues) tries the three candidate paths
  `(a, b)`, `(a, b + 360)` and `(a + 360, b)`, picks the smallest
  `|x - y|`, interpolates and folds the result with `modPositive(_, 360)`.
- **Number parsing** (`src/numbers.js`) mirrors Rust's `f64::from_str`
  (what `Number()` accepts is not always what Rust accepts).
- Gray hues: LCh uses a chroma threshold of 0.1, OkLCh 0.0003, HSL/HSV a
  saturation threshold of 0.0001; `Lab` uses `t.powi(3)` where `OkLab` uses
  the cube root chain.
- Not graded: `random`, `distinct`, `pick`, `colorcheck` beyond help/argument
  errors, `sort-by random` beyond empty inputs, and anything needing a tty.
