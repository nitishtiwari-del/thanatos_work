# eva, repository notes

eva is a calculator with a one shot command mode and a REPL. It was a Rust
crate until version 0.3.1 and is now a Node.js 22 program; the behaviour of the
Rust version is the specification, so changes have to keep it.

## Layout

- `bin/eva.js` — the program: argument parsing, command mode, start of the loop.
- `src/index.js` — the library: `evalExpr` plus everything the tests import.
- `src/lex.js` — tokens, the constant, function and operator tables, the lexer
  and the `help` text.
- `src/parse.js` — shunting yard and the evaluation of the postfix list.
- `src/number.js` — exact double formatting: `formatFixed` is Rust
  `format!("{:.*}")` (exact decimal value, ties to even), `displayF64` is Rust
  `format!("{}")` (shortest round trip, never an exponent).
- `src/fmt.js` — the printed result line, including the other bases and their
  odd comma placement.
- `src/cli.js` — a port of the clap 4.5 behaviour of the original command, with
  `src/suggest.js` holding `strsim::jaro`.
- `src/repl.js` — the loop, the data and cache directories, the history and the
  previous answer file; `src/direct.js` reads lines without editing,
  `src/editor.js` is the terminal line editor (`src/keys.js`,
  `src/highlight.js`, `src/complete.js`).
- `tools/lint.js`, `tools/format.js` — the gates that replace clippy and
  rustfmt, written with Node built-ins only (`tools/tokenize.js`).

## Rules that are easy to break

- No npm dependencies, no third party code: the program must run from a clean
  checkout. Node built-ins only, ES modules only.
- Evaluation keeps the quirks of the Rust original: ASCII spaces are removed
  but other white space is only trimmed, unary signs expand to
  `(±1) *` with precedence 10, `!` pushes a `1` operand, a dropped name can
  leave an empty token list, and so on.
- Errors carry a 1 based `position`, the code point of the input that was being
  read when the error was found, or one past the input when it was found after
  the whole input was read.
- Changes against the original (keep them): gradian support, the base one and
  factorial limits, one line in the answer file, the sorted help text and the
  error positions.

## Checks

`npm test` (`node --test`), `npm run lint`, `npm run format`. The unit tests of
the Rust crate live in `test/eval.test.js` under their Rust names; the other
files cover one area each (syntax, math, positions, format, cli, pipe,
history).
