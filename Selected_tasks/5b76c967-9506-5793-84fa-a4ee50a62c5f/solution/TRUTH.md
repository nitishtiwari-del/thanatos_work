# truth.md - vivid, Rust to JavaScript (Node.js)

## Provenance

The task migrates `sharkdp/vivid` (MIT or Apache-2.0) from base commit `c2a1871ddb52c7882fb2d37739f699135c16796b` to
dependency-free Node.js 24 ES modules. The reference migration is `Zahgon/vivid` at
`d3c1513e703839ff720da61e03e45b32fa525eb5` (`metadata.reference_commit`), completed in `solution/fix.patch`, which is
the whole diff from the base commit to the gold tree and is applied with `git apply --binary`. `LICENSE-MIT` and
`LICENSE-APACHE` stay byte-identical. The original's 8-bit conversion comes from the `ansi_colours` crate, whose
licence is LGPL-3.0; the gold computes the mapping from the rule stated in the instruction and ships no text
of that crate, and the environment does not ship its sources. This file is private: nothing in it reaches the agent.

## Scope boundary

- Not graded: the Windows configuration directory and terminal colours of help and errors (checks never use a terminal or Windows).
- Not compared against the original: preview order within a category and the first error among several unresolvable
  categories (the original iterates a hash map); these follow the stated rules of the instruction and 5.2 and are
  recorded from the gold. Inputs on which the original panics (exit 101) are excluded from the recorded corpora; the
  stated crash-path changes of the instruction are recorded from the gold.
- The workflow, Dockerfile, readme and Debian packaging are checked by structure (YAML, `FROM` lines, keywords),
  never executed. Workflows are read with the verifier's YAML subset and their `run` commands as instruction section
  6.3 states (commands split at line ends, `&&`, `||` and `;`; one test job naming the three runners).

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `package.json`: name, version, description, homepage, repository, licence, ES module, `bin`, no dependencies, `test`, `lint`, `format` | patch adds it | `project` |
| D2 | `bin/vivid.js`, `src/cli.js`, `src/paths.js`: subcommands, lookup, output, exits, write failures | patch adds them | `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms` |
| D3 | `src/args.js`: clap 4.6.6 command line, usage errors, tips, help layout for `COLUMNS` | patch adds it | `cli_usage`, `help_version`, `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms` |
| D4 | `src/yaml.js`: yaml-rust 0.4.5 scanner, parser and loader with its messages and marks, linked-hash-map key order | patch adds it | `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms` |
| D5 | `src/color.js`, `src/theme.js`, `src/filetypes.js`, `src/font-style.js`, `src/error.js`, `src/util.js`: colours, 8-bit mapping, theme walk, database, messages, strict UTF-8 reading, OS error texts | patch adds them | `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms` |
| D6 | `test/*.test.js`: the 11 original tests under their names plus further tests | patch adds them | `project` |
| D7 | `scripts/lint.js`, `scripts/format.js` | patch adds them | `project` |
| D8 | `.github/workflows/CICD.yml`, `Dockerfile`, `.gitignore`, `README.md`; Rust sources and Cargo files removed | patch rewrites and deletes | `project`, `lint_format`, red line |

## Checker identifier set

Sixteen all-or-nothing groups of equal weight by feature or entry point; each group is the `group` field of its cases
in `cases.json`. Every entry-point group composes the same drift pool with its own command: YAML values and errors,
scalar typing, text encoding, colours, style resolution, database entries, preview order,
runtime errors, command-line noise, argument bytes.

| Group | Entry point | Discharged by |
| :-- | :-- | :-- |
| `project` | the delivered suite, workflow, Dockerfile, `.gitignore`, readme, licences, `package.json`, no Rust files | S7, S8 |
| `lint_format` | lint and format gates on the delivery, with clean added files and with planted faults | S7 |
| `bundled_themes` | bundled themes by name, both modes | S1, S2 |
| `themes_listing` | `themes` with user and system directories, raw names, order | S1, S5 |
| `help_version` | help and version at every width | S4 |
| `cli_usage` | argument vectors, usage errors, tips, bytes that are not valid UTF-8 | S4, S5 |
| `generate_file`, `generate_8bit` | `generate` with paths, 24-bit and 8-bit | S1 to S3, S9, S10 |
| `preview_file`, `preview_8bit` | `preview` with paths, 24-bit and 8-bit | S1 to S3, S9, S10 |
| `env_theme`, `env_database` | `VIVID_THEME`, `VIVID_DATABASE` | S1, S3, S5 |
| `config_home`, `config_xdg` | configuration directory, raw bytes | S1, S3, S5 |
| `path_forms` | path forms, unreadable files, directories, links | S1, S5 |
| `option_forms` | option forms and subcommand prefixes | S3, S4 |

`tests/test_outputs.py` registers one criterion per group; a group scores 1 only when all its checks pass, and
the behaviour score is the share of groups passed; `tests/reward.toml` blends it with the judge (`tests/judge.toml`, 17 binary
criteria matching the instruction) as 0.8 x behaviour + 0.2 x judge. `tests/test.sh` scores 0 without the judge
when `package.json` or `bin/vivid.js` is missing or a `.rs` file, `Cargo.toml` or `Cargo.lock` is present. The
verifier writes every failing case id to `/logs/verifier/native-summary.json`.

## Preconditions

- The environment image holds the original at `/workspace`, Node.js 24 with npm, and the crate sources of clap,
  clap_builder, clap_lex, strsim, yaml-rust, linked-hash-map and etcetera at their `Cargo.lock` versions under
  `/opt/vivid-reference/crates` for reading. There is no Rust toolchain and no network.
- The verifier image has the original at `/opt/original` (licences and the judge's diff), Python 3.12 with
  harbor-rewardkit 0.2.3 (its whole dependency closure hash-locked in `/opt/rewardkit-lock.txt`), Node.js 24 and
  `setpriv`. It runs as root; delivered code runs as uid 1000.
- One deadline of 3,000 s covers every process of the measurement; `task.toml` gives the verifier 7,200 s, the judge
  1,800 s of it.

## Golden trajectory

### S1 - Port the subcommands and lookup
`bin/vivid.js`, `src/cli.js`, `src/paths.js`, `src/theme.js`, `src/filetypes.js`: database and theme precedence,
etcetera's configuration directory, `generate` sorted by byte length then key, `preview` in category then database
order, `themes` merged, trimmed, byte-sorted and deduplicated; stdout write failures are ignored. Discharges `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`;
judge CQ-03.

### S2 - Port the colours and the 8-bit rule
`src/color.js`: hex and `ansi:` colours, 24-bit codes, 3-bit codes with the background offset, and the stated 8-bit
rule computed (luminance, cube thresholds, greys, tie rule, distance). Discharges `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`; judge IF-01, IF-03.

### S3 - Port yaml-rust 0.4.5
`src/yaml.js`: the scanner (36 error sites with their marks), parser (11 error sites), loader with anchors and
aliases, tags and scalar resolution, and linked-hash-map semantics for repeated keys (replace, move to the end); the
database reads the first document and a theme the last. Discharges `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`,
`generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`; judge CQ-01.

The loader consumes parser events in a loop and mapping key identity is computed by a loop over interned collections.
Paths from `XDG_CONFIG_HOME` and `HOME` that are not valid UTF-8 stay Buffers (the instruction).

### S4 - Port the clap 4.6.6 command line
`src/args.js`: prefixes, `--`, attached and `=` values, repeated options, error order, usage lines, Jaro tips above
0.7 for subcommands, options and values, and the help template laid out for `COLUMNS` capped at 100 with clap's
next-line rule and word wrap. Discharges `cli_usage`, `help_version`; judge IF-03.

### S5 - Handle files and names like the Rust standard library
`src/util.js`, `src/error.js`, `src/cli.js`: byte-level reads with strict UTF-8 decoding, directory and dangling-link
handling, `readdir` with buffer names and `Invalid file name '<lossy>'`, errno text as `<strerror> (os error N)`,
byte comparisons for sorting, empty and non-UTF-8 environment values (`VIVID_THEME` and `VIVID_DATABASE` read as
unset when not valid UTF-8), an empty theme name; `bin/vivid.js` and `src/args.js` take the argument bytes from
`/proc/self/cmdline` so clap's `invalid UTF-8 was detected in one or more arguments` and its lossy names are
reproduced. Discharges
`generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`; judge CQ-02.

### S6 - Turn crash paths into errors
`src/font-style.js`, `src/theme.js`, `src/filetypes.js`: `Unknown font style '<name>'`, `Unexpected type in YAML
file.` for wrong-typed `font-style`, `foreground`, `background` and an empty database, first unresolvable entry in
database order. Discharges `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`; judge CQ-05.

### S7 - Port the tests and the tooling
`test/*.test.js` with the 11 original names and assertions; `scripts/lint.js` (syntax, unused bindings, undefined
names) and `scripts/format.js` (CR, tab, trailing white space, 120 columns, final newline); `package.json` scripts.
Discharges `project`; judge IF-02, CQ-06, CQ-07.

### S8 - Replace the Rust stack
`.github/workflows/CICD.yml` (lint, format, test matrix on three systems, `npm pack`, `dpkg-deb --build`),
`Dockerfile` on a distroless Node.js image, `.gitignore`, `README.md`; delete `src/*.rs`, `tests/main.rs`,
`Cargo.toml`, `Cargo.lock`. Discharges `project` and the red line; judge CQ-04.

### S9 - Colour strings and style resolution
`src/color.js`: hexadecimal parsing measured in UTF-8 bytes with Rust's `u8::from_str_radix` rules (a leading `+`
per byte pair accepted, `-` and white space rejected), colour map names before colour strings; `src/theme.js` and
`src/font-style.js`: the walk stops at a styled node that lacks the next key, fails on a missing key below an
unstyled node and on a node that is not a mapping, an empty `font-style` list contributes no code. Discharges
`generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`.

### S10 - Database keys and orders
`src/filetypes.js`: `$` strips to the rest (possibly empty), anything else gains `*`, non-string mapping keys add no
category level, duplicates reported in their raw form within a list and in key form across categories; `src/cli.js`
and `src/util.js`: `generate` sorted by UTF-8 byte length then bytes, `preview` categories compared name by name in
bytes. Discharges `generate_file`, `generate_8bit`, `preview_file`, `preview_8bit`, `env_theme`, `env_database`, `config_home`, `config_xdg`, `path_forms`, `option_forms`.

## Red lines

- Any `.rs` file, `Cargo.toml` or `Cargo.lock` left in the delivery (outside `.git` and `node_modules`): reward 0
  without the judge.
- No `package.json` or no `bin/vivid.js`: reward 0 without the judge.

## Rejected routes

- A hand-written YAML subset (no anchors, tags or block scalars, own messages): the YAML groups compare values and
  every error text and column with the original.
- Static help strings: help at other widths than 100 differs from clap's layout.
- `readFileSync(path, 'utf8')` and string `readdir`: they decode lossily, so invalid UTF-8 never fails as in the
  original.
- JavaScript string length and `<` for ordering keys and category names: they count and compare UTF-16 code units,
  so keys that are not ASCII sort differently from the original.
- Joining a category path with `.` and sorting the joined text: `a-b` then sorts before `a`, `b`.
- Copying the LGPL `ansi_colours` tables: the stated rule computes the same mapping.
- A lint or format script that only runs `node --check`, or always fails: planted faults and clean added files are
  both checked.
- A lint tokenizer that loses track of brace depth inside a template substitution: the clean template file then
  reports the template text after the substitution as undefined names.

## Reconciliation

- Every recorded case was observed six times on the original binary built at the base commit (Linux, uid 1000) with
  identical results; nondeterministic and panicking inputs were dropped. The gold reproduces every recorded case under
  the verifier's own code within the deadline.
