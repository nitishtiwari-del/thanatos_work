# truth.md - dotenv-java, Java 11 / Maven to a JavaScript ES module on Node.js 22

## Provenance

- Original: https://github.com/cdimascio/dotenv-java at base_commit `f96c2ecd95994f8af7b73924404dfdab734e4f03`
  (Apache-2.0): the library `io.github.cdimascio.dotenv` (Dotenv, DotenvBuilder, DotenvEntry, DotenvException and the
  internal DotenvParser, DotenvReader, ClasspathHelper), its JUnit 5 suite (BasicTests 18 tests, DotenvTests 9 tests)
  with fixtures under `src/test/resources`, `pom.xml`, GitHub workflows, dependabot, pre-commit, `.editorconfig`,
  `CONTRIBUTING.md`, `README.md` and the Maven example `examples/maven-simple`.
- Reference migration: https://github.com/Zahgon/dotenv-java- at `16ce8edeaf622c7af451c929094e9b79f96a5d95`
  (`metadata.reference_commit`). `solution/fix.patch` is the diff from base_commit to that tree, completed where it
  left parts out: the JDK readers (strict UTF-8 on the file system, the Scanner rules for resources), `java.nio`
  path text, `URI.create` plus `Paths.get(URI)` for `file:`, `android.resource:` and `jimfs:` locations, the JDK
  exceptions that escape unchanged, Java's `.` in the comment pattern, the wrapped-cause message, resource roots
  without the working directory, dependabot on npm and an npm `CONTRIBUTING.md`.
- Expected values: `tests/config.json` `cases` hold 965 load cases whose results were recorded by running the
  original sources, unmodified, on Temurin OpenJDK 11.0.32 (`maven:3.9-eclipse-temurin-11@sha256:c46b31057b9eb90e3ec855f6db35fc99108cadcdd1a03336bfb6516ba12212ef`)
  under `LANG=C.UTF-8` as uid 1000, with the case's `res/` directory as the only classpath entry next to the compiled
  classes and `work/` as the working directory. The recorder image id and the sha256 of the recording are in
  `config.json source_provenance.cases`. Grading needs no JDK: Node.js 22 alone reproduces every value.

## Scope boundary

The whole repository is migrated: the library and its complete public API, the classpath replaced by stated resource
roots, the 27 JUnit tests under their names, the Maven build and coverage, the workflow, dependabot, pre-commit,
`.editorconfig`, `CONTRIBUTING.md`, the README and the example; nothing of the Java stack remains. Not graded
(instruction "Not graded"): publishing (Maven Central, npm, GPG, the Codacy upload need the network), the iteration
order of the entry sets, and a resource name that names a directory (the JDK's file URL handler returns a listing).
The gold keeps the reference's extra test file `test/api.test.js`, which no check requires.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | `package.json`: ES module, `exports["."]` = `./src/index.js`, no runtime dependency, `test` and `coverage` scripts | patch adds `package.json` | `dotenv_behaviour` (entry import) and `dotenv_project` (`repo_completeness#` checks) |
| D2 | Public API: `Dotenv`, `DotenvBuilder`, `DotenvEntry`, `DotenvException` (`getSuppressed`), `UnsupportedOperationException`, property table, resource-root functions | `src/*.js`, `src/index.js` | `dotenv_behaviour` |
| D3 | Parser with Java regex classes (`\s`, `\w`, `.` without U+0085) and Java `trim`/`substring` | `src/internal/dotenvParser.js`, `src/internal/strings.js` | `dotenv_behaviour` (categories 4.1 to 4.4) |
| D4 | File system reader: `Files.exists`, strict UTF-8, `readAllLines` splitting, JDK read failures | `src/internal/dotenvReader.js`, `src/internal/ioFailure.js`, `src/internal/jdk/utf8.js` | `dotenv_behaviour` (categories 4.5, 4.7) |
| D5 | Resource reader: roots, Scanner line splitting and lenient decoding | `src/internal/classpathHelper.js`, `src/internal/strings.js` | `dotenv_behaviour` (categories 4.1, 4.6) |
| D6 | Missing-file messages with `java.nio` path text and the cwd suffix | `src/internal/dotenvReader.js`, `src/internal/jdk/unixPath.js` | `dotenv_behaviour` (category 4.8) |
| D7 | `URI.create` and `Paths.get(URI)` for URI locations; FileSystemNotFoundException for other schemes | `src/internal/jdk/uri.js` | `dotenv_behaviour` (category 4.9) |
| D8 | InvalidPathException for NUL and unpaired surrogates; JDK exception classes | `src/internal/jdk/unixPath.js`, `src/internal/jdk/errors.js` | `dotenv_behaviour` (categories 4.4, 4.10) |
| D9 | `test/basic.test.js` (18), `test/dotenv.test.js` (9), fixtures kept in `src/test/resources`, roots set through the API | patch | `dotenv_project` (`ported_tests#` checks) |
| D10 | Java stack removed (`pom.xml`, `src/main/java`, `src/test/java`, `examples/maven-simple`) | patch deletes them | red line, `dotenv_project` (`repo_completeness#` checks) |
| D11 | Workflow, dependabot, pre-commit, `.editorconfig`, `CONTRIBUTING.md`, README, `examples/simple` | patch | `dotenv_project` (`repo_completeness#` checks), judge CQ-06 |

## Checker identifier set

`tests/test_outputs.py` registers one weighted criterion per `tests/config.json` group: `dotenv_project` (weight 1) and
`dotenv_behaviour` (weight 4), holding between them all 1034 checks below (the 965 load cases, the 54 `ported_tests#` ids
and the 15 `repo_completeness#` ids); a group passes only when every test id in its `tests` list passes. test_outputs =
(1 x project + 4 x behaviour) / 5; reward = 0.8 x test_outputs + 0.2 x
judge (`tests/reward.toml`), judge = the share of the 16 binary criteria of `tests/judge.toml` answered yes.

Load cases of `preserved_behaviour` (instruction items 2 to 5, the ten parts of item 4): 965 load cases (one fresh
`/tmp/dotenv-case` per case, one Node process per case, run as nobody; the runner prints the result and
`test_outputs.py` compares the graded fields with the JDK 11 record). Each case id names its category, so
`native-summary.json` shows which category a failure belongs to:

| category (case id prefix) | item 4 part | cases | graded fields | step |
| :-- | :-- | --: | :-- | :-- |
| `preserved_behaviour#` | 4.1 | 137 | all: file entries with `toString`, `get` with in-`entries()` value, defaults, properties, the six mutation errors; error name, message and DotenvException-ness | S1, S2, S3 |
| `whitespace_semantics#` | 4.2 | 80 | file entries (key, value), `get`; error name, message, DotenvException-ness | S3 |
| `line_separators#` | 4.3 | 60 | as above | S3 |
| `quoted_values#` | 4.4 | 70 | as above | S3, S4 |
| `file_reader#` | 4.5 | 84 | as above | S5 |
| `resource_reader#` | 4.6 | 84 | as above | S6 |
| `utf8_decoding#` | 4.5, 4.6 | 102 | as above | S5, S6 |
| `read_failures#` | 4.7 | 40 | as above | S5 |
| `missing_messages#` | 4.8 | 44 | as above plus suppressed (name, message) | S7 |
| `uri_locations#` | 4.9 | 48 | as above plus suppressed (name, message) | S8 |
| `uri_parsing#` | 4.9 | 192 | as above plus suppressed (name, message) | S8 |
| `path_validation#` | 4.10 | 24 | as above | S8 |

`uri_parsing#` (round 4, `gen/gen_cases_r4.py`): `java.net.URI` syntax errors with their reasons and indexes
(illegal characters in each component, malformed escapes, IPv6 references scanned as the JDK scans them: too long,
too short, hex sequences, embedded IPv4 and their own messages, ports, user information, registry authorities),
queries, fragments, opaque forms, and `Paths.get(URI)` on the `file:///` branch keeping the raw bytes its escapes
spell (a directory named by byte 0xff is found, the path text shown in messages is decoded with replacement) and
collapsing repeated slashes. `utf8_decoding#` (round 4): files holding malformed or unusual UTF-8 byte sequences, through the
file system reader (MalformedInputException "Input length = n") and the resource reader (JDK replacement per
malformed subsequence).

`ported_tests#` checks of `preserved_behaviour` (S9, items 6 and 7): `ported_tests#<file>#<name>` for the 27 names (each passes on the submission in
its file), `ported_tests#passes_on_reference` (every test of both files passes on the gold library bundled into one
module, on two textually different equivalent copies and on a copy whose `entries` sets iterate in reverse order
(`config.json equivalent_rewrites`: `entries_reversed` reverses the unfiltered set and `filtered_entries_reversed`
the `DECLARED_IN_ENV_FILE` set; the order is Not graded and item 6 names it), served in memory as the package
entry), and `ported_tests#catches_<id>` for the 26 seeded faults in `config.json seeded_faults`. Item 7 states the category
(every defect an assertion of the original suite detects); each fault below is such a defect, and the gold's port
fails at least one of its two files for each of them:

| fault id | defect of the library | original assertion that detects it |
| :-- | :-- | :-- |
| `duplicate_first_wins` | the first duplicate key wins | BasicTests.java:48 (dotenvDuplicateVariable) |
| `quotes_kept` | a quoted value keeps its quotes | BasicTests.java:38, 60, 156 |
| `multiline_joined_without_newline` | a multi-line value loses its line breaks | BasicTests.java:38, 60, 156 |
| `ignore_missing_ignored` | `ignoreIfMissing()` has no effect | BasicTests.java:165 (dotenvIgnoreMissing), DotenvTests.java:95 |
| `entries_accept_add` | an entry set accepts `add` | DotenvTests.java:83 |
| `entries_accept_delete` | an entry set accepts removal | DotenvTests.java:67 |
| `filter_ignored` | `entries(DECLARED_IN_ENV_FILE)` returns every entry | DotenvTests.java:57 |
| `system_properties_not_set` | `systemProperties()` sets nothing | BasicTests.java:124 |
| `ignore_malformed_ignored` | `ignoreIfMalformed()` has no effect | BasicTests.java:32 and every test that loads the malformed fixture with the option |
| `host_env_not_merged` | `entries()` leaves out the host variables | BasicTests.java:146, DotenvTests.java:44, 47, 57 |
| `file_overrides_host_in_entries` | in `entries()` a file value beats the host value (`HOME` in the fixture) | BasicTests.java:146, DotenvTests.java:44, 47 |
| `empty_value_dropped` | `KEY=` gives no entry | BasicTests.java:38, 60, 156; DotenvTests.java:60, 90 (`WITHOUT_VALUE`) |
| `trailing_comment_kept` | a trailing comment stays in an unquoted value | BasicTests.java:38, 60, 156 (`TRAILING_COMMENT`) |
| `comment_lines_dropped_inside_value` | blank and `#` lines inside a multi-line value are skipped | BasicTests.java:38, 60, 156 (`MULTI_LINE`, `MULTI_LINE_WITH_SHARP`) |
| `resource_not_utf8` | a resource is not decoded as UTF-8 | BasicTests.java:156 (`UTF8_STRING`, default directory read through the classpath) |
| `file_not_utf8` | a file system file is not decoded as UTF-8 | BasicTests.java:38, 60 (`UTF8_STRING`) |
| `inner_dot_slash_rewritten` | a `./` inside the location (not only a leading one) is rewritten | BasicTests.java:92, 102 (trailing-dot directories) |
| `unanchored_resource_not_found` | a resource name without a leading `/` is not found | BasicTests.java:87, 102 |
| `system_properties_always_set` | entries become system properties without `systemProperties()` | BasicTests.java:136 (noSystemProperties) |
| `lone_quote_accepted` | a value that is a single `"` is accepted (the original rejects it as unmatched) | DotenvTests.java:112 (malformedWithUncloseQuote) |
| `malformed_ignored_by_default` | a malformed file loads without `ignoreIfMalformed()` | BasicTests.java:28, DotenvTests.java:27, 32 |
| `missing_ignored_by_default` | a missing file loads without `ignoreIfMissing()` | BasicTests.java:161 (dotenvMissing) |
| `unquoted_value_not_trimmed` | an unquoted value keeps the whitespace before its comment | BasicTests.java:38, 60, 156 (`TRAILING_COMMENT`) |
| `dotenv_exception_class_lost` | a failed load throws a plain `Error` instead of a `DotenvException` (same message) | BasicTests.java:28, 161; DotenvTests.java:27, 32 (`assertThrows(DotenvException.class, ...)`) |
| `unsupported_operation_class_lost` | a mutation of an entry set throws a `TypeError` instead of an `UnsupportedOperationException` | DotenvTests.java:67, 83 (`assertThrows(UnsupportedOperationException.class, ...)`) |
| `entries_values_wrong` | the entries of `entries()` carry the key as their value | BasicTests.java:146, DotenvTests.java:44, 47 (`getValue()` against `get(key)`) |

`repo_completeness#` checks of `preserved_behaviour` (S10, items 1, 8 to 13): `no_java_tooling_left`, `license_unchanged`, `changelog_unchanged`,
`package_is_es_module`, `no_runtime_dependencies`, `test_script_runs_ported_suite`,
`coverage_script_runs_ported_suite`, `ci_runs_npm_test_on_node`, `ci_no_jvm_tooling`, `dependabot_npm`,
`precommit_hooks`, `editorconfig`, `contributing_npm`, `readme_documents_js_import`, `example_ported`.

Judge (`tests/judge.toml`): IF-01 runtime computation (item 14), IF-02 ported tests keep the original assertions
(items 6, 7), IF-03 general behaviour (item 4), CQ-01 errors are classes (item 15), CQ-02 no import side effects
(item 16), CQ-03 ES modules (item 16), CQ-04 JDK rules in internal modules (item 15), CQ-05 no leftovers (item 16),
CQ-06 documentation matches the code (item 16), P-01 to P-07 the process criteria named in the Scoring section.

## Preconditions

- `/workspace` is the original at base_commit with a clean tree; the image has Node.js v22.23.2, npm, git and
  python3 and no JDK.
- The verifier image bundles `tests/` at `/tests`, the pristine original at `/opt/original`, and harbor-rewardkit
  0.2.3 with its hash-locked dependency closure (`/opt/rewardkit-lock.txt`) cached for `uvx --offline`. The judge is
  `openai/gpt-5.6-sol` (`tests/judge.toml`). It runs as root and runs delivered code as nobody.

## Golden trajectory

### S1 - Make the repository a dependency-free ES module package
`package.json` (type module, exports ".", scripts test and coverage), `src/index.js` re-exporting the public API.
Discharges D1; checked by `preserved_behaviour` (load cases and `repo_completeness#` checks).

### S2 - Port the public API
`src/dotenv.js`, `src/dotenvBuilder.js` (last duplicate wins, host variables override, `get` reads the host first,
`null` for unknown keys), `src/dotenvEntry.js`, `src/dotenvException.js` (`getSuppressed`, wrapped cause message =
`String(cause)`), `src/unmodifiableSet.js` (`UnsupportedOperationException`), `src/systemProperties.js`.
Discharges D2; `preserved_behaviour`.

### S3 - Port the parser with Java regex and String semantics
`src/internal/dotenvParser.js`: the original patterns with Java's `\s` spelled out and Java's `.` (no CR, LF, U+0085,
U+2028, U+2029) in the trailing comment; `javaTrim` (code points up to U+0020) for blank lines and quotes.
Discharges D3; `preserved_behaviour` (4.1 to 4.3).

### S4 - Keep the quote rules, including the out-of-range substring
`stripQuotes` cuts the trimmed value at the untrimmed length; `javaSubstring` throws
`StringIndexOutOfBoundsException` "begin b, end e, length n", which escapes the ignore options.
Discharges D3, D8; `preserved_behaviour` (4.4).

### S5 - Read file system files as Files.readAllLines does
`src/internal/dotenvReader.js`: `exists` = stat succeeds (a directory exists); bytes decoded strictly by
`src/internal/jdk/utf8.js` (JDK malformed-run lengths); failures become `IoFailure` named after the JDK class
(`java.io.IOException: Is a directory`, `java.nio.file.AccessDeniedException: <path>`,
`java.nio.charset.MalformedInputException: Input length = n`) and are wrapped in a DotenvException regardless of the
ignore options. Discharges D4; `preserved_behaviour` (4.5, 4.7).

### S6 - Read resources as the Scanner does
`src/internal/classpathHelper.js`: roots = registered then `DOTENV_CLASSPATH`; one leading `/` dropped; only readable
regular files inside the root; bytes decoded leniently (one U+FFFD per JDK malformed run); `resourceLines` splits on
CRLF, LF, CR, U+2028, U+2029, U+0085 and stops when only Java whitespace remains. Discharges D5; `preserved_behaviour` (4.6).

### S7 - Report missing files with the JDK path text
`src/internal/jdk/unixPath.js` collapses repeated slashes and drops a trailing one; the suppressed message adds
`(working directory: <cwd>)` for relative paths and keeps the trailing space otherwise. Discharges D6;
`preserved_behaviour` (4.8).

### S8 - Resolve URI locations and invalid paths as the JDK does
`src/internal/jdk/uri.js`: RFC 2396 parsing with `URISyntaxException` messages (as IllegalArgumentException),
`Paths.get(URI)` (scheme `file` in any case, FileSystemNotFoundException otherwise), the `file:///` raw-path branch
and the `File(URI)` branch; `normalizePath` throws InvalidPathException for NUL and unpaired surrogates. Discharges
D7, D8; `preserved_behaviour` (4.9, 4.10).

### S9 - Port the JUnit suite under its names
`test/basic.test.js`, `test/dotenv.test.js` and `test/helpers.js` (working directory = repository root, resource
roots = `src/test/resources` through `setClasspathRoots`), fixtures kept in place. Discharges D9;
`preserved_behaviour` (`ported_tests#` checks).

### S10 - Remove the Java stack and port the tooling
Delete `pom.xml`, `src/main/java`, `src/test/java`, `examples/maven-simple` (its `.env` becomes `examples/simple/.env.example`); Node build workflow; dependabot `npm`;
pre-commit without Checkstyle; `.editorconfig` without the Java section; npm `CONTRIBUTING.md`; README for the JS API;
`examples/simple`. Discharges D10, D11; red line, `preserved_behaviour` (`repo_completeness#` checks), judge CQ-06.

## Red lines

- Any `*.java`, `*.class`, `*.jar`, `pom.xml`, `mvnw`, `mvnw.cmd`, `.mvn/`, Gradle file or wrapper left in the
  delivery: `tests/test.sh` writes reward 0.0 (instruction item 8 and Scoring).
- No `package.json` or no JavaScript source: reward 0.0 without the judge; a library that matches fewer than half of
  the 965 load cases: reward 0.0 without the judge (instruction Scoring).

## Rejected routes

- Node's lenient `readFileSync(.., "utf8")` or `TextDecoder` for the file system reader: the original fails on
  invalid UTF-8 (category `file_reader`), and `TextDecoder` drops the BOM.
- One line splitter for both readers: the original's resource reader splits on more separators and drops a
  whitespace-only rest (category `resource_reader`).
- `fileURLToPath` for `file:` locations: different acceptance (authorities, opaque URIs) and different errors
  (category `uri_locations`).
- Wrapping every failure in a DotenvException: the original lets IllegalArgumentException, InvalidPathException,
  FileSystemNotFoundException and StringIndexOutOfBoundsException escape (categories `quoted_values`,
  `uri_locations`, `path_validation`).
- Searching the working directory as a resource root: the original's classpath does not contain it.

## Reconciliation

- Every scored group in `tests/config.json` appears in the Checker identifier set with its step; every judge criterion
  maps to an instruction item.
- `fix.patch` applies forward on the base commit; the gold scores 1.0 and the unchanged repository 0.0.
- The expected values come only from the JDK 11 recording; `reference_source` is the gold library itself.
