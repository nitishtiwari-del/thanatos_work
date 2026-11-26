# Migrate picomatch from JavaScript to Rust

## Goal

`/workspace` is `micromatch/picomatch` at `9fab7bf61913ea334c4203ed321c426cfde44a42` (version 4.0.7 and later fixes), a JavaScript glob matcher: wildcards, globstars, braces and ranges, POSIX brackets, extglobs, negation, Windows paths, regular expression features passed through patterns, `scan`, `parse`, and the options that shape them, in `lib/` with `index.js` and `posix.js`, and with its tests in `test/`. Rewrite it as one Rust crate at the repository root, a `Cargo.toml` for package `picomatch` (edition 2021) with a library and a binary named `picomatch`, so that nobody running the `picomatch` command can tell it from the reference command.

## The picomatch command

The command takes no arguments and answers JSON-lines requests: it reads standard input as UTF-8, treats every non-empty line as one request, and writes one JSON response line per request, in order. Requests run the library's operations `isMatch`, `match` (a matcher called with `returnObject`), `test`, `matchBase`, `scan`, `parse` and `toRegex`, and carry the library's options. A request that fails gets an error response with the `name` and `message` of the error that was thrown.

The reference command `/opt/reference/bin/picomatch` is the library at the base commit behind that front end. Its source, `/opt/reference/cli.js`, defines every request member, option mapping, response shape, error, usage text and exit status; read it first. The library it runs is in `/opt/reference/picomatch`, and Node.js 22 is at `/opt/node/bin/node`. The starting code is also kept at `/opt/original`, so probe the reference as much as you need.

## Behaviour contract

The reference command is the specification. For every request, the Rust command must write the same bytes on stdout and on stderr and exit with the same status as the reference: the same match results, match outputs, captures and their indices, callback events, scan states and tokens, parse tokens and counters, and for invalid requests and options the same error name and message after the same earlier responses. The text of the generated regular expression is not part of the contract and no response exposes it; what it matches and captures is. The behaviour of the library at the base commit, including its pre-existing defects, and of the JavaScript runtime under it is part of the contract, in particular:

- strings are JavaScript strings: UTF-16 code units (`?`, `[^/]`, lengths and indices count code units, and lone surrogates survive), and the library's own string handling (`trim`, `sort`, `toLowerCase`, `split`) behaves as in JavaScript;
- patterns compile to regular expressions that JavaScript's `RegExp` runs without the `u` or `v` flag, so every feature of that dialect a pattern can carry behaves as in Node.js 22: the Annex B syntax, what `new RegExp` rejects (the library then falls back to an expression that never matches), lookahead and lookbehind, backreferences, named groups, how captures reset and how empty loop iterations end, line terminators, and case folding for `nocase` and the `i` flag;
- the `flags` option is handed to `RegExp` as it is, with the `lastIndex` behaviour of the `g` and `y` flags across the inputs of one matcher;
- options keep their JavaScript values: the library tests some with `=== true` and others for truthiness, and any JSON value may be given;
- responses are serialised exactly as `JSON.stringify` writes them, and request lines are parsed as `JSON.parse` parses them, with Node.js 22's `SyntaxError` messages for lines that are not JSON;
- errors the library throws keep their names and messages.

Not graded: speed, requests on which the original does not finish within seconds, the `u` and `v` flags, patterns that are objects rather than strings or arrays of strings, and arrays nested inside the `parse` operation's `pattern`.

## Scope

The whole repository: the library, the command, the tests, the CI workflow and the documentation. Port the library's tests to Rust tests that `cargo test` runs offline, covering matching, `scan`, `parse` and the command. Update `README.md` and the workflow under `.github/workflows` for the Rust crate (a workflow that builds, tests, formats and lints with cargo), and delete the JavaScript and its tooling: `index.js`, `posix.js`, `lib/`, `test/`, `bench/`, `examples/`, `package.json`, `.eslintrc.json`, `.npmrc`, `.verb.md` and `renovate.json`. Keep `LICENSE` unchanged and keep `CHANGELOG.md`.

## Constraints

- Rust 1.96 with rustfmt and clippy is installed. There is no network. Cargo is configured with a vendored source that holds `fancy-regex`, `serde`, `serde_json` and `clap`, with their dependencies; these are the only crates you may add, and you need none of them. Do not add or write a wrapper around any other glob or matching crate (`glob`, `globset`, `wildmatch` and the like), and write the matcher yourself.
- Compute every answer in Rust. Never run, embed, wrap or call Node.js, the JavaScript library, the reference command or a recording of its output, and do not special-case particular inputs.
- The crate must build with `cargo build --release --offline` from a clean copy of the repository that has no `build.rs`, `.cargo` directory, `config.toml` or toolchain file.
- Keep the licence and copyright header of the original (`MIT`, Jon Schlinkert) on the Rust code ported from it.
- Write idiomatic, `rustfmt`-formatted Rust that follows the original's structure where it helps (scanner, parser, matcher and their constants and utilities as their own modules): errors as `Result` values, no `unsafe`, no panics on any input, and no debugging output, TODOs or commented-out code.

Read the original code, the reference command and this instruction before large changes. Build and run the tests and compare the command with the reference while you work and again after your last significant change, and fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchains, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once, taking the notes you need as you go rather than reopening it, and write each file of the port once, in full, after you have planned its contents, instead of rewriting it in many small edits. Compare with the reference through scripts that print only the differences, not the full outputs, and keep build and test commands quiet.

## Scoring

Independent immutable fixtures grade 18 equally weighted behaviour groups of at least 150 runs of the `picomatch` command each; every run in a group must match the reference. The groups cover wildcards, globstars, dotfiles, braces, brace ranges, brackets, extglobs, negation, Windows paths, options, regular expression features, captures, callbacks, `scan`, `scan` tokens, `parse`, repeated extglobs, and errors with the protocol. Every group except the first three (wildcards, globstars, dotfiles) also contains one shared set of runs on JavaScript runtime semantics across all operations: UTF-16 code units in wildcards, classes and positions; case folding; line terminators; patterns `RegExp` rejects or reads in an Annex B way; backtracking semantics of captures, loops, backreferences and lookbehind; the truthiness of option values; `lastIndex` across inputs; JSON syntax errors and number printing; and sort order, white space and NUL handling in the library's string code. In those groups, every other run also starts with two more requests of these kinds. The behaviour score is passed groups / 18. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no `Cargo.toml` at the repository root, no Rust source, a `picomatch` binary that does not build, or a command that hands the work to Node.js (the `node` command or the reference command). Infrastructure failures are verifier errors, not scores.
