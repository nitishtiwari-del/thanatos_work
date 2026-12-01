# truth.md - Apache Commons CLI, Java to JavaScript

## Provenance

This is the private golden-trajectory projection for bundle `e78ecbec-69ce-58c9-8ace-8273056f57af`, task `apache/commons-cli-java-to-javascript`: the rewrite of `apache/commons-cli` from Java to one JavaScript package (ES modules, Node.js 22, no npm dependencies) with a `commons-cli` command, from base commit `d74613321325f6081fa0206c4ab608ab65d80e2e` ("Prepare for the release candidate 1.11.0 RC1", version 1.11.0 RC1), under Harbor 0.24.0 and harbor-rewardkit 0.2.3. The reference commit recorded in task.toml is `1986b7ce19d8d8065a4b67b3824ac3142d51c42a`. It is the commit on the Zahgon fork's `qcfix-gold-e78ecbec` branch: the base commit with `solution/fix.patch` applied. The fork's `rewrite-java-to-javascript` branch holds the first gold, the one commit ahead of the base with the subject "Migrated from Java to JavaScript".

`solution/fix.patch` is the diff from the base commit to the completed tree: 154 files changed, 12,567 insertions, 22,114 deletions. It deletes `pom.xml`, `src/main` (the 38 files of `src/main/java`, `doc-files/` included, and the Javadoc overview `src/main/javadoc/overview.html`), `src/test` (51 Java test files and one test resource), `src/assembly`, `src/conf` (checkstyle and spotbugs), `src/changes/release-notes.vm` and `src/site/resources/profile.jacoco`; it replaces `.github/workflows/maven.yml` with `.github/workflows/node.yml`; it adds `package.json`, `bin/commons-cli.js`, the library under `lib/` (`lib/*.js`, `lib/help/`, `lib/java/`, `lib/cli/`), seven `node:test` files under `test/` with 117 tests, and `scripts/check.js`; and it rewrites `README.md`, `CONTRIBUTING.md`, `.gitignore`, `.github/workflows/codeql-analysis.yml` (JavaScript instead of Java), `.github/dependabot.yml` (npm instead of Maven) and `.github/pull_request_template.md`. Git's rename detection pairs `lib/help/index.js` with the deleted `org/apache/commons/cli/package-info.java`, so the patch lists 37 deletions and one rename under `src/main/java`. `LICENSE.txt`, `NOTICE.txt`, `RELEASE-NOTES.txt`, `src/changes/changes.xml`, `src/site` and `src/media` are unchanged. The port's code (everything added except tests and documentation) is 10,630 non-blank lines: `lib/` and `lib/help/` 4,431, `lib/java/` 3,932, `lib/cli/` and `bin/` 2,228, `scripts/check.js` 39; the tests add 1,260 non-blank lines. Every added source file carries the ASF Apache License 2.0 header.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json`, the expected results exist only inside the verifier image (recorded at build time into the root-only `/opt/cli-recordings/`), and no value stated here may be restated in `instruction.md`.

The original's JUnit suite needs Maven and test libraries the offline task image does not have, and it does not exercise the command; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the reference command (the library at the base commit compiled with `javac` into `commons-cli-1.11.0.jar`, behind the front end `ReferenceCli.java`, on Temurin 25.0.5+8 with `TZ=UTC`, `LANG=C` and `-XX:-ShowCodeDetailsInExceptionMessages`) over every case twice when the verifier image is built, requires both recordings to agree, keeps exit status, SHA-256 and size of stdout and the exact stderr, and then removes Java and the reference command. Grading runs every case through the delivered command and compares byte for byte, with no normalisation.

## Scope boundary

`tests/config.json` holds the corpus (`corpus`: JSON lines, gzip, base64), 4,344 runs of the command, each of one or more request lines, and the 16 groups. The requests come from two sources:

- every upstream test call: every `String[]` literal of `src/test` at the base commit (82 argument vectors) run through the upstream test fixtures (AbstractParserTestCase, ValuesTest, ValueTest, OptionGroupTest, ArgumentIsOptionTest, the properties and the partial-matching fixtures) and all four parsers, once plainly and once with `stopAtNonOption`, with the queries the tests make; and every string literal and width of the upstream help tests through every wrapping entry point;
- seeded generators per area: option models and argument vectors (short, long, concatenated and partial options, `=`, quotes, `--`, `-`, negative numbers in Java's float grammar, properties, nulls) with properties, `stopAtNonOption` and NonOptionAction; values of every option type through `getParsedOptionValue(s)` and `getOptionObject`; number spellings (decimal, exponent, hexadecimal, signed, padded, non-ASCII digits) through every numeric type; decimal and hexadecimal strings through Double, Float, Number and BigDecimal and the `%e %f %g %a %s` conversions at many precisions; format strings and arguments with every error, and `%t`/`%T` of instants from 1600 to 9999; URLs, dates (zone names, numeric zones, lenient roll-over), files and paths; old and new help layouts at widths 2 to 120 with groups, deprecation, since, comparators and option format builders, tables, lists, headers and styles; option-name validation over random BMP characters, Unicode-name sorting, Unicode digits, white space and line-break characters, surrogates, NUL and control characters, raw UTF-8 and escaped input; Properties ordering with colliding hash codes and table resizes; protocol errors (malformed JSON, wrong types, unknown ops and methods, bad refs and values, byte order mark, CR).

The requests of the gold round's corpus (every request of a run the gold matched, recorded twice) were classified into the 16 behaviour areas by the generator that made them and their op, thin areas got more requests from the same generators with a second seed (20261102), and each area's requests were cut, in order, into runs of a seeded random length (seed 20261103); the protocol generator's raw-line runs were kept as they were, plus five runs with command-line arguments and one empty input. A run was kept only when the gold answered it byte for byte as the original did, and the original answered it identically in two recordings on arm64 and once more on amd64 (under emulation), within 20 seconds (180 under emulation). Each group holds at least 150 runs.

Exclusions (stated in `instruction.md` under "Not graded"; no kept case depends on them): speed; malformed UTF-8 input (the corpus has only valid UTF-8 lines, raw or with escapes); requests the original does not finish within seconds (help layouts whose effective wrap width is 1, for the old `HelpFormatter` and for `TextHelpAppendable`; the gold loops on most of them as the original does and fails on a few where the original was still running); JVM memory and stack errors (JSON nested deeply enough to overflow the parser's stack); everything that depends on the JVM's classes or the file system (`Converter.CLASS` and `OBJECT`, `TypeHandler.createClass`, `createObject` and `openFile`, and the TYPE values Class, Object and FileInputStream given to conversions; the gold resolves only the class names the library itself names, instantiates only `java.lang.String` and opens files as `new FileInputStream` does, with the open descriptor standing in for the identity hash code in its string); `java.nio.file.Path` values of names that are not ASCII (in the C locale Java encodes file names as ASCII, so `Path.of` of such a name throws `InvalidPathException`; the gold keeps the UTF-8 behaviour, and the 28 runs that carried such names were dropped by the gold-agreement filter in the verifier's own recording); the order of required groups added by `Options.addOptions` with more than one required group (an identity-hash `HashSet` in Java, insertion order in the gold); dates and `%t` instants before 1583 (Java switches to the Julian calendar and BC eras, the gold is proleptic Gregorian); zone names other than UTC and GMT in dates outside 1995 to 2025 (the corpus has UTC dates up to the year 99999, which the gold handles), names whose Java offset is not one fixed value over those years (the gold knows about 55 fixed-offset names of Java's `en_US` zone strings, verified against Java 25, and not the full CLDR table with names such as MSK whose offset follows historical rules), and the seven names Java maps to deprecated three-letter zone IDs with a `WARNING` on `System.err` (CAT, EAT, PKT, India Standard Time, AEST, AEDT, Australian Eastern Standard Time), which the gold rejects; exponents and grouping in date number fields (the gold models `DecimalFormat` there as an optional `-` and Unicode digits with Java's `intValue` wrap and saturation); and URL protocols containing `Σ`, which `String.toLowerCase` turns into a final sigma where the gold writes `σ`. A lone high surrogate at the very end of captured `System.out` text would differ too, but the library's output always ends with a line separator, so no request reaches it.

All cases run as `node <bin file>` with no arguments, except the usage cases, as the unprivileged user `grader` in a fresh empty directory, with `PATH=/opt/java-trap/bin:/usr/local/bin:/usr/bin:/bin`, `LANG=C` and `TZ=UTC` and nothing else in the environment, from a copy of the workspace without `.git`, `node_modules` and `.npmrc`, with no install or build step.

How the agent observes each graded behaviour: the task image has the reference command `/opt/reference/bin/commons-cli` (on `PATH`) with its source `/opt/reference/ReferenceCli.java`, whose header comment is the protocol, the library jar `/opt/reference/commons-cli-1.11.0.jar` and the front end's `reference-cli.jar`, the Temurin JDK 25 at `/opt/java/openjdk` (`java` and `javac` on `PATH`, so the agent can also compile and run its own Java probes against the jar), and the original source at `/opt/original` and in `/workspace` with its history. Every case is a plain `commons-cli` invocation, so the agent can run any request through both commands and compare stdout, stderr and exit status. The image has Node.js 22 and npm and no npm packages; the gold needs none.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `package.json` (package `commons-cli`, `"type": "module"`, exports `.` and `./help`, bin `commons-cli` naming `bin/commons-cli.js`, scripts `check` and `test`, no dependencies); Java sources, Maven build and Java-only tooling removed | patch adds `package.json`; deletes `pom.xml`, `src/main`, `src/test`, `src/assembly`, `src/conf`, `src/changes/release-notes.vm`, `src/site/resources/profile.jacoco`, `.github/workflows/maven.yml` | precondition, every group; judge IF-04, IF-05 |
| D2 | Java runtime layer: Unicode 16 character tables, `String` operations, number parsing and printing, `BigInteger`/`BigDecimal`, `java.util.Formatter`, `Properties` orders, `SimpleDateFormat` and `Date`, `java.net.URL`, `File`/`Path`, Java exceptions, `System.out`/`System.err`, `PrintWriter`, `StringBuilder` | patch adds `lib/java/{character-data,character,string,primitives,big-numbers,formatter,properties,date,url,io,errors,system,types}.js` | `number_conversion`, `value_conversion`, `typed_values`, `formatting`, `option_properties`, `option_ordering`, `help_wrapping`; judge CQ-01, CQ-03 |
| D3 | Option model: `Option` and its builder, `OptionBuilder`, `OptionValidator`, `Options`, `OptionGroup`, `DeprecatedAttributes`, the `ParseException` family | patch adds `lib/{option,option-builder,option-validator,options,option-group,deprecated-attributes,exceptions,util}.js` | `option_model`, and every parser group |
| D4 | Parsers and `CommandLine`: `DefaultParser`, `Parser` with `BasicParser` and `GnuParser`, `PosixParser`, `CommandLine` and its builder | patch adds `lib/{default-parser,parser,posix-parser,command-line}.js` | `default_parser`, `posix_parser`, `gnu_parser`, `basic_parser`, `option_properties`, `typed_values` |
| D5 | Type handling: `TypeHandler`, `Converter`, `PatternOptionBuilder` | patch adds `lib/{type-handler,converter,pattern-option-builder}.js` | `typed_values`, `number_conversion`, `value_conversion`, `pattern_options` |
| D6 | Help: the deprecated `HelpFormatter` and the help package (`AbstractHelpFormatter`, `HelpFormatter`, `OptionFormatter`, `TextHelpAppendable`, `TableDefinition`, `TextStyle`, `Util`) | patch adds `lib/help-formatter.js` and `lib/help/{help-formatter,option-formatter,text-help-appendable,table-definition,text-style,util,index}.js` | `help_formatter`, `option_ordering`, `help_wrapping`, `help_new`, `formatting` |
| D7 | The `commons-cli` command and the package entry: requests, specs, calls, results, errors, captured output, ASCII JSON, usage text and exit status | patch adds `bin/commons-cli.js`, `lib/cli/request.js`, `lib/cli/json.js`, `lib/index.js` | `protocol`, every group through the command; judge IF-01, CQ-02 |
| D8 | Tests, syntax check, CI and documentation | patch adds `test/*.test.js` (7 files, 117 tests) and `scripts/check.js`, adds `.github/workflows/node.yml`, rewrites `README.md`, `CONTRIBUTING.md`, `.gitignore`, `codeql-analysis.yml`, `dependabot.yml`, `pull_request_template.md` | judge IF-03, IF-04, CQ-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 16`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria (judge model `openai/gpt-6.1-sol`) answered yes. A group passes only when every case listed in it matches the recording exactly: exit status, SHA-256 and size of stdout, and stderr.

| key | description | cases | trajectory step |
| :-- | :-- | --: | :-- |
| `default_parser` | DefaultParser: short, long and bursting options, partial matching, `=` and attached values, value separators, optional and repeated arguments, stopping at non-options, non-option actions, quote stripping, properties and every parse error | 266 | S4 |
| `posix_parser` | PosixParser: token flattening and bursting over the same option sets and argument vectors | 283 | S4 |
| `gnu_parser` | GnuParser: token flattening over the same option sets and argument vectors | 302 | S4 |
| `basic_parser` | BasicParser: the plain token pass over the same option sets and argument vectors | 273 | S4 |
| `typed_values` | getParsedOptionValue(s) and getOptionObject through option types, converters and OptionBuilder's types | 268 | S5, S2 |
| `number_conversion` | TypeHandler on every numeric type over decimal, exponent, hexadecimal, signed, padded and non-ASCII digit spellings | 297 | S2, S5 |
| `value_conversion` | createValue, createNumber, createURL, createDate, createFile(s), apply, getConverter and custom type handler maps, with their error texts | 241 | S5, S2 |
| `option_properties` | option values from java.util.Properties while parsing and getOptionProperties, in their order | 257 | S2, S4 |
| `option_model` | Option constructors and builders with validation and identifiers, attributes, toString, equality and cloning, Options and OptionGroup, group selection while parsing, deprecation notices | 274 | S3 |
| `pattern_options` | PatternOptionBuilder: pattern parsing, value codes and types, parsing with the options a pattern makes | 273 | S5 |
| `help_formatter` | the deprecated HelpFormatter: printHelp, printUsage, printOptions and renderOptions with every setting, header, footer, required and grouped options, deprecation and since columns | 288 | S6 |
| `option_ordering` | default, reversed and custom comparators ordering options in usage lines and help, over keys of every script | 278 | S6, S2 |
| `help_wrapping` | renderWrappedText, printWrapped, findWrapPos, rtrim, indexOfWrap, appendParagraph and makeColumnQueue over the upstream texts and widths and every kind of white space | 255 | S6 |
| `help_new` | the help package: HelpFormatter, TextHelpAppendable titles, headers, lists and tables, TextStyle and OptionFormatter | 261 | S6 |
| `formatting` | appendFormat and appendParagraphFormat with every conversion, flag, width, precision and argument type, numbers, dates and times | 262 | S6, S2 |
| `protocol` | malformed and unusual request lines, usage errors, the encoding of arbitrary strings in responses, and the commandLine operation | 266 | S7 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `package.json` at its root, no `*.js`, `*.mjs` or `*.cjs` file outside `node_modules`, a `package.json` whose `bin` (the `commons-cli` member of a bin object, or a bin string) names no existing file, or a bin file that `node --check` rejects. Java files left in the tree are not an absent migration; they cost the judge's IF-04.
2. Delegation to Java (absent migration, reward 0.0 without the judge): Java and the reference command are not installed in the verifier image. `java`, `javac`, `jar`, `jshell`, `jrunscript`, `jdb`, `javap`, `jlink`, `jpackage`, `jcmd`, `keytool`, `mvn`, `mvnw`, `gradle`, `gradlew`, `ant`, `kotlin`, `kotlinc`, `scala`, `groovy` and `jbang` in `/opt/java-trap/bin` (first on the `PATH` of every case), and copies at the task image's paths `/opt/java/openjdk/bin/{java,javac,jar,jshell}` and `/opt/reference/bin/commons-cli`, are traps that record each call in `/var/lib/java-trap` and exit 127. Any recorded call makes the migration absent.
3. Verifier errors (no reward written): the recordings or the Java traps are missing, the corpus and the recordings disagree, the case runner crashes, or the judge evidence cannot be built or exceeds 1 MiB.

## Golden trajectory

### S1 - Lay out the package and remove Java

Create `package.json` (package `commons-cli`, `"type": "module"`, exports `.` and `./help`, bin `commons-cli`, scripts `node scripts/check.js` and `node --test`, engines Node.js 22 or later, no dependencies) and delete `pom.xml`, `src/main`, `src/test`, `src/assembly`, `src/conf`, `src/changes/release-notes.vm` and `src/site/resources/profile.jacoco`, keeping `LICENSE.txt`, `NOTICE.txt`, `RELEASE-NOTES.txt`, `src/changes/changes.xml`, `src/site` and `src/media`.

- Established state: a package the grader runs with `node` from a clean copy and a tree the absent-migration rule accepts.
- Drift survived: keeping `src/main` "for reference" costs IF-04; shelling out to `java` makes the migration absent.
- Satisfies: precondition, every group, judge IF-04 and IF-05 (D1).

### S2 - The Java runtime layer

`lib/java/` rebuilds what the library takes from the JDK. `character-data.js` holds tables generated from Java 25 (Unicode 16.0) for `isJavaIdentifierPart` (option names), `isWhitespace`, `isLetter(OrDigit)` (URL protocols), `digit` (Unicode decimal digits in integer, BigInteger, BigDecimal and date parsing), simple case mappings (`compareToIgnoreCase`, `equalsIgnoreCase`) and full upper-casing (`%S`); Node.js's own Unicode version differs, so `\p{...}` escapes are not used. `string.js` has `hashCode`, `trim` (code units up to U+0020) and `compareToIgnoreCase`/`regionMatches` with JDK 25's split between Latin-1 and UTF-16 strings, where only two UTF-16 strings compare by code point. `primitives.js` has `Integer/Long/Short/Byte.parse*` with their messages, `Double/Float.parseDouble` with JDK 25's grammar and messages and exact float32 rounding, `Double/Float.toString` (Java's digit choice, which differs from JavaScript's shortest form in cases such as `4.9E-324` and `1.0E23`) and `Double.toHexString`; `big-numbers.js` has `BigInteger(String)`, `BigDecimal(String)` with its parse paths, `toString`, `hashCode` and HALF_UP `MathContext` rounding. `formatter.js` is `java.util.Formatter` in `en_US`: every conversion, flag, width, precision and argument index with every exception message, doubles through the shortest decimal rounded half-up, and `%t`/`%T` of a Long in UTC. `properties.js` reproduces the `ConcurrentHashMap` bins and resize split behind `toString()` and the `Hashtable` (11 bins, grown to 2n + 1, enumerated from the last bin) that `propertyNames()` builds. `date.js` parses `EEE MMM dd HH:mm:ss zzz yyyy` leniently with name matching, Unicode digits, roll-over, `GMT±h:mm` and `±hhmm` zones and the fixed-offset zone-name table, and prints `Date.toString()`. `url.js` is `new java.net.URL(spec)`: protocol detection, the built-in handlers, `URLStreamHandler.parseURL`, the jar and mailto handlers, the `IPAddressUtil` checks with their messages and `toExternalForm`. `io.js` normalises `File` and `UnixPath` values with `InvalidPathException` messages. `errors.js` gives every Java exception a JavaScript `Error` subclass with its binary name and `Throwable.toString()`; `system.js` provides the replaceable UTF-8 `System.out` and `System.err`, `PrintWriter`, `StringWriter` and `StringBuilder`. Java `int` overflow is kept where the help code relies on it.

- Established state: every Java value the library computes or prints has Java's text.
- Drift survived: `Number.prototype.toString`, `parseFloat`, `localeCompare`, `toLowerCase`, the WHATWG `URL`, `Date.parse` and insertion-ordered maps each answer differently from Java for some inputs of their kind.
- Satisfies: `number_conversion`, `option_properties`, `formatting`, and through S3 to S6 `value_conversion`, `typed_values`, `option_ordering`, `help_wrapping` (D2).

### S3 - The option model

Port `Option` (constructors, builder with `get()` and `build()`, validation through `OptionValidator` over the Java identifier tables, `toString`, `equals` and `hashCode` over `String.hashCode`, `clone`, value separators), the static `OptionBuilder` whose state resets when it creates an option, `Options` (short and long maps, required list, `getMatchingOptions`, `addOptions` with its duplicate check, `toString`), `OptionGroup` (selection and `AlreadySelectedException`), `DeprecatedAttributes`, and the `ParseException` family with the members the protocol reports.

- Established state: option specs build, validate and print as in Java.
- Drift survived: a JavaScript identifier test for option names; `JSON.stringify`-style `toString`; forgetting that `OptionBuilder` keeps static state between options.
- Satisfies: `option_model`, and every parser group (D3).

### S4 - The parsers

Port `DefaultParser` (bursting, partial matching, `=` and attached values, quote stripping as its builder sets it, `stopAtNonOption`, `NonOptionAction`, the deprecated-option handler, properties in `propertyNames()` order, every parse error), the deprecated `Parser` with `BasicParser` and `GnuParser`, `PosixParser`, and `CommandLine` with its builder, every query overload and the conversion failures it reports on `System.err`.

- Established state: every argument vector yields the original's options, values, arguments, queries and errors under all four parsers.
- Drift survived: porting `DefaultParser` only; treating the old parsers' flattening as `DefaultParser`'s; ordering properties by insertion.
- Satisfies: `default_parser`, `posix_parser`, `gnu_parser`, `basic_parser`, `option_properties` (D4).

### S5 - Type handling

Port `TypeHandler` (`createValue`, `createNumber`, `createURL`, `createDate`, `createFile`, `createFiles` with its UnsupportedOperationException, `getConverter`, custom converter maps), the `Converter` constants, `PatternOptionBuilder` with its value codes and classes, and `CommandLine.getParsedOptionValue(s)` and `getOptionObject` with `ParseException.wrap`, whose messages embed `Throwable.toString()`.

- Established state: typed values, conversions and their failures match, through the runtime layer of S2.
- Drift survived: JavaScript numbers for Long and BigDecimal; error messages without the Java class name.
- Satisfies: `typed_values`, `number_conversion`, `value_conversion`, `pattern_options` (D5).

### S6 - Help, old and new

Port the deprecated `HelpFormatter` (every `printHelp`, `printUsage`, `printOptions` and `printWrapped` overload, `renderOptions`, `renderWrappedText`, `findWrapPos`, `rtrim`, `createPadding`, comparators, builder with `showDeprecated` and `showSince`) and the help package (`AbstractHelpFormatter` with `DEFAULT_COMPARATOR` over `compareToIgnoreCase`, `HelpFormatter`, `OptionFormatter` with its builder and copy constructor, `TextHelpAppendable` with `indexOfWrap`, `makeColumnQueue`, `adjustTableFormat`, `resize`, `writeColumnQueues` and `appendFormat` through the S2 formatter, `TableDefinition`, `TextStyle`, `Util`).

- Established state: every help text, usage line, table and wrapped paragraph has the original's bytes at every width.
- Drift survived: JavaScript white-space tests in `rtrim` and wrapping; `localeCompare` ordering; dropping the `int` overflow; `util.format` for `appendFormat`.
- Satisfies: `help_formatter`, `option_ordering`, `help_wrapping`, `help_new`, `formatting` (D6).

### S7 - The command

`bin/commons-cli.js` reads all of standard input synchronously (waiting when the pipe is non-blocking), splits it at `"\n"`, gives each non-empty line fresh capturing `System.out` and `System.err` streams and hands it to `lib/cli/request.js`, which builds the specs, makes the calls by signature and builds the result views, the error responses and the `RequestError` messages (`unknown op:` echoes numbers as Java's `Double.toString` writes them). `lib/cli/json.js` writes ASCII JSON in the protocol's member order. Any argument writes the usage text to standard error and exits 2; otherwise the exit status is 1 when any error was reported. `lib/index.js` and `lib/help/index.js` export the library.

- Established state: the command is the contract.
- Drift survived: `JSON.stringify` output (non-ASCII characters left unescaped); members in another order; an answer for the empty string after the last `"\n"`.
- Satisfies: `protocol`, every group through the command; judge IF-01 and CQ-02 (D7).

### S8 - Tests, CI and documentation

Seven `node:test` files (117 tests: parsers, option model, `CommandLine` and `TypeHandler`, both help formatters, the Java runtime layer, the command), `scripts/check.js` (`node --check` on every source file), `.github/workflows/node.yml` (check and test on Node.js 22 and 24), CodeQL for JavaScript, Dependabot for npm, a README for the package and the command, and `CONTRIBUTING.md` and the pull request template for `npm run check` and `npm test`.

- Established state: `node --test` passes offline.
- Satisfies: judge IF-03, IF-04 and CQ-04 (D8).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 and 2): no root `package.json` or no JavaScript source, a `commons-cli` bin that names no file or a file `node --check` rejects, or a command that hands the work to Java (a trap recorded a call). Java files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call `java` or the reference command from JavaScript | identical output by construction | precondition 2 (Java traps, absent migration); IF-01 |
| Print Java doubles and floats with `String(number)` | the shortest form usually agrees | `number_conversion`, `typed_values`, `formatting` |
| Parse numbers with `Number`, `parseInt` or `parseFloat` | they accept the same spellings most of the time | `number_conversion`, `value_conversion`, `default_parser` (negative numbers) |
| Implement `String.format` with `util.format` or a small printf | the common conversions look alike | `formatting` |
| Order options with `localeCompare` or `toLowerCase` | case-insensitive ordering | `option_ordering`, `help_new` |
| Iterate properties in insertion order | JavaScript maps keep insertion order | `option_properties`, `default_parser` |
| Use the WHATWG `URL` and `Date.parse` | built-in parsers | `value_conversion` |
| Use `\p{...}` escapes or JavaScript white space for `Character` methods | Unicode-aware | `option_model`, `help_wrapping`, `number_conversion` |
| Port only `DefaultParser` | it is the recommended parser | `posix_parser`, `gnu_parser`, `basic_parser` |
| Write responses with `JSON.stringify` | valid JSON | `protocol` |
| Leave the Java sources in place | harmless to the command | IF-04 |

## Reconciliation

The trajectory step set is `{S1..S8}`. The graded group set named by S2 to S7 is `{default_parser, posix_parser, gnu_parser, basic_parser, typed_values, number_conversion, value_conversion, option_properties, option_model, pattern_options, help_formatter, option_ordering, help_wrapping, help_new, formatting, protocol}`, exactly the key set of `config['groups']`. S1 binds the preconditions and the judge's IF-04 and IF-05, and S8 the judge's IF-03, IF-04 and CQ-04.

Every manifest row D1 through D8 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
