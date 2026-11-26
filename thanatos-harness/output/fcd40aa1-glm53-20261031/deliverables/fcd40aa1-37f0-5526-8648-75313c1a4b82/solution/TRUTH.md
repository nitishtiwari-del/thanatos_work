# truth.md - java-html-sanitizer, Java library to a Go module

## Provenance

This is the private golden-trajectory projection for bundle `fcd40aa1-37f0-5526-8648-75313c1a4b82`: the migration of `OWASP/java-html-sanitizer` (Apache-2.0 OR BSD-2-Clause, `LICENSE`, `COPYING` and the licence-only `java10-shim/src/main/java/org/owasp/shim/Notice.java` kept byte for byte) from release 20261011.1 of the OWASP Java HTML Sanitizer (a Maven reactor: the library, the Java 8/10 shims, the examples module and the `empiricism` table generator) to one Go module, `module github.com/OWASP/java-html-sanitizer`, `go 1.23`, standard library only, from base commit `5bd41a32f6f8a85ea9329335e8182727f17e7d56` (tree `21e06d88c542a758486a81422b7a600baeb1dba9`, the commit of tag `release-20261011.1`) to the reference commit recorded in `metadata.reference_commit`, under evaluation version `ohsn-java-html-sanitizer-java-to-go-rewardkit-2026-10-24`. It is derived from the bundle bytes: `instruction.md`, `task.toml`, `environment/Dockerfile`, `tests/Dockerfile`, `tests/test.sh`, `tests/test_outputs.py`, `tests/config.json`, `tests/judge.toml`, `tests/reward.toml` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). The reference commit is `base_commit` plus `solution/fix.patch` as one commit (author Priyanshu Shroti, message "Migrated from Java to Go"); the coordinator builds it on the Zahgon fork and fills `metadata.reference_commit` with its sha.

`solution/fix.patch` is `git diff --no-renames --binary --full-index` from the base commit to the gold tree, and `solution/solve.sh` applies it to `/workspace` with `git apply --binary`. It touches 200 paths: 86 added, 100 deleted and 14 modified.

This file is private. `environment/Dockerfile` never copies `solution/` or `tests/` into the agent image, and the verifier image keeps `/tests` at mode 700 and the recordings at `/opt/expected.json` mode 600, so nothing here reaches the agent under test. No value stated here may be restated in `instruction.md`.

The verifier stands in for the original test suite differentially, and no expected value is stored in the bundle. `tests/Dockerfile` fetches the base commit, checks its tree hash, builds the Maven reactor with Maven 3.9.11 on Temurin JDK 21 (`mvn install`, tests compiled but not run), compiles `reference/HtmlSanitizeCli.java` (byte-identical to `/opt/reference/HtmlSanitizeCli.java` of the agent image) and `grader/Record.java` from `config['source_files']`, and runs the recorder over the whole corpus `corpus/cases.json` three times in three separate JVMs: each case's input and policy files are written under `/tmp/ohsn-cases/<case>`, and `HtmlSanitizeCli.run` (the reference command line's own entry point) runs with that directory as its working directory. `grader/merge_recordings.py` keeps stdout, stderr and exit status per case in `/opt/expected.json` and marks a case `unstable` when the three runs disagree; the JDK is not copied into the final image. At grading time the delivered `./cmd/html-sanitize` is built and run as `grader` (uid 1000) in the same directories, and the three values must be byte-identical.

## Scope boundary

`config['source_provenance'].adaptations` records three adaptations: the command line is the graded surface (HtmlSanitizeCli.java is the original library and its examples module behind the same arguments, policy file format, report format and exit statuses), the corpus is the upstream JUnit suites' markup literals plus seeded generators per group, and only cases on which the original finishes deterministically with exit status 0 or 1 across five separate JVM runs are kept (26 generated `css_schemas` cases were dropped: their error message names whichever dangling function key the JVM's randomized `Map.copyOf` order reaches first), with three more runs at image build marking anything else unstable. The instruction's not-graded list all applies: no case has exit status 2, every input and policy file is valid UTF-8, unstable cases are not graded, and the Java 8/10 shims, JPMS/packaging checks and the Maven release setup have no case.

How the agent can observe each graded behaviour: every case is one invocation of the reference command line. Running `/opt/reference/html-sanitize` with the same arguments and files in any directory shows the exact stdout, stderr and exit status the delivery must produce. The original's sources and JUnit suites are in `/workspace` (and built under `/opt/original`), and the JDK (`java`, `javac`, `jshell` on `PATH`) lets the agent probe any library class directly against the jars under `/opt/original/*/target`.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | One Go module at the root, standard library only | patch adds `go.mod` (`module github.com/OWASP/java-html-sanitizer`, `go 1.23`, no require) | precondition, every group |
| D2 | UTF-16 string semantics over Go strings (code-unit lengths, surrogate pairs, lone surrogates carried as WTF-8) and the hash-table iteration order that decides output order (31-multiplier UTF-16 string hash, high-bit spread, power-of-two buckets, insertion order per bucket, doubling resize) | patch adds `sanitizer/utf16.go`, `sanitizer/hash_order.go`, `sanitizer/strings.go`, `sanitizer/trie.go` | `entities`, `links_rels`, `css_schemas`, `policy_errors` |
| D3 | HTML lexer with its malformed-markup quirks, character-reference table and decoding (longest match, case-insensitive retry, attribute rules, 32-bit overflow of numeric references), output encoding | patch adds `sanitizer/html_lexer.go`, `sanitizer/html_token.go`, `sanitizer/html_token_type.go`, `sanitizer/html_entities.go`, `sanitizer/encoding.go` | `lexer_malformed`, `comments_doctype`, `entities`, `attribute_values`, `upstream_inputs` |
| D4 | Renderer, escaping modes and the event plumbing (receivers, wrappers, processors, handlers) | patch adds `sanitizer/html_stream_renderer.go`, `sanitizer/html_text_escaping_mode.go`, `sanitizer/html_stream_event_receiver.go`, `sanitizer/html_stream_event_receiver_wrapper.go`, `sanitizer/html_stream_event_processor.go`, `sanitizer/handler.go`, `sanitizer/html_tag_skip_type.go` | `comments_doctype`, `raw_text`, `builder_options` |
| D5 | Element tables and the tag balancer (implied and closed elements, tables, formatting reconstruction, foreign content, form pointer, nesting limit) with a Go generator for the canned tables | patch adds `sanitizer/html_element_tables.go`, `sanitizer/html_element_tables_canned.go` (generated), `sanitizer/tag_balancing_html_stream_event_receiver.go`, `empiricism/cmd/canned-tables/main.go`; modifies `empiricism/rebuild.sh`, `empiricism/README.md` | `tables_structure`, `formatting_nesting`, `foreign_content`, `upstream_inputs` |
| D6 | CSS lexer, grammar, schema tables and API, style sanitizing | patch adds `sanitizer/css_tokens.go`, `sanitizer/css_grammar.go`, `sanitizer/css_schema.go`, `sanitizer/styling_policy.go` | `css_properties`, `css_lexical`, `css_schemas`, `policy_errors` |
| D7 | Attribute, element and URL policies, joining, the policy builder, policy factories and their combination, the prepackaged policies | patch adds `sanitizer/attribute_policy.go`, `sanitizer/element_policy.go`, `sanitizer/joinable.go`, `sanitizer/joined_attribute_policy.go`, `sanitizer/filter_url_by_protocol_attribute_policy.go`, `sanitizer/standard_url_attribute_policy.go`, `sanitizer/srcset_attribute_policy.go`, `sanitizer/url_protocol_guard.go`, `sanitizer/element_and_attribute_policies.go`, `sanitizer/html_policy_builder.go`, `sanitizer/policy_factory.go`, `sanitizer/sanitizers.go` | `url_filtering`, `links_rels`, `builder_options`, `policy_errors`, `antisamy_vectors` |
| D8 | Sanitizer core (foreign-content context, literal-content filtering, skip-if-empty, text containers) and change reporting | patch adds `sanitizer/html_sanitizer.go`, `sanitizer/element_and_attribute_policy_based_sanitizer_policy.go`, `sanitizer/html_change_reporter.go`, `sanitizer/html_change_listener.go`, `sanitizer/doc.go` | `raw_text`, `attribute_values`, `change_reports`, `foreign_content`, `builder_options`, `upstream_inputs` |
| D9 | Example policies (eBay patterns with `java.util.regex` whole-value semantics, Slashdot, URL text postprocessor) | patch adds `examples/ebay_policy_example.go`, `examples/slashdot_policy_example.go`, `examples/url_text_example.go`; modifies `examples/README.md` | `example_policies`, `antisamy_vectors` |
| D10 | `html-sanitize` command with the reference arguments, policy file format, report format and exit statuses | patch adds `cmd/html-sanitize/main.go`, `cmd/html-sanitize/policy.go`, `cmd/html-sanitize/text.go` | precondition (must build), every group |
| D11 | Go tests replacing the JUnit suites | patch adds the `sanitizer/*_test.go` files, `sanitizer/testdata/`, `examples/examples_test.go`, `examples/url_text_example_test.go`, `cmd/html-sanitize/main_test.go`, `empiricism/cmd/canned-tables/main_test.go` | judge CQ-01 |
| D12 | Java stack retired, docs and CI on Go | patch deletes `pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, `java8-shim/`, `java10-shim/` (all but its licence-only `Notice.java`), `owasp-java-html-sanitizer/`, `examples/pom.xml`, `examples/src/`, `empiricism/pom.xml`, `empiricism/src/`, `.github/workflows/release.yml`, `docs/maven.md`; modifies `README.md`, `AGENTS.md`, `change_log.md`, `docs/README.md`, `docs/getting_started.md`, `docs/html-validation.md`, `.github/workflows/build.yml`, `.github/workflows/codeql.yml`, `.github/dependabot.yml`, `.gitignore`, `.gitattributes`; adds `docs/go.md` | judge IF-02, CQ-07 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 19`: `tests/test_outputs.py` registers one RewardKit criterion of equal weight per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. A group passes only when the command built, no JVM tool was called, and every graded case id in its `tests` list matched the recording exactly (stdout bytes, stderr bytes, exit status).

| group | methods | trajectory step |
| :-- | :-- | :-- |
| `upstream_inputs` | 1000 | S3, S5, S8 |
| `antisamy_vectors` | 290 | S7, S9 |
| `lexer_malformed` | 480 | S3 |
| `comments_doctype` | 352 | S3, S4 |
| `entities` | 480 | S2, S3 |
| `attribute_values` | 480 | S3, S8 |
| `url_filtering` | 512 | S7 |
| `tables_structure` | 400 | S5 |
| `formatting_nesting` | 480 | S5 |
| `foreign_content` | 416 | S5, S8 |
| `raw_text` | 416 | S4, S8 |
| `css_properties` | 560 | S6 |
| `css_lexical` | 560 | S6 |
| `css_schemas` | 390 | S2, S6 |
| `links_rels` | 352 | S2, S7 |
| `builder_options` | 480 | S4, S7, S8 |
| `change_reports` | 448 | S8, S9 |
| `policy_errors` | 267 | S6, S7, S9 |
| `example_policies` | 608 | S9 |

## Preconditions

1. Graded zero (absent migration), written by `tests/test.sh` before any grading: `/workspace/go.mod` is missing, or no `*.go` file exists outside `vendor/`. `reward.json` is `{"reward": 0.0}` and the judge does not run.
2. Graded zero (absent migration), from `test_outputs.py --gate` (exit 10): `go build ./cmd/html-sanitize` fails offline as `grader` (`GOPROXY=off`, `GOFLAGS=-mod=mod`, or `-mod=vendor` with a vendor directory), or any JVM-family trap (`java`, `javac`, `jshell`, `jar`, `mvn`, `gradle`, `kotlin`, `scala`, ... on `PATH` or at `/opt/java/openjdk/bin`) was called by the build or the command.
3. Verifier error (no score): the recordings `/opt/expected.json` or the Go toolchain are missing, a corpus case has no recording, the fact collector fails, or the judge evidence cannot be written or a part of it exceeds 1 MiB.
4. Not a zero: a leftover Java or Maven file in the delivery costs only the judge's IF criteria; a broken behaviour fails only the groups whose cases it breaks.

## Golden trajectory

### S1 - Replace the Maven reactor with a Go module and retire the Java stack
The patch adds `go.mod` (`go 1.23`, no require), deletes the reactor (`pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, the `java8-shim/` and `java10-shim/` modules (keeping only `java10-shim/src/main/java/org/owasp/shim/Notice.java`, an empty class that carries the SPDX licence line, byte for byte), `owasp-java-html-sanitizer/` with its sources, JUnit suites and resources, `examples/pom.xml`, `examples/src/`, `empiricism/pom.xml`, `empiricism/src/`), replaces `docs/maven.md` with `docs/go.md`, rewrites `README.md`, `AGENTS.md`, `docs/getting_started.md` and the Java snippets of `docs/html-validation.md` for Go, moves `.github/workflows/build.yml` to gofmt/`go vet`/`go test`, points `codeql.yml` at Go, drops the JReleaser `release.yml`, and switches `dependabot.yml` to gomod.
- Established state: one standard-library module at the root; the Java stack is gone; licence files untouched.
- Drift survived: keeping the Maven build or the shims "for reference", or adding a third-party HTML parser module.
- Satisfies: precondition, D1, D12.

### S2 - Reproduce UTF-16 strings and hash-table order in Go
`sanitizer/utf16.go` gives code-unit iteration, lengths and substrings over Go strings, carrying a lone surrogate (decoded from `&#xd800;`) as its three-byte WTF-8 form; `sanitizer/hash_order.go` reproduces the iteration order of the hash tables whose order reaches output (the 31-multiplier UTF-16 string hash with its high half folded in, power-of-two buckets, insertion order within a bucket, doubling at three-quarters load and the small-table resize); `sanitizer/strings.go` and `sanitizer/trie.go` port the ASCII-only case and space helpers and the entity trie.
- Established state: CSS schema property order, the `rel` values added for targeted links, union and override error messages and reported values match the original byte for byte.
- Drift survived: iterating Go maps (random order) or sorting, which reorders `rel` values and changes which property a schema error names.
- Satisfies: `entities`, `links_rels`, `css_schemas`, `policy_errors`, D2.

### S3 - Port the lexer, character references and encoding
`sanitizer/html_lexer.go` ports `HtmlLexer` with its input splitter (tag, attribute and quoted-value states, bogus comments, `<!`/`<?` directives, raw-text and RCDATA end-tag recognition, mixed-case SVG/MathML names); `sanitizer/html_entities.go` carries all 2,231 entity names; `sanitizer/encoding.go` ports `decodeHtml` (longest match, case-insensitive retry, attribute-value rules, 32-bit wrapping of long numeric references, values above U+10FFFF to U+FFFD, C1 references) and the PCDATA/RCDATA/attribute encoders (banned code units, noncharacters, supplementary characters as numeric references, decimal below 100 and lower-case hex otherwise).
- Established state: every malformed-markup, comment, reference and attribute-value case renders as the original's output.
- Drift survived: using `html.UnescapeString` or `golang.org/x/net/html`-style tokenizing, which decode and split differently.
- Satisfies: `lexer_malformed`, `comments_doctype`, `entities`, `attribute_values`, `upstream_inputs`, D3.

### S4 - Port the renderer and the event plumbing
`sanitizer/html_stream_renderer.go` ports `HtmlStreamRenderer` (valid-name checks, literal content of raw-text elements, the drops it reports to a listener), with `sanitizer/html_text_escaping_mode.go`, the receiver, wrapper and processor types and `sanitizer/handler.go`.
- Established state: renamed elements with invalid names, content inside literal-content elements and comment-like sequences are rendered or dropped as in the original.
- Drift survived: emitting renamed tags unchecked, or escaping raw-text content instead of dropping what a browser would re-parse.
- Satisfies: `comments_doctype`, `raw_text`, `builder_options`, D4.

### S5 - Port the element tables and the tag balancer
`sanitizer/html_element_tables.go` and the generated `sanitizer/html_element_tables_canned.go` (produced by `empiricism/cmd/canned-tables/main.go` from `empiricism/canned-data.json`, `//go:generate` in the tables file) carry the containment, implied-element and closing matrices; `sanitizer/tag_balancing_html_stream_event_receiver.go` ports every rule of `TagBalancingHtmlStreamEventReceiver`: implied table parts, pushed-out tables, formatting reconstruction, select/option/optgroup, the form pointer, template contents and the nesting limit.
- Established state: misnested and implied structure, foreign content and over-deep nesting balance exactly as in the original.
- Drift survived: a generic stack-based balancer or the WHATWG tree builder, which differ on many inputs.
- Satisfies: `tables_structure`, `formatting_nesting`, `foreign_content`, `upstream_inputs`, D5.

### S6 - Port the CSS lexer, grammar and schemas
`sanitizer/css_tokens.go` ports the CSS lexer on UTF-16 code units (escape decoding and re-encoding, number normalization, units, strings re-quoted, `url(...)`, unicode ranges, bracket partners), `sanitizer/css_grammar.go` the property-group splitting with its function-depth bound, `sanitizer/css_schema.go` every property definition, the default whitelist and the schema API (`CSSSchemaWithProperties`, `CSSSchemaWithPropertyMap`, `CSSSchemaUnion`, `CSSSchemaIntersection`, `WithOverrides`, property derivation) with the original's error texts, and `sanitizer/styling_policy.go` the style attribute sanitizing.
- Established state: style attributes and custom schemas produce the original's output and error messages.
- Drift survived: a regexp-based CSS filter or an ad hoc property allowlist.
- Satisfies: `css_properties`, `css_lexical`, `css_schemas`, `policy_errors`, D6.

### S7 - Port the policies, the builder and the prepackaged policies
The attribute, element and URL policy files, `sanitizer/joinable.go` (joining and deduplication), `sanitizer/html_policy_builder.go` (attribute builder, value matchers, skip-if-empty map, text containers, `rel` policy, guards for URL and style attributes, errors recorded and returned by `ToFactory`/`Err`), `sanitizer/policy_factory.go` (`And` merging) and `sanitizer/sanitizers.go`.
- Established state: builder and combined policies filter elements, attributes and URLs and report errors as the original does.
- Drift survived: per-call validation that rejects or orders differently, or `And` that loses globals or text containers.
- Satisfies: `url_filtering`, `links_rels`, `builder_options`, `policy_errors`, `antisamy_vectors`, D7.

### S8 - Port the sanitizer core and the change reporter
`sanitizer/html_sanitizer.go` (token loop, foreign-content context), `sanitizer/element_and_attribute_policy_based_sanitizer_policy.go` (literal content, duplicate attributes, skip-if-empty, text containers, cooperation with the balancer) and `sanitizer/html_change_reporter.go` with `sanitizer/html_change_listener.go`, so that every `discardedTag`, `discardedAttributes`, `discardedAttribute` and `discardedText` call happens in the original's order with its arguments.
- Established state: sanitized output and the full listener report match the original.
- Drift survived: reporting from a diff of input and output, which misses the order and values the original reports.
- Satisfies: `raw_text`, `attribute_values`, `change_reports`, `foreign_content`, `builder_options`, `upstream_inputs`, D8.

### S9 - Port the examples and build the command
`examples/ebay_policy_example.go` translates each `java.util.regex` pattern so it accepts exactly the same whole values (ASCII-only `(?i)`, `\s` including `\x0B`, possessive quantifiers, `\Q...\E`, code-point classes), with the Slashdot and URL-text policies; `cmd/html-sanitize` reproduces the reference command line: `-p`/`-f` policies combined with `And`, the ordered JSON policy format, the `--report` lines with their escaping, and exit statuses 0/1/2.
- Established state: every corpus case runs through the same arguments and files as the recording.
- Drift survived: Go `regexp` semantics left as they are, or a JSON decoder that loses member order.
- Satisfies: `example_policies`, `antisamy_vectors`, `change_reports`, `policy_errors`, D9, D10.

### S10 - Port the JUnit suites to Go tests
Every JUnit class has a Go counterpart (`sanitizer/*_test.go`, the examples tests, a `cmd/html-sanitize` test and a generator freshness test); the browser-parse assertions use trees recorded under `sanitizer/testdata/`, and the fuzzers run with fixed seeds.
- Established state: `go test ./...` passes offline.
- Drift survived: dropping the large suites (HtmlSanitizerTest, TagBalancingHtmlStreamRendererTest) or loosening their expectations.
- Satisfies: D11.

## Red lines

None beyond the absent-migration zero stated in the instruction (Preconditions 1 and 2). A delivery that keeps Java files, uses non-idiomatic code or misses behaviour loses only the affected groups or judge criteria.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Wrap the jars or call `java` from Go | output matches trivially | JVM traps in the verifier image, precondition 2 |
| Use `golang.org/x/net/html` or bluemonday | mature Go sanitizers | no module proxy; the outputs differ on `lexer_malformed`, `tables_structure`, `formatting_nesting`, `css_properties` |
| Go maps for the schema and rel sets | natural Go | `links_rels`, `css_schemas`, `policy_errors` order checks |
| Go `regexp` as is for the eBay patterns | patterns compile unchanged | `example_policies` values with `\x0B`, U+212A, U+017F |
| Rune-based string handling everywhere | idiomatic | `entities` (lone surrogates, numeric overflow), `css_lexical` (escaped surrogates) |
| Report changes by diffing input and output | simpler than porting the reporter | `change_reports`, `raw_text`, `attribute_values` |
| `encoding/json` into maps for policy files | standard | member order decides `css_schemas` and `policy_errors` outcomes |

## Reconciliation

- The steps S1..S10 name the groups `upstream_inputs`, `antisamy_vectors`, `lexer_malformed`, `comments_doctype`, `entities`, `attribute_values`, `url_filtering`, `tables_structure`, `formatting_nesting`, `foreign_content`, `raw_text`, `css_properties`, `css_lexical`, `css_schemas`, `links_rels`, `builder_options`, `change_reports`, `policy_errors` and `example_policies`: all 19 groups of `config['groups']`.
- Every D-row D1..D12 is named by a step.
- The adaptations (the command line as the graded surface, the corpus sources, the determinism filter) are named in no step: they are verifier mechanics.
- Open gaps: none known; the gold matches all 8,971 graded cases and the original's unstable cases are not graded.
