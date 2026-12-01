# Migrate pastel from Rust to JavaScript

## Goal

`/workspace` is `sharkdp/pastel` at `5e9f9c01fe167f59ecc0888975c7ddc095816ca2` (version 0.12.0), a Rust command-line tool that generates, analyses, converts and manipulates colours: many colour-string notations, conversions between colour spaces, ANSI output, colour names, mixing, gradients, sorting and painting, with its library in `src/`, its command in `src/cli/` and its tests in `tests/`. Rewrite it as a Node.js 22 project at the repository root, using ES modules and only the standard library: a root `package.json` named `pastel` with a `bin` entry `pastel` pointing at an executable `bin/pastel.js`, which starts with `#!/usr/bin/env node`, plus library modules, so that nobody running the `pastel` command can tell it from the reference command.

## The pastel command

The protocol is the original's own command line: every subcommand and option comes from the reference command's `--help` and from `src/cli/cli.rs`. The reference command `/opt/reference/bin/pastel` is the original binary built at that commit. The starting code is also kept at `/opt/original`, so probe the reference as much as you need.

A run is one invocation with its arguments, optional environment variables (`COLUMNS` and the colour-related variables that the original and its libraries read) and bytes on standard input; the standard streams are pipes, never terminals. Each run invokes `pastel` through a symlink named `pastel` that points at the `bin` entry, as an unprivileged user, in a fresh working directory, with `LANG=C`, `TZ=UTC`, a `PATH` that finds `node` and the run's own variables. Nothing else is inherited.

## Behaviour contract

The reference command is the specification. For every invocation, the JavaScript command must write the same bytes on stdout and on stderr and exit with the same status as the reference, including help, usage, errors and output formatting. The behaviour of the original at the base commit, including its pre-existing defects, is part of the contract, and so is everything the original gets implicitly from its language runtime and its libraries.

Not graded: `random`, `distinct`, `pick` and `colorcheck` beyond their help, their argument and colour errors and runs that generate no colours; `sort-by random` and `list -s random` beyond inputs that leave nothing to shuffle; anything that needs a terminal, such as the interactive colour panels or the terminal's size; arguments that are not valid UTF-8; and speed.

## Scope

The whole repository: the library, the command, the tests, the CI workflow and the documentation. Port the Rust tests to `node --test` tests that `npm test` runs offline, covering the library and the command. Update `README.md` and the workflow under `.github/workflows` for the Node project (a workflow that tests with npm), and delete the Rust and its tooling: `Cargo.toml`, `Cargo.lock`, `build.rs`, `src/**/*.rs`, `tests/*.rs` and `benches/`. Keep `LICENSE-MIT` and `LICENSE-APACHE` unchanged and keep `CHANGELOG.md` and `doc/`.

## Constraints

- Node.js 22.20.0 with npm, `python3` and `git` are installed. There is no network, no Rust toolchain and no crate source. Use only Node.js and its standard library: no npm dependencies, no WebAssembly and no native addons.
- Compute every answer in JavaScript. Never run, embed, wrap or call the reference command, any Rust program or a recording of its output, and do not special-case particular inputs.
- The project must run from a clean copy of the repository without `node_modules`, `.npmrc` or any install or build step.
- Keep the licence and copyright header of the original (`MIT OR Apache-2.0`, David Peter and contributors) on the JavaScript code ported from it, and keep the notice of any third-party code you port.
- Write idiomatic modern JavaScript with JSDoc comments that follows the original's structure where it helps: the library, command-line parsing, the subcommands, and number formatting and parsing as their own modules, with shared helpers written once and reused.
- Raise errors as typed exceptions up to the command's entry, never as process exits deep in the code, and do not swallow an error silently unless the original deliberately ignores it. Leave no debugging output, TODOs or commented-out code.

Read the original code, the reference command and this instruction before large changes. Run the tests and compare the command with the reference while you work and again after your last significant change, and fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchain, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once, taking the notes you need as you go rather than reopening it, and write each file of the port once, in full, after you have planned its contents, instead of rewriting it in many small edits. Compare with the reference through scripts that print only the differences, not the full outputs, and keep test commands quiet.

## Scoring

Independent immutable fixtures grade 14 equally weighted behaviour groups of at least 150 runs of the `pastel` command each; every run in a group must match the reference. In this order, with the runs of each, the groups cover hexadecimal colour strings in every accepted form (388), RGB, hex and CMYK output formats (465), HSL and HSV output formats (399), functional colour notations such as `rgb()`, `hsl()` and `lab()` (1474), colour names and the edges of the colour-string grammar (942), Lab, LCh, OkLab and OkLCh output formats (1471), rounding and non-finite values in RGB, hex, CMYK, HSL and HSV output (670), ANSI output and the `paint` command in every colour mode (1513), the colour modifiers such as `lighten`, `rotate`, `set` and `colorblind` (1252), `mix` and `gradient` in every colour space (1528), naming a colour, luminance and brightness, `sort-by` and `list` (1235), number arguments, standard input and pastel's own error messages (1800), help and version output for every subcommand (2370), and the errors the command-line library reports (1513).

Every group except the first three also contains one shared set of 511 runs on what the original gets from its language runtime and its command-line library, across all subcommands. Those runs are included in the counts above, and one failing run in that set fails all 11 of those groups. The fixtures hold 11910 unique runs. The behaviour score is passed groups / 14. An LLM judge also reviews your final code and your work process against 20 instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no `package.json` at the repository root, no JavaScript source, no `pastel` `bin` entry that exists, or a command that hands the work to Rust (`cargo`, `rustc`, the reference command or a native program in the delivery). Infrastructure failures are verifier errors, not scores.
