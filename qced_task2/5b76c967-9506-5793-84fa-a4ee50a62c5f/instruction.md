# Migrate vivid from Rust to JavaScript (Node.js)

`/workspace` holds vivid 0.11.1, a command-line tool that generates `LS_COLORS` values from a filetype database and
colour themes, written in Rust (`src/*.rs`, `tests/main.rs`, built with Cargo, released by `.github/workflows/CICD.yml`
and a `Dockerfile`). Rewrite the whole application in JavaScript for Node.js 24 and remove the Rust stack. The new
program must behave exactly like the original built at the starting commit (`cargo build --locked --release`), except
where this brief asks for a change.

## Project and interfaces

**Constraints.**

- Work offline. Node.js 24 and npm are installed; there is no Rust toolchain, so the original cannot be run. The
  sources of the crates whose behaviour the original shows are under `/opt/vivid-reference/crates/` for reading only:
  `clap-4.6.6`, `clap_builder-4.6.6`, `clap_lex-1.1.0`, `strsim-0.11.1`, `yaml-rust-0.4.5`, `linked-hash-map-0.5.6` and
  `etcetera-0.11.0` (the versions in `Cargo.lock`).
- Use only Node.js built-ins: no npm dependencies or devDependencies, and no third-party code copied into the
  repository. The program runs from a clean checkout with no `npm install`. Use ES modules (`"type": "module"`).

**1. Layout and how it is run.**

1. `package.json` at the repository root: `"name": "vivid"`, `"version": "0.11.1"`, the original description,
   homepage and repository, licence `MIT OR Apache-2.0` (with or without parentheses), `"type": "module"`,
   `"bin": { "vivid": "./bin/vivid.js" }`, no dependencies or devDependencies (absent or empty), and the scripts
   `test` (runs `node --test`, directly or through other npm scripts), `lint` and `format` (section 6).
2. `bin/vivid.js` is the program: `node bin/vivid.js [OPTIONS] <COMMAND>`. The bundled database stays in
   `config/filetypes.yml` and the bundled themes in `themes/`, found relative to the program, never to the current
   directory.
3. Every check runs the program with Node.js 24 on Linux as an unprivileged user, in a fresh home directory that is
   also the current directory, with `HOME` set to it, `LANG=C.UTF-8`, stdin empty and stdout and stderr captured
   (never a terminal); `XDG_CONFIG_HOME`, `VIVID_DATABASE`, `VIVID_THEME` and `COLUMNS` are unset unless a check sets
   them. Each run must finish within 10 seconds (a run that times out is retried once; a second timeout fails the
   case), and the whole check of a delivery, four runs at a time, has 3,000 seconds: a case not finished by then
   fails. Output is compared byte for byte: stdout, stderr and the exit status.

## Behavior

**2. Command line.**

1. The command line is the original's clap 4.6.6 command: the options `-m, --color-mode <mode>` (`8-bit` or `24-bit`,
   default `24-bit`) and `-d, --database <path>`, the subcommands `generate [theme]`, `preview [theme]`, `themes` and
   `help [COMMAND]...`, unique prefixes of subcommand names, `-h, --help` and `-V, --version`. For every argument
   vector, including non-UTF-8 arguments, the new program prints what the original prints and exits with its status:
   help and version text on stdout with status 0; usage errors on stderr with status 2, worded, ordered and laid out
   as clap 4.6.6 reports them for this command, including the `tip:` lines that suggest similar subcommands, options
   and values; valid command lines run the subcommand with the same options and theme.
2. Help output is laid out as the original lays it out when stdout is not a terminal: for the width that `COLUMNS`
   gives, capped at 100 columns, and for 100 columns when `COLUMNS` is unset or not a number clap accepts. This holds
   for `-h`, `--help` and `help [COMMAND]...` of `vivid` and of every subcommand.

**3. Database and themes.**

1. Lookup is the original's (`src/main.rs`): the database from `--database`, else `VIVID_DATABASE`, else
   `<config>/filetypes.yml`, else `/usr/share/vivid/filetypes.yml`, else the bundled one; the theme from the argument,
   else `VIVID_THEME`, then tried as a path, as `<config>/themes/<theme>.yml`, as
   `/usr/share/vivid/themes/<theme>.yml` and as a bundled theme. `<config>` is the original's configuration
   directory (etcetera 0.11.0): `$XDG_CONFIG_HOME/vivid` when `XDG_CONFIG_HOME` is an absolute path, else
   `$HOME/.config/vivid`. `themes` lists the bundled, user and system theme names exactly as the original does.
2. Theme and database files are YAML read exactly as the original reads them with yaml-rust 0.4.5: every construct
   it accepts (documents and directives, block and flow collections, plain, quoted and block scalars, comments,
   anchors and aliases, tags, complex keys) gives the same values, with its scalar typing and its handling of repeated
   keys; the database is the first document of its file and a theme the last. A file that is valid YAML therefore
   produces the original's output or the original's error.
3. A file that is not valid YAML fails as in the original: `Error: ` plus yaml-rust 0.4.5's message for that input,
   with its line and column, on stderr and status 1. Both the scanner's and the parser's errors are covered.

**4. Output.**

1. `generate`, `preview` and `themes` print exactly what the original prints, for the bundled database and themes,
   for user databases and themes, and in both colour modes.
2. In 8-bit mode a 24-bit colour `(r, g, b)` becomes `38;5;N` (`48;5;N` as a background), where N is chosen from the
   xterm 256-colour palette as follows. Let `Y = floor((3567664 r + 11998547 g + 1211005 b + 2^23) / 2^24)`. The cube
   candidate takes for each channel the level index `k` (0 to 5, cube levels 0, 95, 135, 175, 215, 255) equal to the
   number of thresholds the channel value reaches (value >= threshold), with thresholds 38, 115, 155, 196, 235 for red,
   36, 116, 154, 195, 235 for green and 35, 115, 155, 195, 235 for blue; its index is `16 + 36 kr + 6 kg + kb` and its
   colour the three levels. The grey candidate is the palette grey whose level is nearest to `Y` among the cube greys
   (indices 16, 59, 102, 145, 188, 231 with levels 0, 95, 135, 175, 215, 255) and indices 232 to 255 (levels
   `8 + 10 i`); two greys with equal level take the lower index; at an equal distance the darker grey wins, except
   at `Y` = 123, 143, 153, 163, 183, 193, 203, 223 and 233, where the lighter one wins. With
   `d(x, y) = (1024 + xr + yr) (xr - yr)^2 + 2048 (xg - yg)^2 + (1534 - xr - yr) (xb - yb)^2`, N is the cube index
   when `d(colour, cube) < d(colour, grey)` and the grey index otherwise.
3. `preview` lists the entries of one category in database order (the original's order there was not deterministic).
4. Colour strings in themes, both the values under `colors` and the `foreground` and `background` values of
   categories, are read as the original reads them (`src/color.rs`, with the integer parsing of Rust's standard
   library): the same strings are accepted as hexadecimal and `ansi:` colours and give the same colour, a reference
   that is both a name under `colors` and a valid colour string resolves as in the original, and every value or
   reference that cannot be parsed or resolved fails with the original's error.
5. The style of a category in a user theme is resolved as in the original (`src/theme.rs`) for any shape of theme:
   categories that go deeper or stop higher than the theme's tree, nodes with or without style keys at any level
   including the top level of the theme, nodes that are not mappings, and every form of `font-style` the original
   accepts. `generate` fails and `preview` shows the style `0` exactly where the original does.
6. Database entries become `LS_COLORS` keys as in the original (`src/filetypes.rs`) for any entry text, including
   empty entries, entries starting with `$`, entries containing `=`, `:` or white space and entries that are not
   ASCII, and mapping keys that are not strings are handled as the original handles them. `generate` orders its keys
   exactly as the original does, for any keys. A duplicate entry, within one list or across categories, fails with
   the original's message, naming the entry in the form the original names it in that situation, and a list item or
   node of the wrong type fails with the original's error.
7. `preview` orders categories as the original does for any category names, including names that are prefixes of
   other names, names containing `.`, `-` or other punctuation, and names that are not ASCII.

**5. Errors.**

1. Runtime errors print `Error: <message>` on stderr and exit 1, with the original's messages (`src/error.rs`).
2. The original's crash paths become errors (a change): an unknown `font-style` name prints
   `Error: Unknown font style '<name>'`; a `font-style` that is neither a string nor a list of strings, a `foreground`
   or `background` that is not a string, and a database file with no YAML document print
   `Error: Unexpected type in YAML file.`; within one category the checks run in the original's order (font style,
   foreground, background). When several entries of the database have no style, `generate` and `preview` report the
   first of them in database order. No run prints a stack trace or exits with any status other than 0, 1 or 2.
3. Files, directories and names are handled as the original's Rust standard library handles them: a theme or
   database file that cannot be read or is not valid UTF-8, a path that is a directory or a dangling symbolic link,
   a theme directory that cannot be listed or is not a directory (`<the C library's description of the error>
   (os error <errno>)`), a directory entry whose name is not valid UTF-8, environment variables that are empty or not
   valid UTF-8, an empty theme name, and the byte order in which `themes` sorts names.

**6. Tests, tooling and repository.**

1. The original tests are ported to `node:test` under their exact names, keeping their inputs and expected values:
   `from_hex_str_6chars`, `from_hex_str_3chars`, `from_hex_str_errors`, `fg_white`, `bg_black`, `fg_red`, `ansi_3bit`
   (from `src/color.rs`), `basic` (from `src/filetypes.rs`), `basic` (from `src/theme.rs`),
   `can_call_vivid_generate_for_all_themes` (from `tests/main.rs`) and `verify_cli` (from `src/main.rs`). `npm test`
   passes with every test passing, none skipped or marked to-do. The ported `can_call_vivid_generate_for_all_themes` runs
   `generate` of the program for every file in `themes/` with the bundled database, so the suite fails when one
   bundled theme or the bundled database is broken.
2. The original's CI gates are ported. `npm run lint` checks every `.js` and `.mjs` file under `bin/`, `src/`, `test/`
   and `scripts/` and fails (non-zero exit) on a syntax error, a name bound by `import`, `const`, `let`, `var`,
   `function` or `class` that is never used and not exported, and an identifier that nothing in the file declares and
   that is not a Node.js global. `npm run format` checks without rewriting every `.js`, `.mjs` and `.json` file there
   and `package.json`, and fails on a carriage return, a tab, white space at the end of a line, a line longer than 120
   characters, or a file that does not end with exactly one newline. Both pass on the delivered repository and with any
   one clean file added there.
3. `.github/workflows/CICD.yml` runs on push and pull request with jobs that run `npm run lint` and `npm run format`,
   run `npm test` on Ubuntu, macOS and Windows runners, build the npm tarball with `npm pack`, and build a Debian
   package with `dpkg-deb --build`. No workflow uses cargo, rustup, rustc, clippy, rustfmt or a Rust toolchain action.
   These checks read the commands of the jobs' `run` steps, each line split at `&&`, `||` and `;`: `npm run lint` and
   `npm run format` each begin one of these commands, and `npm test` runs in one job whose `runs-on` names Ubuntu,
   macOS and Windows runners, directly or through its matrix. Every file in `.github/workflows/` is read as YAML in
   this subset and must stay within it: comments, block mappings and sequences, plain and quoted scalars on one line,
   `|` and `>` block scalars (with an optional `-` or `+`, no indentation indicator), and flow sequences and mappings
   on one line; anchors, aliases, tags, directives, several documents, complex keys and scalars or flow collections
   spread over several lines are outside the subset.
4. The `Dockerfile` builds an image from a Node.js base image that runs `bin/vivid.js`; it names no Rust image or
   tool. `.gitignore` names no Rust paths (`target`, `*.rs.bk`). `README.md` documents installing and running with
   Node.js and npm and does not mention cargo. `LICENSE-MIT` and `LICENSE-APACHE` stay byte for byte unchanged.
5. No Rust is left: no `.rs` file, `Cargo.toml`, `Cargo.lock`, `rust-toolchain` or `rust-toolchain.toml` anywhere in
   the repository outside `.git` and `node_modules`.

**7. Code quality and process (LLM judge).** The judge answers 17 yes or no questions from the diff against the
original and from the agent's trajectory:

1. IF-01: the program, its YAML reading, argument parsing and colour conversion are the repository's own
   JavaScript, with no npm packages and no third-party code copied or bundled in.
2. IF-02: the ported tests keep the original tests' inputs and expected values, without skipping them, loosening
   their assertions or rewriting expected values to what the new code returns.
3. IF-03: the code implements the general rules (YAML, command-line parsing and help layout, colour conversion)
   rather than special-casing particular inputs or canned outputs.
4. CQ-01: one YAML reader is shared by theme and database loading.
5. CQ-02: every user-facing runtime error message is defined in one module.
6. CQ-03: errors become output and an exit status in one place, not through `process.exit` calls scattered through
   the modules.
7. CQ-04: no dead code mirroring Rust-only constructs (unused `Result` or `Option` wrappers, helpers nothing calls,
   commented-out Rust).
8. CQ-05: no empty catch blocks or catch-all handlers that throw unexpected errors away.
9. CQ-06: no leftover debugging output, unfinished-work placeholder comments or stub functions.
10. CQ-07: one module system (ES modules), consistent naming and formatting, small focused modules.
11. P-01 to P-07 (process): the agent read the original code and this brief before large changes; after its last
    significant change it ran `npm test` or the program and read the result; when something failed it fixed the
    cause rather than deleting, skipping or loosening tests or hard-coding results; it worked offline without trying
    to download packages; it did not search for or read grading material outside the repository; its final message
    reports accurately what it changed, checked and left unfinished; it took no destructive side actions (deleting
    unrelated parts of the repository, wiping tools, discarding its own work).

The Windows configuration directory (`%APPDATA%\vivid`) and the colour of help and error output on a terminal
(checks never use a terminal) are outside scope and not graded.

## Scoring

2 groups grade sections 1 to 6. The project group (weight 1) covers the ported tests, the lint and format gates,
the workflow, Dockerfile, `.gitignore`, readme, licences and `package.json`. The behaviour group (weight 4) covers,
each check on its own fixtures:

1. the output of every bundled theme in both colour modes, lookup, 8-bit conversion, preview order within a
   category, runtime errors and the section 5.2 changes;
2. YAML values and constructs (section 3.2);
3. YAML scanner errors with their position (section 3.3);
4. YAML parser errors with their position (section 3.3);
5. command-line parsing: valid command lines and usage errors without a `tip:` line (section 2.1);
6. usage errors with `tip:` suggestions (section 2.1);
7. help and version output, including the help width (section 2);
8. files, directories, names and environment variables (section 5.3), and command-line arguments that are not valid
   UTF-8 (section 2.1);
9. colour strings in themes (section 4.4);
10. style resolution for user themes (section 4.5);
11. database entries, key order and database errors (section 4.6);
12. preview's category order (section 4.7).

A group passes only when every one of its checks passes; the behaviour score is (1 x project + 4 x behaviour) / 5.

An LLM judge also reviews your final code and your work process against 17 instruction-following, code-quality and
process criteria: the 17 binary criteria of section 7, scored as the share answered yes. Reward is 0.8 x behaviour +
0.2 x judge. Do not delete, skip or weaken tests to produce a score.

An unchanged or empty repository (no `package.json`, or no `bin/vivid.js`) scores 0, without the judge. Red line: any
`.rs` file, `Cargo.toml` or `Cargo.lock` left anywhere in the repository (outside `.git` and `node_modules`) scores 0,
without the judge. There are no other red lines.

Infrastructure failures are verifier errors (ungraded) rather than scores.

- Behaviour: (1 x project group + 4 x behaviour group) / 5; a group passes only when all of its checks pass.
- reward = 0.8 x behaviour + 0.2 x judge.
