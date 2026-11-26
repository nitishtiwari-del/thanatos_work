# truth.md - html2text, Rust to Java

## Provenance

This is the private golden-trajectory projection for the bundle `jugglerchris/rust-html2text-rust-to-java`: the rewrite of `jugglerchris/rust-html2text` (html2text 0.17.4, MIT, Chris Emerson) from Rust to one Java 21 Maven project with an `html2text` command, under Harbor 0.24.0 / harbor-rewardkit 0.2.3. The base commit is `3164eb0d303b63fe66848bd7842e93ac31078ae5` ("Update Cargo.lock.", the 0.17.4 tree), fetched from the upstream clone URL. The reference commit is `19e89d3d75fdd6e306f8a3288f21331abdeccd2a` (`metadata.reference_commit` in `task.toml`): the base commit with `solution/fix.patch` applied, one commit "Migrated from Rust to Java" (vineetsingh577 <vineet.singh@ethara.ai>), published by the coordinator on branch `postrun-gold-879aa569` of the fork `Zahgon/rust-html2text`. The Docker builds fetch only the base commit, and the gold travels as `solution/fix.patch`.

`solution/fix.patch` is a unified git diff from the base commit to the completed reference tree: 102 files, +18,398 / −16,541.

- It deletes `Cargo.toml`, `Cargo.lock`, `rust.yml`, `.circleci/config.yml`, `.github/workflows/jekyll-gh-pages.yml`, `benches/tables.rs`, `examples/html2term.rs`, every Rust file under `src/` (`lib.rs`, `tests.rs`, `css.rs`, `css/parser.rs`, `css/types.rs`, `render/mod.rs`, `render/text_renderer.rs`, `markup5ever_rcdom.rs`, `macros.rs`, `ansi_colours.rs`), `html2text-cli/` (3 files), `html2text-web-demo/` (6 files) and `pages/` (6 files).
- It adds `pom.xml` (Java 21, junit-jupiter 5.11.4 in test scope, no other dependency), the launcher `bin/html2text` (runs `target/html2text.jar`), the Java sources under `src/main/java/io/github/jugglerchris/html2text/` (the root package with `Html2Text`, `Config`, `RenderTree`, `RenderNode`, `DomToRenderTree`, `TreeMapReduce`, `HtmlContext`, `Html2TextException`, `RustPanic`, `Usize`, `Colour`, `WhiteSpace`, `ImageRenderMode`; packages `render/`, `css/`, `dom/`, `html5/`, `unicode/`, `json/`, `cli/`), two resources (the named character references and the unicode-width tables), and JUnit 5 tests under `src/test/java/` (`UpstreamTest`, one method per upstream test with three resource texts, `CssParserTest`, `HtmlParserTest` with `DomDump`, `JsonTest`, `MainTest`).
- It rewrites `README.md` (the Java library, the command and Maven), `.github/workflows/ci.yml` (Maven build, test and a command smoke test) and `.github/dependabot.yml` (maven and github-actions).
- `LICENSE`, `CHANGELOG.md` and `.gitignore` are unchanged. Ported files keep their licence header: MIT, Chris Emerson for html2text code; html5ever's MIT/Apache header on the parser; unicode-width's on the width code; serde_json's and zmij's on the JSON code.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json`, the expected results exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's tests are Rust tests the Java delivery cannot run, and they do not exercise the command; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the reference command (a release build of `reference-cli/src/main.rs`, the library at the base commit with its `css` feature behind the JSON-lines front end, with the dependency versions of its `Cargo.lock`: html5ever 0.40.1, tendril 0.5.1, unicode-width 0.2.2, nom 8.0.0, argparse 0.2.2, termion 4.0.6, serde_json 1.0.154 with `preserve_order`) over every case twice when the verifier image is built, requires the two recordings to agree, keeps exit status, the SHA-256 and size of stdout and the exact stderr, and then removes the reference command. `--measure` builds the delivery offline as the unprivileged `grader` user and runs every case through the delivered `bin/html2text`, also as `grader`, in a fresh directory, and compares byte for byte with no normalisation.

The gold was checked before the bundle was built: 0 differences in stdout, stderr and exit status over the gold round's 2,141 runs (4,784 requests) against the reference; its HTML parser against a Rust DOM-dump oracle of html5ever on about 370,000 documents, and its JSON module against serde_json on about 330,000 lines, both with 0 differences; `mvn -o test` runs 185 tests with no failure.

## Scope boundary

`config['source_provenance']` records how the corpus was made. Requests come from two sources:

- every conversion the upstream test suite makes, logged as protocol requests by an instrumented copy of the original whose `Config` records each call, from an offline run of `cargo test --lib --features css` (173 tests pass, 255 calls, 253 distinct); tests that use custom decorators, XHTML or `css_ext` cannot be expressed in the protocol and are not logged;
- seeded generators (seed 20261103) over every op, member, step value and colour map: wrapping and whitespace, Unicode width families (CJK, emoji and ZWJ sequences, regional indicators, combining marks, controls, soft hyphen, zero-width characters), string-width against character-width paths, tables with every colspan and rowspan spelling, rowspan overhangs with borders off, raw mode and fences, tag soup across the special elements, entities, comments and doctypes, ill-formed UTF-8 and BOMs in `html_bytes` and at the parser's 4,096-byte read boundaries, CSS selectors, declarations, at-rules and malformed sheets including the inputs on which the parser panics, cascades of agent, user and author origins with `!important` and specificity, `::before`/`::after`, ordered-list starts at the integer extremes, links, fragments, images in every `empty_img_mode`, annotations and both colour maps, random step combinations and the `parse` op, more than 70 argument sets of the cli program, JSON syntax errors at many positions, number forms, duplicate members, wrong member types, raw standard input with invalid UTF-8, BOM and CR, and command-line arguments to the command itself.

A run is one invocation of the command with one to a few request lines (or raw bytes on standard input, or command-line arguments). A run is kept only when both recordings agree, the reference exits 0, 1 or 2 within the time limit, and the gold matches it byte for byte (the gold-agreement filter), and the reference built for amd64 records the same result as on arm64. Of 3,439 generated runs, 17 were dropped:
- 14 repeated the arguments and standard input of an earlier run (in `cli_program` and `protocol`), and only the first is kept;
- on 2 the reference does not finish within the 120-second recording limit (a `max_wrap_width` 0 configuration, and one run of the cli program with colour on a table);
- 1 is a rowspan table with borders, on which the reference panics with a byte-index message that the gold does not reproduce.

Each run belongs to exactly one group, and the 14 groups list 182 to 341 runs each (3,422 in all). All runs use `LANG=C.UTF-8`, `TZ=UTC`, argv[0] `html2text` and a standard input that is not a terminal. The grader builds the delivery within 1,200 seconds and runs four cases at a time with a limit of 60 seconds per run; once 2,400 seconds have passed, the runs not started yet count as timed out. `instruction.md` states these limits.

Excluded, and stated as not graded or outside the protocol in `instruction.md`:

- the `css_ext` (syntax highlighting, `x-raw-dom`) and `xml` features, `RcDom` serialisation and the `RenderTree` debug dump (the cli program's `--show-dom`, `--show-render` and `--syntax`, which the reference treats as unknown options), the interactive `html2term` example, the WASM web demo and its pages site;
- custom decorators and colour-map closures, which are Rust closures; the two named colour maps stand in;
- requests that do not finish, run out of memory or overflow the stack (the reference runs requests on a 512 MiB stack; the gold uses a 1 GiB thread stack), and speed within the stated limits;
- panics whose messages carry run-time details such as slice bounds, which the gold could only reach at theoretical renderer sites. The one generated run that reached such a site was dropped (see above), and none remains in the corpus;
- allocations beyond 2^31 elements, and lone surrogates, which cannot reach the library through the protocol.

How the agent observes each graded behaviour: the task image has the reference command `/opt/reference/bin/html2text` (prebuilt) with its source `/opt/reference/src/{main.rs,Cargo.toml,Cargo.lock}`, and the original source at `/opt/original` and `/workspace`, including `html2text-cli/src/main.rs` (the cli program, its argparse options and `default_colour_map`) and `src/tests.rs` (the test colour map). Every case is a plain `html2text` invocation, so the agent can run any request through the reference and its own command and compare stdout, stderr and exit status. The crate behaviour the contract names is observable through the reference: html5ever's trees through the rendered text and `parsed_style`, unicode-width through wrapping and table padding, serde_json through error messages and serialisation, argparse through the cli op.

The task image also holds jsoup 1.21.2 in `/opt/m2`, as the instruction allows for HTML parsing. The gold does not use it: it ports html5ever exactly, because jsoup's tree construction and its byte decoding differ from html5ever's and tendril's on malformed markup and ill-formed bytes, which the `html_parsing` and `byte_input` groups reach most directly (generated documents in other groups are not always well formed either). Using jsoup is a fair route that costs those groups, not a rule violation.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `pom.xml` (Java 21, JUnit Jupiter in test scope), executable `bin/html2text`, Rust manifests, sources and tooling removed | patch adds `pom.xml`, `bin/html2text`; deletes `Cargo.toml`, `Cargo.lock`, `rust.yml`, `src/*.rs`, `html2text-cli/`, `html2text-web-demo/`, `pages/`, `benches/`, `examples/`, `.circleci/` | precondition, every group; judge IF-01, IF-04, IF-05 |
| D2 | HTML parser: html5ever tokenizer and tree builder (all insertion modes, foreign content, adoption agency, foster parenting, quirks), RcDom sink, tendril lossy decoding with its 4,096-byte chunks and BOM dropping, named character references | patch adds `html5/{BufferQueue,CharRef,HtmlParser,Tokenizer,TreeBuilder}.java`, `dom/*`, `html5/entities.txt` | `html_parsing`, `byte_input`, `tables`, `css_cascade` |
| D3 | Unicode widths of unicode-width 0.2.2 (character width and string width with emoji, ZWJ, variation selector and regional indicator rules) and Rust text semantics (White_Space, UTF-8 byte lengths, integer parsing, `usize` wrapping) | patch adds `unicode/{UnicodeWidth,Chars}.java`, `unicode/width-tables.txt`, `Usize.java` | `unicode_width`, `wrapping`, `tables`, `links_images` |
| D4 | CSS parser with nom's semantics, selectors, specificity, origins and `!important`, computed styles, panics where the original panics | patch adds `css/{CssParser,Selector,Specificity,StyleData,ComputedStyle,WithSpec}.java`, `WhiteSpace.java`, `RustPanic.java` | `css_parsing`, `css_cascade` |
| D5 | DOM to render tree and the text renderer: wrapping, pre and pre-wrap, tables with colspan, rowspan and borders, lists, block quotes, headers, links and footnotes, images, fragments | patch adds `DomToRenderTree`, `RenderTree`, `RenderNode`, `TreeMapReduce`, `HtmlContext`, `render/{SubRenderer,WrappedBlock,RenderLine,BorderHoriz,TextRenderer,TaggedLine,TaggedLineElement,TaggedString,RenderOptions}.java` | `wrapping`, `tables`, `table_rowspan`, `lists_blocks`, `links_images` |
| D6 | `Config` builder and API functions, decorators (plain, trivial, rich), annotations, colours, `Html2TextException` | patch adds `Config`, `Html2Text`, `Html2TextException`, `ImageRenderMode`, `Colour`, `render/{TextDecorator,PlainDecorator,TrivialDecorator,RichDecorator,RichAnnotation,Unit}.java` | `config_options`, `rich_output` |
| D7 | serde_json-compatible JSON: parser with serde_json's error texts, line and column, number classification, zmij float formatting, compact writer with its escaping | patch adds `json/{Json,Parser,JsonNumber,JsonException,Zmij}.java` | `protocol` |
| D8 | The command: JSON-lines front end, request validation and messages, colour maps, LINES, argparse 0.2.2 port and the html2text-cli program with termion sequences | patch adds `cli/{Main,CliProgram,ArgumentParser,Utf8}.java` | `protocol`, `cli_program`, `rich_output`, every group through the command |
| D9 | JUnit tests, README and CI for Maven | patch adds `src/test/java/...`; rewrites `README.md`, `.github/workflows/ci.yml`, `.github/dependabot.yml` | judge IF-03, IF-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 14`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria (IF-01..IF-05, CQ-01..CQ-07, P-01..P-08; judge `openai/gpt-6.1-sol`) answered yes. A group passes only when every case listed in its `tests` matches the recording exactly (exit status, SHA-256 and size of stdout, stderr).

| group | cases | trajectory step |
| :-- | --: | :-- |
| `wrapping` | 341 | S5 |
| `unicode_width` | 211 | S3 |
| `tables` | 200 | S5 |
| `table_rowspan` | 208 | S5 |
| `html_parsing` | 182 | S2 |
| `byte_input` | 288 | S2 |
| `css_parsing` | 238 | S4 |
| `css_cascade` | 286 | S4 |
| `lists_blocks` | 258 | S5 |
| `links_images` | 238 | S5 |
| `rich_output` | 183 | S6 |
| `config_options` | 251 | S6 |
| `cli_program` | 270 | S7 |
| `protocol` | 268 | S7 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `pom.xml` at its root or no `*.java` file outside `target/`. Rust files left in the tree are not an absent migration; they cost the judge's IF-04.
2. Build: `mvn -o -q -DskipTests package` of a copy without `.git` and `target/`, as `grader` (uid 1001) with its own offline Maven local repository copied from `/opt/m2`. If it fails, or leaves no executable `bin/html2text`, `--measure` reports an absent migration and `test.sh` writes `{"reward": 0.0}` without the judge (stated in the instruction).
3. Delegation (absent migration, reward 0.0 without the judge): the reference command and the Rust toolchain are not installed in the verifier image. `cargo`, `rustc`, `rustup` and `rustdoc` traps sit first on the `PATH` of the build and of every case, and `/opt/reference/bin/html2text` is a trap; each call is recorded in `/var/lib/h2t-trap` (mode 1733). ELF executables found in the delivered tree are replaced by traps in the grader's copy. Any recorded call makes the migration absent.
4. Verifier errors (no reward written): the recordings are missing, the two build-time recordings disagreed (the verifier image build fails), the JDK, Maven or the traps are missing, the corpus and recordings disagree, the case runner crashes, or the judge evidence cannot be built. A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Lay out the Maven project and remove Rust

Create `pom.xml` (Java 21, JUnit Jupiter in test scope, a jar named for the launcher) and `bin/html2text` (`java -jar target/html2text.jar`), and delete the Rust manifests, sources, the cli crate, the web demo, the pages site with its workflow, benches, examples and CircleCI.

- Established state: a project the grader builds offline and a tree the absent-migration rule accepts.
- Drift survived: keeping `src/*.rs` or `html2text-cli/` "for reference" costs IF-04; a launcher that runs `cargo` or the reference command makes the migration absent.
- Satisfies: precondition, every group, judge IF-01, IF-04, IF-05 (D1).

### S2 - The HTML parser

Port html5ever 0.40.1 and the RcDom sink: the tokenizer with its character-reference states and the 2,231 named references, every tree-builder insertion mode, foreign content, the adoption agency and foster parenting, the doctype quirks lists, and tendril's lossy UTF-8 decoding with its 4,096-byte read chunks and the U+FEFF dropped at the start of each decoded piece. The alternative the instruction allows, jsoup, builds different trees from misnested and table markup and decodes bytes differently.

- Established state: every document, however malformed, yields the original's DOM.
- Drift survived: jsoup's tree construction and charset handling; a parser that decodes the whole input at once instead of per chunk; NUL and CR LF handling in the tokenizer.
- Satisfies: `html_parsing`, `byte_input`, and the parse-dependent cases of `tables` and `css_cascade` (D2).

### S3 - Unicode widths and Rust text semantics

Generate the unicode-width 0.2.2 tables (Unicode 17) and port both measures the library uses: `UnicodeWidthChar::width` (with `None` for controls) and `UnicodeWidthStr::width`, whose sequence rules (emoji presentation, ZWJ, variation selectors, regional indicators, ligatures) give different results from summing characters. Port Rust's `char::is_whitespace`, `trim` and `split_whitespace`, UTF-8 byte lengths where the original uses `len()`, integer parsing with a leading `+`, and `usize` arithmetic with release-build wrapping.

- Established state: every width, wrap point and padding equals the original's.
- Drift survived: `Character.isWhitespace` and `String.strip` differ from Rust's White_Space; East Asian Width or `wcwidth` heuristics; summing character widths where the original measures a string.
- Satisfies: `unicode_width`, `wrapping`, and the width-dependent cases of `tables` and `links_images` (D3).

### S4 - CSS parser and cascade

Port `src/css/parser.rs` with nom 8's semantics (which `alt` branch wins, `many0` and `separated_list0`, where a failed parse leaves the input) and `src/css.rs`: selectors with child and descendant combinators, attributes and `nth-child`, specificity, agent, user and author origins with `!important`, `display`, `white-space`, colours, `content` in `::before` and `::after`, zero-height overflow hiding, and the panics the original raises with Rust's messages (`unwrap` on `None`, `i32` overflow in `nth-child`).

- Established state: `parsed_style` output and every cascaded style equal the original's.
- Drift survived: a spec-conforming CSS tokenizer recovers from errors where nom stops; spec cascade order instead of the library's origin handling.
- Satisfies: `css_parsing`, `css_cascade` (D4).

### S5 - Render tree, renderer and tables

Port `dom_to_render_tree` and `text_renderer.rs`: block and inline layout, word wrapping with minimum and maximum widths, `pre` and `pre-wrap`, tabs, padding and width overflow, tables with colspan and rowspan (including the overhang, raw-mode, fence and no-border paths), list numbering at the integer extremes, block quotes, headers, superscripts, links with footnotes and fragments, images in every mode, and SVG titles.

- Established state: the same lines for every tree and width, including `TooNarrow` where the original fails.
- Drift survived: Java `int` arithmetic for `usize` values; `Integer.parseInt` for colspan, rowspan and `start`; re-deriving table layout from HTML instead of porting the original's algorithm and its defects.
- Satisfies: `wrapping`, `tables`, `table_rowspan`, `lists_blocks`, `links_images` (D5).

### S6 - Configuration, API and decorators

Port `Config` with every builder method, the constructors `plain`, `plain_no_decorate`, `rich` and `with_decorator`, the API functions, the plain, trivial and rich decorators, rich annotations with colours, and `coloured` output.

- Established state: every step combination and render call answers as in the original.
- Drift survived: steps applied as a set instead of in order, so a repeated step no longer ends with its last value; annotations listed innermost first.
- Satisfies: `config_options`, `rich_output` (D6).

### S7 - The command

Write the JSON-lines front end per `reference-cli/src/main.rs`: lossy decoding of standard input, members read in the documented order, the `RequestError` messages, a serde_json-compatible parser and writer (error texts with line and column, which numbers are `u64`, the echo of an unknown op through serde_json's `Display`, compact output with its escaping), the two colour maps, LINES, `Panic` with Rust's messages, and the cli op: an argparse 0.2.2 port with its usage, help and error texts and the order its checks run in, the html2text-cli program with termion's sequences, and the exit statuses.

- Established state: the command is the contract.
- Drift survived: a generic JSON parser's messages; Java's float printing; GNU-style option parsing; Java exception messages in place of Rust panic messages.
- Satisfies: `protocol`, `cli_program`, every group through the command (D7, D8).

### S8 - Tests, README and CI

Port the upstream tests to JUnit 5 (`UpstreamTest`, one method per upstream test with the original's inputs and configurations), add parser, CSS, JSON and command tests, rewrite `README.md` for the Java library, the command and Maven, and the CI workflow to build, test and smoke-test with Maven.

- Established state: `mvn -o test` passes offline.
- Satisfies: judge IF-03, IF-04 (D9).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `pom.xml` or no Java source, a project that does not build or leaves no executable `bin/html2text`, or a command that hands the work to the reference command or the Rust toolchain (a trap recorded a call). Rust files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call the reference command or `cargo` from Java | identical output by construction | precondition 3 (traps, absent migration); IF-01 |
| Build the DOM with jsoup | allowed by the instruction, a mature HTML5 parser | `html_parsing`, `byte_input`, `tables`, `css_cascade` |
| Width from `Character` properties, East Asian Width or a `wcwidth` port | close for CJK text | `unicode_width`, `wrapping`, `tables`, `links_images` |
| Java whitespace, `trim`/`strip` and `Integer.parseInt` | natural in Java | `wrapping`, `lists_blocks`, `tables`, `table_rowspan` |
| A spec-conforming CSS parser and cascade | it is how browsers work | `css_parsing`, `css_cascade` |
| Re-derive table layout instead of porting it | tables look simple | `tables`, `table_rowspan` |
| A generic JSON reader and writer with its own messages | JSON is JSON | `protocol` |
| Hand-written option parsing and usage text | the cli program has few options | `cli_program` |
| Catch every exception and report Java's message | no crash | `protocol`, `css_parsing`, `cli_program` (Rust panic messages) |

## Reconciliation

The trajectory step set is `{S1..S8}`. The graded group set named by S2-S7 is `{wrapping, unicode_width, tables, table_rowspan, html_parsing, byte_input, css_parsing, css_cascade, lists_blocks, links_images, rich_output, config_options, cli_program, protocol}`, exactly the key set of `config['groups']`. S1 binds the preconditions and the judge's IF-01, IF-04 and IF-05; S8 binds IF-03 and IF-04.

Every manifest row D1 through D9 is named by at least one step: D1 by S1, D2 by S2, D3 by S3, D4 by S4, D5 by S5, D6 by S6, D7 and D8 by S7, D9 by S8.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
