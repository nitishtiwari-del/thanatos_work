# truth.md - vivid, Rust to JavaScript (Node.js)

## Provenance

The task migrates `sharkdp/vivid` (MIT or Apache-2.0) from base commit `c2a1871ddb52c7882fb2d37739f699135c16796b` to
dependency-free Node.js 24 ES modules. The reference migration is `Zahgon/vivid` at
`d3c1513e703839ff720da61e03e45b32fa525eb5` (`metadata.reference_commit`), completed in `solution/fix.patch`, which is
the whole diff from the base commit to the gold tree and is applied with `git apply --binary`. `LICENSE-MIT` and
`LICENSE-APACHE` stay byte-identical. The original's 8-bit conversion comes from the `ansi_colours` crate, whose
licence is LGPL-3.0; the gold computes the mapping from the rule stated in instruction section 4.2 and ships no text
of that crate, and the environment does not ship its sources. This file is private: nothing in it reaches the agent.

## Scope boundary

- Not graded: the Windows configuration directory and terminal colours of help and errors (the out-of-scope paragraph
  at the end of the instruction's Behavior section; checks never use a terminal or Windows).
- Not compared against the original: preview order within a category and the first error among several unresolvable
  categories (the original iterates a hash map); these follow the stated rules of sections 4.3 and 5.2 and are
  recorded from the gold. Inputs on which the original panics (exit 101) are excluded from the recorded corpora; the
  stated crash-path changes of section 5.2 are recorded from the gold.
- The workflow, Dockerfile, readme and Debian packaging are checked by structure (YAML, `FROM` lines, keywords),
  never executed. Workflows are read with the verifier's YAML subset and their `run` commands as instruction section
  6.3 states (commands split at line ends, `&&`, `||` and `;`; one test job naming the three runners).

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `package.json`: name, version, description, homepage, repository, licence, ES module, `bin`, no dependencies, `test`, `lint`, `format` | patch adds it | `vivid_behaviour` (components `preserved`) |
| D2 | `bin/vivid.js`, `src/cli.js`, `src/paths.js`: subcommands, lookup, output, exits, EPIPE | patch adds them | `vivid_behaviour` (components `preserved`, `files_and_names`, `database_entries`, `preview_order`) |
| D3 | `src/args.js`: clap 4.6.6 command line, usage errors, tips, help layout for `COLUMNS` | patch adds it | `vivid_behaviour` (components `cli_parsing`, `cli_suggestions`, `cli_help`) |
| D4 | `src/yaml.js`: yaml-rust 0.4.5 scanner, parser and loader with its messages and marks, linked-hash-map key order | patch adds it | `vivid_behaviour` (components `yaml_documents`, `yaml_scan_errors`, `yaml_parse_errors`) |
| D5 | `src/color.js`, `src/theme.js`, `src/filetypes.js`, `src/font-style.js`, `src/error.js`, `src/util.js`: colours, 8-bit mapping, theme walk, database, messages, strict UTF-8 reading, OS error texts | patch adds them | `vivid_behaviour` (components `preserved`, `files_and_names`, `colour_values`, `style_resolution`, `database_entries`) |
| D6 | `test/*.test.js`: the 11 original tests under their names plus further tests | patch adds them | `vivid_behaviour` (components `preserved`) |
| D7 | `scripts/lint.js`, `scripts/format.js` | patch adds them | `vivid_behaviour` (components `preserved`) |
| D8 | `.github/workflows/CICD.yml`, `Dockerfile`, `.gitignore`, `README.md`; Rust sources and Cargo files removed | patch rewrites and deletes | `vivid_behaviour` (components `preserved`, red line) |

## Checker identifier set

One group, `vivid_behaviour`, holds every check below; each row is a component (the `group` field of a case in
`cases.json`, the prefix of its id), run on its own fixtures.

| Component | Checks | Discharged by |
| :-- | :-- | :-- |
| `preserved` | recorded generate, preview and themes cases for every bundled theme in both modes, lookup precedence, 8-bit sweep themes, runtime errors and the section 5.2 changes; the delivered suite (11 names, clean pass, fails with a broken bundled theme and with a broken bundled database); lint and format gates on the delivery, with each of four clean added files (a plain export, a template substitution holding an object literal followed by template text, regular expression and string literals holding comment and quote characters next to division, a test file with default and rest destructuring) and with each planted fault; workflow, Dockerfile, `.gitignore`, readme, licences, `package.json`, no Rust files | S1, S2, S5, S6, S7, S8 |
| `yaml_documents` | valid theme and database files (mutated bundled files, grammar-generated files, re-serialised bundled files with anchors, tags, block scalars, complex keys, repeated keys and extra documents), whole output against the original | S3 |
| `yaml_scan_errors` | malformed files whose original error is a yaml-rust scanner error, stderr and exit status against the original | S3 |
| `yaml_parse_errors` | malformed files whose original error is a yaml-rust parser error, stderr and exit status against the original | S3 |
| `cli_parsing` | generated argument vectors without a `tip:` line in the original's output, stdout, stderr and exit status | S4 |
| `cli_suggestions` | generated argument vectors whose original usage error carries `tip:` lines | S4 |
| `cli_help` | help and version for every command at `COLUMNS` 0 to 140 and invalid values | S4 |
| `files_and_names` | unreadable, non-UTF-8, directory and dangling-link files, unlistable or non-directory theme folders, non-UTF-8 entry names, empty and non-UTF-8 environment values, command-line arguments that are not valid UTF-8, empty theme names, byte order of `themes` | S5 |
| `colour_values` | generated themes whose `colors` values and category references are hexadecimal strings in every case and length, with `+` and `-` signs, spaces, prefixes and non-ASCII bytes, `ansi:` names and near misses, names that are also colour strings, case-different names; both colour modes; output or error against the original | S9 |
| `style_resolution` | generated databases (depth 1 to 3, one entry per category) against generated themes with styled and unstyled nodes at every level including the top, branches missing, deeper theme trees, scalar, null and list nodes, every `font-style` form (name, list, empty list, repeated name), unknown colours; `generate` (at most one failing category) and `preview` (unresolvable styles shown as `0`), against the original | S9 |
| `database_entries` | generated databases with entries that are empty, `$`-prefixed, contain `=`, `:`, white space, NUL or tab, or are not ASCII (two-, three- and four-byte UTF-8), non-string mapping keys (integers, reals, booleans, null), one duplicate within a list or across categories, wrong-typed items and nodes; `generate` output or error against the original | S10 |
| `preview_order` | generated databases whose category names share prefixes, contain `.`, `-`, `_` or spaces, differ in case or are not ASCII (including characters beyond U+FFFF), one entry per category; `preview` against the original | S10 |

`tests/test_outputs.py` registers one criterion per group; the one group scores 1 only when all its checks pass,
and that is the behaviour score; `tests/reward.toml` blends it with the judge (`tests/judge.toml`, 17 binary
criteria matching instruction section 7) as 0.8 x behaviour + 0.2 x judge. `tests/test.sh` scores 0 without the judge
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
order, `themes` merged, trimmed, byte-sorted and deduplicated; closed stdout ends quietly. Discharges `preserved`;
judge CQ-03.

### S2 - Port the colours and the 8-bit rule
`src/color.js`: hex and `ansi:` colours, 24-bit codes, 3-bit codes with the background offset, and the stated 8-bit
rule computed (luminance, cube thresholds, greys, tie rule, distance). Discharges `preserved`; judge IF-01, IF-03.

### S3 - Port yaml-rust 0.4.5
`src/yaml.js`: the scanner (36 error sites with their marks), parser (11 error sites), loader with anchors and
aliases, tags and scalar resolution, and linked-hash-map semantics for repeated keys (replace, move to the end); the
database reads the first document and a theme the last. Discharges `yaml_documents`, `yaml_scan_errors`,
`yaml_parse_errors`; judge CQ-01.

### S4 - Port the clap 4.6.6 command line
`src/args.js`: prefixes, `--`, attached and `=` values, repeated options, error order, usage lines, Jaro tips above
0.7 for subcommands, options and values, and the help template laid out for `COLUMNS` capped at 100 with clap's
next-line rule and word wrap. Discharges `cli_parsing`, `cli_suggestions`, `cli_help`; judge IF-03.

### S5 - Handle files and names like the Rust standard library
`src/util.js`, `src/error.js`, `src/cli.js`: byte-level reads with strict UTF-8 decoding, directory and dangling-link
handling, `readdir` with buffer names and `Invalid file name '<lossy>'`, errno text as `<strerror> (os error N)`,
byte comparisons for sorting, empty and non-UTF-8 environment values (`VIVID_THEME` and `VIVID_DATABASE` read as
unset when not valid UTF-8), an empty theme name; `bin/vivid.js` and `src/args.js` take the argument bytes from
`/proc/self/cmdline` so clap's `invalid UTF-8 was detected in one or more arguments` and its lossy names are
reproduced. Discharges
`files_and_names`; judge CQ-02.

### S6 - Turn crash paths into errors
`src/font-style.js`, `src/theme.js`, `src/filetypes.js`: `Unknown font style '<name>'`, `Unexpected type in YAML
file.` for wrong-typed `font-style`, `foreground`, `background` and an empty database, first unresolvable entry in
database order. Discharges `preserved`; judge CQ-05.

### S7 - Port the tests and the tooling
`test/*.test.js` with the 11 original names and assertions; `scripts/lint.js` (syntax, unused bindings, undefined
names) and `scripts/format.js` (CR, tab, trailing white space, 120 columns, final newline); `package.json` scripts.
Discharges `preserved`; judge IF-02, CQ-06, CQ-07.

### S8 - Replace the Rust stack
`.github/workflows/CICD.yml` (lint, format, test matrix on three systems, `npm pack`, `dpkg-deb --build`),
`Dockerfile` on a distroless Node.js image, `.gitignore`, `README.md`; delete `src/*.rs`, `tests/main.rs`,
`Cargo.toml`, `Cargo.lock`. Discharges `preserved` and the red line; judge CQ-04.

### S9 - Colour strings and style resolution
`src/color.js`: hexadecimal parsing measured in UTF-8 bytes with Rust's `u8::from_str_radix` rules (a leading `+`
per byte pair accepted, `-` and white space rejected), colour map names before colour strings; `src/theme.js` and
`src/font-style.js`: the walk stops at a styled node that lacks the next key, fails on a missing key below an
unstyled node and on a node that is not a mapping, an empty `font-style` list contributes no code. Discharges
`colour_values`, `style_resolution`.

### S10 - Database keys and orders
`src/filetypes.js`: `$` strips to the rest (possibly empty), anything else gains `*`, non-string mapping keys add no
category level, duplicates reported in their raw form within a list and in key form across categories; `src/cli.js`
and `src/util.js`: `generate` sorted by UTF-8 byte length then bytes, `preview` categories compared name by name in
bytes. Discharges `database_entries`, `preview_order`.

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
