# truth.md - eva, Rust to JavaScript (Node.js)

## Provenance

The task migrates `oppiliappan/eva` (MIT) from base commit `41ae2455085c10978c5d93be4e6b139682396eb0` to dependency-free
Node.js 22 ES modules. The reference migration is `Zahgon/eva` at `7e196891b790a1952f58064853b7be5b10637e1a`
(`metadata.reference_commit`), completed in `solution/fix.patch`, which is the whole diff from the base commit to the
gold tree and is applied with `git apply --binary`. `LICENSE` stays byte-identical. This file is private: nothing in
it reaches the agent.

## Scope boundary

- Graded on the whole terminal output: only the 436 display sessions of `preserved`; other terminal sessions compare
  the history file and the exit code. Lines holding `help` or an inverse trigonometric function are not in the display corpora (the
  original's colouring and help order depend on a hash table), as instruction section 4.2 states.
- Results where Node.js 22's `Math` functions and the original's C library return different doubles are not graded
  (instruction section 2 rule 4); the corpora hold none.
- Not graded: Ctrl-Z, keys the instruction does not list, a failed answer-file write after an evaluation (unreachable
  once the start-up write succeeded), building the Nix flake and running the workflows (their structure is read as
  YAML, the lint and format scripts are executed).

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `package.json`: ES module, `bin`, no dependencies, `test`, `lint`, `format` scripts, crate metadata with the five keywords and three categories | patch rewrites `package.json` | `preserved` |
| D2 | `bin/eva.js`, `src/main.js`: command mode and exits | patch adds both | `preserved` |
| D3 | `src/cli.js`: the original's argument parser, errors, usage lines and suggestions | patch adds it | `preserved` |
| D4 | `src/index.js`, `src/lex.js`, `src/parse.js`, `src/error.js`, `src/fmt.js`, `src/float.js`: evaluator, formatting, positions, library API (`Operator`, `Function`, `Relation`) | patch adds them | `preserved` |
| D5 | `src/repl.js`, `src/dirs.js`, `src/ioerror.js`: REPL, files, history, I/O error texts | patch adds them | `preserved` |
| D6 | `src/editor.js`, `src/highlight.js`: line editor, completion, hints, highlighting and the screen renderer | patch adds them | `preserved` |
| D7 | `test/`: the original tests under their names and the seven per-area files | patch adds it | `preserved`, the seven `suite_*` groups |
| D8 | `scripts/lint.mjs`, `scripts/format.mjs`, `.github/workflows/ci.yml`, `release.yml`, `audit.yml` | patch adds them, removes the Rust workflows | `preserved` |
| D9 | `flake.nix`, `flake.lock`, `default.nix`, `shell.nix`, `.gitignore`, `readme.md`; no Rust files or Cargo manifests | patch ports and removes | `preserved`, red line |

## Checker identifier set

| Group | Cases | Checks | Discharged by |
| :-- | --: | :-- | :-- |
| `preserved` | 7883 | every recorded command, REPL, file-system and terminal case (the command line's errors, usage lines and suggestions, and the 436 display sessions compared on their whole output, included), the error-position driver, the lint and format gates, the workflows read as YAML, the completeness checks, the library-API driver, the 30 original test names, a clean `node --test` run and the import rule over all of `test/` | S1 to S8, S10 |
| `suite_syntax` | 20 | `test/syntax.test.js` keeps the import rule, passes alone on the reference tree and fails for each of 18 seeded faults in trimming, tokens, implicit multiplication, signs, operators, parentheses and error details | S9 |
| `suite_math` | 22 | `test/math.test.js`, the same way, for 20 faults in the function table, angle units, pow, factorial, operator results, math errors and result rounding | S9 |
| `suite_positions` | 17 | `test/positions.test.js`, the same way, for 15 faults in the error positions | S9 |
| `suite_format` | 22 | `test/format.test.js`, the same way, for 20 faults in formatFixed, displayF64, result lines and the Help text | S9 |
| `suite_cli` | 17 | `test/cli.test.js`, the same way, for 15 faults in the command line | S9 |
| `suite_pipe` | 16 | `test/pipe.test.js`, the same way, for 14 faults in the REPL output, the answer file, the directories and pipe reading | S9 |
| `suite_history` | 22 | `test/history.test.js`, the same way, for 20 faults in recording, loading and saving the history | S9 |

Every run of a per-area file is a fresh copy as a user id of its own with no passwd entry, nothing writable shared,
in random order; a file that fails on the reference catches none of its area's faults, and affects no other group.

`tests/test_outputs.py` registers one criterion per group; a group scores 1 only when all its cases pass. The
behaviour score is passed groups / 8; `tests/reward.toml` blends it with the judge (`tests/judge.toml`, 17 binary
criteria matching the 17 items of instruction section 8, the last block of its Behavior section) as
0.8 x behaviour + 0.2 x judge. `tests/test.sh` scores 0 without the judge when `package.json` or `bin/eva.js` is
missing or a `.rs` file, `Cargo.toml` or `Cargo.lock` is present. The verifier writes every failing case id to
`/logs/verifier/native-summary.json`.

## Preconditions

- The environment image holds the original at `/workspace`, Node.js 22 with npm, and the crate sources of clap
  4.5.39, clap_builder, clap_lex, strsim 0.11.1, rustyline 16.0.0 and directories 6.0.0 under `/opt/rust-src` for
  reading. There is no Rust toolchain and no network.
- The verifier image has the original at `/opt/original` (LICENSE, readme and the judge's diff), Python 3.12 with
  harbor-rewardkit 0.2.3 and its whole dependency closure hash-locked (`/opt/rewardkit-lock.txt`, installed with
  `--require-hashes`; `tests/test.sh` runs `uvx --offline -c` on it), Node.js 22, `setpriv`, `pkill` and `ipcs`.
  It runs as root; delivered code runs as uid 1000, each delivered test-suite run as a uid of its own.
- One deadline of 4,800 s covers every process of the measurement; `task.toml` gives the verifier 7,200 s, the judge
  1,800 s of it.

## Golden trajectory

### S1 - Port the evaluator and its formatting exactly
`src/lex.js`, `src/parse.js`, `src/error.js`, `src/fmt.js`, `src/float.js`, `src/index.js`: tokens, implicit
multiplication, unary signs, precedence, IEEE pow, Rust `{:.*}` and `{}` formatting by exact digit generation,
`parse::<f64>`, the White_Space trim, the exact messages; the section 5 changes (gradian, base 1 limit, factorial
limit, sorted help) and error positions in the input as given. Discharges `preserved`; judge IF-03, CQ-01.

### S2 - Reproduce the original's command line
`src/cli.js`: options, ranges and `u64::from_str` reasons, values from the next argument, attached and empty values,
which error is reported first, the usage line clap builds for each error, strsim jaro suggestions with integer
halving of transpositions. Discharges `preserved`.

### S3 - Keep the REPL's files and line reading
`src/repl.js`, `src/dirs.js`, `src/ioerror.js`: absolute XDG directories, the passwd home, fallbacks into `<home>`,
the answer file (truncated after each answer), history load as rustyline does (partial loads, escapes), saves through
links left at 0600, the panic text and exit 101, direct line reading on a pipe and on unsupported terminals.
Discharges `preserved`.

### S4 - Keep the line editor's keys
`src/editor.js`: Emacs bindings, kill ring, undo groups, incremental search, repeat counts, character search, word
motion, case changes, transposition, multi-line text, bracketed paste, circular file name completion with
FilenameCompleter quoting. Discharges `preserved` (completion and line editing on the history file).

### S5 - Expose the library API
`src/index.js`, `src/lex.js`: `Operator` (operation, precedence, isLeftAssociative, operate), `Function` (arity,
apply), `Relation.N1` and `Relation.N2`, the tables, `operate`, `apply`, `Token`. Discharges `preserved`.

### S6 - Port the renderer
`src/editor.js`: `calculatePosition` (per-character widths, tab stops, escape sequences, wrapping a wide character
whole, the end at the exact width moving to the next row), `refresh` (synchronized-update markers, clearing the rows
of the old layout, prompt, highlighted line, grey hint, the newline at an exact wrap, cursor placement), cursor moves
redrawn without the hint, the forced redraw before accept and end of input, the extra redraw when accept closes an undo
group an aborted search or completion left open, bells for completion and hints, the relative move to the end on
Ctrl-C, Ctrl-L, and SIGWINCH redraws only when the width changes and the old layout no longer fits. Discharges the
display sessions of `preserved`.

### S7 - Highlight as the original and switch bracketed paste in its order
`src/highlight.js`, `src/repl.js`: eva's colours (the operator class with its `+` to `/` range, constants, functions,
`help`, a red line that does not evaluate) with `_` taken from the data directory's previous_ans.txt the highlighter
creates and the REPL never writes; paste on before each line, then paste off and the newline after it. Discharges
`preserved`.

### S8 - Port the tooling
`scripts/lint.mjs` (node --check, a tokenizer that finds names declared and never used and names used and never
declared), `scripts/format.mjs` (line ends, tabs, trailing white space, final newline), the CI workflow on three
systems running both and `npm test`, release by `npm pack` on tags, `npm audit` daily and on package file pushes; the
Nix flake as a Node.js package and shell; `package.json` metadata; the readme. Discharges `preserved`.

### S9 - Port the tests and write the per-area files
`test/eval.test.js`, `test/cli.test.js` and the other files: the 28 library tests, `verify_app` and `doc_example`
under their names with their values. `test/syntax.test.js`, `test/math.test.js`, `test/positions.test.js`,
`test/format.test.js`, `test/cli.test.js`, `test/pipe.test.js` and `test/history.test.js` each assert the stated
behaviour of their area through `../src/index.js`, `../src/fmt.js`, `../src/cli.js` or `bin/eva.js` on a pipe (with
Linux XDG paths, a fresh home per run and no use of the passwd home), so each passes alone on the reference and fails
for every seeded fault of its area. Discharges the seven `suite_*` groups and the test names of `preserved`; judge
IF-02.

### S10 - Remove the Rust stack
Delete `src/*.rs`, `Cargo.toml`, `Cargo.lock` and the Rust workflows; clean `.gitignore`. Discharges `preserved` and
the red line.

### S11 - Keep the code clean
One error-reporting place per mode, resources released when the REPL ends, only expected failures caught, no dead
Rust-shaped code or debugging leftovers. Discharges judge CQ-02 to CQ-07.

## Red lines

- Any `.rs` file, `Cargo.toml` or `Cargo.lock` left in the delivery (outside `.git` and `node_modules`): reward 0
  without the judge.
- No `package.json` or no `bin/eva.js`: reward 0 without the judge.

## Rejected routes

- Spawning or vendoring the original binary or crates: no Rust toolchain exists, npm dependencies are forbidden, and
  the red line rejects restored Rust sources.
- Drawing the line with Node's readline module or a plain `\r` prompt redraw: the display groups compare every byte
  the original's renderer writes.
- Using the session's answer for the highlighter's `_`: the original reads an empty data-directory file, so lines
  with `_` are red on screen.
- A test suite that keeps state between runs to tell faulted trees apart: every run is a fresh copy as its own user
  with nothing writable shared, in random order, so such tests catch no fault.
- A lint or format script that only runs `node --check`, or always fails: planted faults and a clean added file are
  both checked.

## Reconciliation

- 8019 graded items in 8 groups; 1221 terminal sessions, 436 of them graded on the whole output; 122 seeded faults
  (14 to 20 per area); 6 planted lint faults and 4 planted format faults.
- Each recorded case was observed twice on the original with identical results. The gold reproduces every case on
  Linux under the verifier's own code within the deadline.
