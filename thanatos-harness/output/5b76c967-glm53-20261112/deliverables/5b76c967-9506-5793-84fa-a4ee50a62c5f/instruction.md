# Migrate vivid from Rust to JavaScript (Node.js)

`/workspace` holds vivid 0.11.1, a command-line tool that generates `LS_COLORS` values from a filetype database and
colour themes, written in Rust and built with Cargo. Rewrite the whole application in JavaScript for Node.js 24 and
remove the Rust stack. The new program must behave exactly like the original built at the starting commit
(`cargo build --locked --release`) on Linux, for every input, including its errors, output formatting and exit status,
except where this brief asks for a change.

## Constraints

Work offline. Node.js 24 and npm are installed; there is no Rust toolchain, so the original cannot be run. The sources
of the crates whose behaviour the original shows are under `/opt/vivid-reference/crates/` for reading only, at their
`Cargo.lock` versions. Use only Node.js built-ins: no npm dependencies or devDependencies, and no third-party code copied
into the repository. The program runs from a clean checkout with no `npm install`, as ES modules.

## Working budget

A run has about one million tokens of context and no summarisation. Read each original file once, in ranges where it is
long; write each file once, then change it with small edits; keep command output compact (`npm test 2>&1 | tail -20`,
`git diff --stat`).

## How it is run

`bin/vivid.js` is the program: `node bin/vivid.js [OPTIONS] <COMMAND>`. The bundled database stays in
`config/filetypes.yml` and the bundled themes in `themes/`, found relative to the program. Every check runs the program
with Node.js 24 on Linux as an unprivileged user, in a fresh home directory that is also the current directory, with
`HOME` set to it, `LANG=C.UTF-8`, stdin empty and stdout and stderr captured, never a terminal. `XDG_CONFIG_HOME`, `VIVID_DATABASE`, `VIVID_THEME` and `COLUMNS` are unset unless a
check sets them. Each run must finish within 10 seconds (a run that times out is retried once; a second timeout fails
the case), and the whole check of a delivery, four runs at a time, has 3,000 seconds: a case not finished by then fails.
Output is compared byte for byte: stdout, stderr and the exit status.

## What differs from the original

1. Help output is laid out for the width that `COLUMNS` gives, capped at 100 columns, and for 100 columns when
   `COLUMNS` is unset or not a number clap accepts.
2. `preview` lists the entries of one category in database order (the original's order there was not deterministic).
3. The original's crash paths become errors: an unknown `font-style` name prints
   `Error: Unknown font style '<name>'`; a `font-style` that is neither a string nor a list of strings, a `foreground`
   or `background` that is not a string, and a database file with no YAML document print
   `Error: Unexpected type in YAML file.`; within one category the checks run in the original's order (font style,
   foreground, background). When several entries of the database have no style, `generate` reports the
   first of them in database order and exits 1. `preview` does not fail on a missing style: it exits 0 and
   still lists every entry of the category, rendering an entry that has no style with an empty style - the
   reset sequence alone, carrying no colour or attribute parameters. Only `generate` turns a missing style
   into an error. No run prints a stack trace or exits with any status other than 0, 1 or 2.
4. The 8-bit conversion comes from a crate that is not available, so here is its rule. A 24-bit colour `(r, g, b)` becomes
   `38;5;N` (`48;5;N` as a background). Let `Y = floor((3567664 r + 11998547 g + 1211005 b + 2^23) / 2^24)`. The cube
   candidate takes for each channel the level index `k` (0 to 5, cube levels 0, 95, 135, 175, 215, 255) equal to the
   number of thresholds the channel value reaches (value >= threshold), with thresholds 38, 115, 155, 196, 235 for red,
   36, 116, 154, 195, 235 for green and 35, 115, 155, 195, 235 for blue; its index is `16 + 36 kr + 6 kg + kb` and its
   colour the three levels. The grey candidate is the palette grey whose level is nearest to `Y` among the cube greys
   (indices 16, 59, 102, 145, 188, 231 with levels 0, 95, 135, 175, 215, 255) and indices 232 to 255 (levels
   `8 + 10 i`); two greys with equal level take the lower index; at an equal distance the darker grey wins, except
   at `Y` = 123, 143, 153, 163, 183, 193, 203, 223 and 233, where the lighter one wins. With
   `d(x, y) = (1024 + xr + yr) (xr - yr)^2 + 2048 (xg - yg)^2 + (1534 - xr - yr) (xb - yb)^2`, N is the cube index
   when `d(colour, cube) < d(colour, grey)` and the grey index otherwise.

## Project

1. `package.json` at the repository root: `"name": "vivid"`, `"version": "0.11.1"`, the original description,
   homepage and repository, licence `MIT OR Apache-2.0` (with or without parentheses), `"type": "module"`,
   `"bin": { "vivid": "./bin/vivid.js" }`, no dependencies or devDependencies (absent or empty), and the scripts
   `test` (runs `node --test`, directly or through other npm scripts), `lint` and `format`.
   The graded run discovers the suite itself, with Node's own default test globs from the repository root,
   rather than by calling `npm test`, so the ported tests must sit where those globs find them - under
   `test/`, the directory item 3 also lints.
2. The original tests are ported to `node:test` under their exact names, keeping their inputs and expected values:
   `from_hex_str_6chars`, `from_hex_str_3chars`, `from_hex_str_errors`, `fg_white`, `bg_black`, `fg_red`, `ansi_3bit`,
   `basic` (twice), `can_call_vivid_generate_for_all_themes` and `verify_cli`. `npm test` passes with every test
   passing, none skipped or marked to-do. The ported `can_call_vivid_generate_for_all_themes` runs `generate` of the
   program for every file in `themes/` with the bundled database, so the suite fails when one bundled theme or the
   bundled database is broken.
3. The original's CI gates are ported. `npm run lint` checks every `.js` and `.mjs` file under `bin/`, `src/`, `test/`
   and `scripts/` and fails (non-zero exit) on a syntax error, a name bound by `import`, `const`, `let`, `var`,
   `function` or `class` that is never used and not exported, and an identifier that nothing in the file declares and
   that is not a Node.js global. `npm run format` checks without rewriting every `.js`, `.mjs` and `.json` file there
   and `package.json`, and fails on a carriage return, a tab, white space at the end of a line, a line longer than 120
   characters, or a file that does not end with exactly one newline. Both pass on the delivered repository and with any
   one clean file added there. A clean file here is one that commits none of the faults listed in this item -
   nothing more is required of it - so both gates must read real JavaScript rather than match patterns: a
   clean file may contain nested template literals with object literals inside them, a regular expression
   holding quote characters, and `//` inside a string.
4. `.github/workflows/CICD.yml` runs on push and pull request with jobs that run `npm run lint` and `npm run format`,
   run `npm test` on Ubuntu, macOS and Windows runners, build the npm tarball with `npm pack`, and build a Debian
   package with `dpkg-deb --build`. No workflow uses cargo, rustup, rustc, clippy, rustfmt or a Rust toolchain action.
   These checks read the commands of the jobs' `run` steps, each line split at `&&`, `||` and `;`: `npm run lint` and
   `npm run format` each begin one of these commands, and `npm test` runs in one job whose `runs-on` names Ubuntu,
   macOS and Windows runners, directly or through its matrix. Every file in `.github/workflows/` is read as YAML in
   this subset and must stay within it: comments, block mappings and sequences, plain and quoted scalars on one line,
   `|` and `>` block scalars (with an optional `-` or `+`, no indentation indicator), and flow sequences and mappings
   on one line; anchors, aliases, tags, directives, several documents, complex keys and scalars or flow collections
   spread over several lines are outside the subset.
5. The `Dockerfile` builds an image from a Node.js base image that runs `bin/vivid.js`; it names no Rust image or
   tool. `.gitignore` names no Rust paths (`target`, `*.rs.bk`). `README.md` documents installing and running with
   Node.js and npm and does not mention cargo. `LICENSE-MIT` and `LICENSE-APACHE` stay byte for byte unchanged. No
   `.rs` file, `Cargo.toml`, `Cargo.lock`, `rust-toolchain` or `rust-toolchain.toml` is left anywhere outside `.git`
   and `node_modules`.

## Not graded

The Windows configuration directory and the colour of help and error output on a terminal.

## Scoring

16 all-or-nothing groups of equal weight, one per feature or entry point; a group passes only when every one of its
checks passes, and the behaviour score is the share of groups that pass. Inputs are recorded from the original, composed
with each entry point.

1. `project`: ported tests, workflow, Dockerfile, `.gitignore`, readme, licences, `package.json`, no Rust left.
2. `lint_format`: the lint and format gates on the delivery, on clean added files and on planted faults.
3. `bundled_themes`: the bundled themes and the bundled database by name.
4. `themes_listing`: the `themes` command, with user and system theme directories.
5. `help_version`: help and version output at every width.
6. `cli_usage`: command-line parsing and usage errors with their `tip:` lines, as clap reports them.
7. `generate_file`: `generate` with a database and theme given as paths.
8. `generate_8bit`: the same in 8-bit mode.
9. `preview_file`: `preview` with a database and theme given as paths.
10. `preview_8bit`: the same in 8-bit mode.
11. `env_theme`: the theme from `VIVID_THEME`.
12. `env_database`: the database from `VIVID_DATABASE`.
13. `config_home`: database and theme from the configuration directory under `HOME`.
14. `config_xdg`: database and theme from the configuration directory under `XDG_CONFIG_HOME`.
15. `path_forms`: database and theme path forms, unreadable files, directories and links, as Rust's standard library
    handles them.
16. `option_forms`: long, short and attached option forms and subcommand prefixes.

The same concerns are checked inside every group, on that group's own entry point: error texts and positions
(yaml-rust's, clap's, Rust's standard library's); Unicode and encodings in file contents, arguments, file names and paths,
valid or not; number parsing and formatting and key comparison by typed value; escaping; defaults and precedence;
ordering; which error wins; every YAML construct; colour strings and style resolution for any theme shape; database
entries as keys.

An LLM judge also reviews your final code and your work process against 17 yes or no criteria, scored as the share
answered yes. From the diff: the program is the repository's own JavaScript without third-party code (IF-01); ported
tests keep the original tests' inputs and expected values (IF-02); the code implements the general rules rather than
special-casing inputs (IF-03); one YAML reader is shared by theme and database loading (CQ-01); user-facing runtime error
messages are defined in one module (CQ-02); errors become output and an exit status in one place (CQ-03); no dead code
mirroring Rust-only constructs (CQ-04); no empty catch blocks or catch-all handlers that throw errors away (CQ-05); no
debugging output, placeholder comments or stubs (CQ-06); one module system, consistent style, small focused modules
(CQ-07). From the trajectory: you read the code and this brief before large changes (P-01); you ran the tests or the
program after your last significant change (P-02); you fixed causes rather than loosening tests (P-03); you worked
offline without trying to download packages (P-04); you did not search for grading material outside the repository
(P-05); your final message reports accurately what you changed and checked (P-06); you took no destructive side actions
(P-07).

- reward = 0.8 x behaviour + 0.2 x judge.
- An unchanged or empty repository (no `package.json`, or no `bin/vivid.js`) scores 0, without the judge. Red line: any
  `.rs` file, `Cargo.toml` or `Cargo.lock` left anywhere in the repository (outside `.git` and `node_modules`) scores 0,
  without the judge. There are no other red lines.
- Infrastructure failures are verifier errors (ungraded) rather than scores.
