# truth.md - fast-xml-parser, JavaScript to Java

## Provenance

This is the private golden-trajectory projection for bundle `ffc529e0-a0e1-524d-9d60-231b46ec9252`, task `NaturalIntelligence/fast-xml-parser-javascript-to-java`: the rewrite of `naturalintelligence/fast-xml-parser` from JavaScript to one Java 21 Maven module with a `fast-xml-parser` command, from base commit `80e88a848b073fd630bc181291a24922c6d1e839` (the commit "5.11.2", which carries no tag of its own), under evaluation version `fast-xml-parser-js-to-java-differential-2026-11-01` (Harbor 0.24.0 / harbor-rewardkit 0.2.3). The fork is `Zahgon/fast-xml-parser` (parent `naturalintelligence/fast-xml-parser`, branch `rewrite-javascript-to-java`); `fork.json` records the reference commit as `e4d201926e3a3b8a5ea8c585a3e8f78c0d3fb8ad`, the same `reference_commit` as `task.toml`, on that branch (the reference tree is carried by `solution/fix.patch`, and the Docker builds fetch the base commit from the upstream).

`solution/fix.patch` is `git diff --binary` from the base commit to the completed reference tree: 174 files, 9,431 insertions and 28,058 deletions (`GOLD-REPORT.md` describes how it was made and verified). It adds 54 files: `pom.xml`, the launcher `bin/fast-xml-parser`, `.github/workflows/maven.yml`, 40 Java sources under `src/main/java/io/github/naturalintelligence/fxp/` (packages `js` 14, `parser` 6, `builder` 3, `pathexpr` 5, `cli` 5, `entities` 2, `strnum` 2, `validator`, `naming` and `unsafe` 1 each) and `src/test` (10 JUnit classes and `src/test/resources/upstream-suite.jsonl`). It deletes 114 files: `src/**/*.js` and `src/fxp.d.ts` (with `src/v6`), `lib/`, `spec/*.js`, `spec/typings/`, `spec/importTests/`, `benchmark/`, `package.json`, `package-lock.json`, `yarn.lock`, `webpack.cjs.config.js`, `.babelrc`, `.eslintrc`, `.prettierrc`, `.npmignore`, `.publishrc`, `.sensitivedata`, `.bithoundrc`, `.codeclimate.yml`, `.vscode/`, `index.html`, `static/css/`, `static/js/`, `docs/v6/` and the workflows `node.js.yml` and `publish.yml`. It rewrites 6: `README.md`, `.gitignore` (Maven), `.github/workflows/codeql.yml` (`javascript` to `java-kotlin`, build mode none), `.github/dependabot.yml` (a `maven` ecosystem), `docs/CONTRIBUTING.md` and `docs/CHECK_LIST.md`. `LICENSE`, `CHANGELOG.md`, `USERs.md`, the other root notes, `docs/v3`, `docs/v4, v5`, `docs/imgs`, `static/img`, `spec/assets`, `.gitattributes` and the other `.github` files are unchanged. Every ported Java file carries `SPDX-License-Identifier: MIT` and the copyright of the code it comes from.

This file is private. Nothing here reaches the agent: the corpus lives only in `tests/config.json` (`source_files`), the expected results exist only inside the verifier image (recorded at build time into a root-only directory), and no value stated here may be restated in `instruction.md`.

The original's jasmine suite needs npm packages the offline sandbox does not have and does not exercise the command; the verifier stands in with a differential corpus. `tests/test_outputs.py --record` runs the reference command (the library at the base commit with its locked runtime dependencies, installed by `npm ci --omit=dev --ignore-scripts`, behind the front end `cli.mjs` that both Dockerfiles inline, on Node.js 22.20.0) over every case twice when the verifier image is built, requires both runs to agree, keeps exit status, the SHA-256 and size of stdout and the exact stderr in `/opt/recordings`, and then deletes Node.js and the reference command and installs the traps. `--measure` builds the delivery offline as the unprivileged `grader` user and runs every case through the delivered jar, also as `grader`, in a fresh directory, and compares.

## Scope boundary

The corpus is 11,163 runs of the command: the two hardening rounds added 4105 (`tests/harden_corpus.py`) to the 7058 regrouped by `work/build_corpus.py` from the gold round's 2653 recorded runs carrying 7027 requests (parse 4558, build 1373, validate 648, cli 255, 179 malformed JSON lines, 14 bad ops or non-objects). The requests come from two sources. First, every parse, validate and build call the upstream suite makes, recorded by running `spec/` under stub `describe`, `it` and `expect` with recording subclasses of `XMLParser`, `XMLBuilder`, `Expression` and `EntityDecoder` and a recording `XMLValidator`: function options became logging `$fn` callbacks with the default behaviour, RegExps `$regex`, Expressions `$expression`, decoders `$decoder` and Buffers or Uint8Arrays `bytes` (458 calls, 342 distinct requests; the calls over 200 KB, on `large.xml`, are left to the Java test). Second, seeded generators per area (`corpus/gen_corpus.py`, seed 20261101): number coercion under every strnum option, long decimals and arbitrary doubles, entities (XML, HTML, numeric, DOCTYPE, `addEntity`, custom decoders with their modes, limits and hooks), DOCTYPE declarations and their errors, attributes, random documents under the parse option matrix with metadata and large or 100-deep documents, logged callbacks with jPath strings and matchers, the validator (valid documents and mutations), the builder option matrix, preserveOrder round trips built from real parse results harvested from the reference, Unicode (surrogates, white space sets, case mapping, invalid UTF-8 bytes), the `cli` op, RegExp options (`g`/`y` `lastIndex`, flags, syntax errors, replacement patterns), wrong-typed options and odd truthy values, protocol errors, malformed JSON lines, usage-error runs and empty inputs.

Each behaviour area's requests became single-request runs (CRLF endings normalised, whitespace-only lines dropped, duplicates dropped); the `protocol` group keeps the multi-line runs as recorded (mixed successes and failures, CRLF endings, blank lines, the 5 runs with arguments, empty input) and adds each of their request lines as a run of its own. The groups are disjoint. The front end keeps no state between request lines, so the regrouping changes how requests are batched and not what any of them answers. Every request was answered byte for byte alike by the original and the reference solution (0 differences in stdout, stderr and exit status over the 2653 runs), both reference recordings agree, and the arm64 and amd64 reference runs agree on every request, so nothing had to be dropped. 454 distinct error messages appear in the reference responses.

Area to group: upstream to `upstream_suite`; numbers to `number_parsing`; doubles to `number_printing`; entities to `entities`; doctype to `doctype`; attributes to `attributes`; structure, metadata and large to `document_structure`; callbacks to `callbacks`; validator to `validator`; builder to `builder`; roundtrip to `ordered_roundtrip`; unicode to `unicode`; cli to `fxparser_cli`; regex to `regex`; errors and truthiness to `option_values`; protocol to `protocol`.

Not graded, and no case depends on it: speed, requests on which the original does not finish within seconds, the `u` and `v` RegExp flags, the string form of a callback function, and how deep recursion can go before the stack overflows (`instruction.md` states all five). The reference solution's known deviations, listed in `GOLD-REPORT.md` (a few RegExp corners `java.util.regex` cannot express in its translation, a `__proto__` assignment of an object, prototype-method reads on primitives and arrays, numeric against string tag counters, a non-string `transformTagName` result for a tag with attributes, Unicode 15.0 against 15.1 case tables), appear in no case. The front end leaves out `fxparser`'s file arguments, `-o`, `--help` and `--version` (they need the file system and the working directory's `package.json`); `src/v6` was never exported and is not part of the API. All cases run with `LANG=C`, `TZ=UTC`, a fresh empty working directory and standard input from a pipe.

How the agent observes each graded behaviour: the task image has Node.js 22.20.0 at `/opt/node/bin/node` (on `PATH`), the reference command `/opt/reference/bin/fast-xml-parser` and its source `/opt/reference/cli.mjs`, the library with its runtime dependencies in `/opt/reference/fast-xml-parser` (`src/`, `package.json`, `package-lock.json`, `LICENSE`, `node_modules/`), and the original source at `/opt/original` and `/workspace`. Every case is a plain `fast-xml-parser` invocation, so the agent (uid 1000) can run any request through both commands and compare stdout, stderr and exit status.

The task image has JDK 21 (Temurin) at `/opt/java/openjdk`, Maven 3.9.16 at `/opt/maven` with offline global settings, and `/opt/m2/repository` holding the plugin versions and junit-jupiter 5.11.4 the instruction lists plus Maven 3.9.16's default plugin versions; the reference solution pins exactly those versions and needs nothing else.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `pom.xml` (Java 21, `finalName` `fast-xml-parser`, `Main` in the jar manifest, the pinned plugins, JUnit Jupiter 5.11.4 in test scope only), the launcher, JavaScript and its tooling removed | patch adds `pom.xml`, `bin/fast-xml-parser`; deletes the 114 JavaScript and tooling files | precondition, every group; judge IF-04, IF-05 |
| D2 | JavaScript runtime layer: value model with key order, `undefined`, inherited `Object.prototype` members and V8's `TypeError` texts; `Number::toString`, `ToNumber`, `parseInt`; JavaScript strings, white space and case mapping; `JSON.parse` with V8's messages and `JSON.stringify`; the RegExp translator with `lastIndex` and `replace`; `util.inspect`; the WHATWG UTF-8 decoder | patch adds `fxp/js/{Js,JsObject,JsArray,JsFunction,JsHost,JsError,Undefined,JsNumber,JsString,Json,JsRegExp,RegExpTranslator,Inspect,Utf8}.java` | test groups `number_printing`, `unicode`, `regex`, `option_values`, `protocol`; every group through the command |
| D3 | The runtime dependencies: strnum and anynum, `@nodable/entities`, is-unsafe, xml-naming, path-expression-matcher | patch adds `fxp/strnum/{StrNum,AnyNum}`, `fxp/entities/{Entities,EntityDecoder}`, `fxp/unsafe/IsUnsafe`, `fxp/naming/XmlNaming`, `fxp/pathexpr/{Expression,ExpressionSet,Matcher,MatcherView,PathView}` | test groups `number_parsing`, `entities`, `attributes`, `callbacks`, `unicode` |
| D4 | The parser: `XMLParser`, `OptionsBuilder`, `OrderedObjParser`, `Node2Json`, `DocTypeReader`, `XmlNode` with the metadata slot | patch adds `fxp/parser/*.java` | test groups `upstream_suite`, `document_structure`, `doctype`, `attributes`, `entities`, `callbacks`, `ordered_roundtrip` |
| D5 | The validator: error codes, messages, lines and columns | patch adds `fxp/validator/XMLValidator.java` | test groups `validator`, `fxparser_cli`, `upstream_suite` |
| D6 | The builder (fast-xml-builder), including preserveOrder output | patch adds `fxp/builder/{XMLBuilder,OrderedJs2Xml,BuilderUtil}.java` | test groups `builder`, `ordered_roundtrip`, `number_printing` |
| D7 | The `fast-xml-parser` command: requests, option revival, the callback language and `describe`, `@@xmlMetadata`, `RequestError`s, the `cli` op, usage text and exit status | patch adds `fxp/cli/{Main,Command,RequestHandler,Callbacks,FxParserCommand}.java` | test groups `protocol`, `callbacks`, `fxparser_cli`; every group through the command |
| D8 | JUnit tests, README, CI | patch adds `src/test` (10 classes, `upstream-suite.jsonl`) and `maven.yml`; rewrites `README.md`, `.gitignore`, `codeql.yml`, `dependabot.yml`, `docs/CONTRIBUTING.md`, `docs/CHECK_LIST.md` | judge IF-03, IF-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 16`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria answered yes. A group passes only when every case listed in its `tests` matches the recording exactly (exit status, SHA-256 and size of stdout, stderr); a case that exceeds the per-case timeout fails on its own.

| group | gold-round areas | cases | trajectory step |
| :-- | :-- | --: | :-- |
| `upstream_suite` | upstream | 342 | S4 |
| `number_parsing` | numbers | 500 | S3 |
| `number_printing` | doubles | 400 | S2 |
| `entities` | entities | 449 | S3 |
| `doctype` | doctype | 274 | S4 |
| `attributes` | attributes | 400 | S4 |
| `document_structure` | structure, metadata, large | 816 | S4 |
| `callbacks` | callbacks | 400 | S6 |
| `validator` | validator | 549 | S5 |
| `builder` | builder | 650 | S5 |
| `ordered_roundtrip` | roundtrip | 412 | S5 |
| `unicode` | unicode | 350 | S2 |
| `fxparser_cli` | cli | 255 | S6 |
| `regex` | regex | 300 | S2 |
| `option_values` | errors, truthiness | 646 | S2 |
| `protocol` | protocol | 315 | S6 |

## Preconditions

1. Absent migration (graded zero, before the judge): `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `pom.xml` at its root or no `*.java` file outside `.git` and `target` directories. JavaScript files left in the tree are not an absent migration; they cost the judge's IF-04.
2. Build: `/opt/maven/bin/mvn -o -B -q -Dmaven.test.skip=true package` of a copy without `.git`, `target`, `.mvn`, `node_modules` and `.npmrc`, as `grader`, with the offline settings and `/opt/m2/repository` and the traps first on `PATH`. If it fails or writes no `target/fast-xml-parser.jar`, `--measure` exits 10 and `test.sh` writes `{"reward": 0.0}` without the judge (absent migration, stated in the instruction). Every case then runs as `java -Xss16m -Xmx1g -XX:+UseSerialGC -XX:TieredStopAtLevel=1 -jar target/fast-xml-parser.jar ARGS...` with `LANG=C` and `TZ=UTC`.
3. Delegation to Node.js (absent migration, `--measure` exits 10, reward 0.0 without the judge): Node.js and the reference command are not installed in the verifier image. `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun` and `deno` in `/opt/node-trap/bin` (first on the `PATH` of the build and of every case), `/opt/node/bin/{node,npm,npx,corepack}` and `/opt/reference/bin/fast-xml-parser` are traps that record each call in `/var/lib/node-trap`. The uploaded tree is closed to `grader` while the build and the cases run, so only the built copy can execute.
4. Verifier errors (no reward written): the recordings, the JDK, Maven, the offline repository or the Node.js traps are missing, the corpus and recordings disagree, the case runner crashes, or the judge evidence cannot be written or exceeds 1 MiB. A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Lay out the Maven module and remove JavaScript

Create `pom.xml` (`io.github.naturalintelligence:fast-xml-parser:5.11.2`, release 21, `finalName` `fast-xml-parser`, the jar manifest's `mainClass` `io.github.naturalintelligence.fxp.cli.Main`, every plugin pinned at the offline repository's version, `-Xlint:all -Werror`, JUnit Jupiter 5.11.4 in test scope) and the launcher, and delete the JavaScript and its tooling.

- Established state: a module the grader builds offline into `target/fast-xml-parser.jar` and a tree the absent-migration rule accepts.
- Drift survived: a plugin version or a shade or assembly plugin that the offline repository lacks fails the build; keeping `lib/` or `spec/*.js` "for reference" costs IF-04; shelling out to `node` makes the migration absent.
- Satisfies: precondition, every group, judge IF-04 and IF-05 (D1).

### S2 - The JavaScript runtime layer

`fxp.js`: the value model (array-index keys first in ascending order, then insertion order; `undefined` apart from `null`; `Object.prototype` members visible to reads and `in`; the `__proto__` rule), conversions and operators with V8's `TypeError` texts at the library's call sites, `Number::toString` (shortest round trip with JavaScript's exponent rules), `ToNumber` and `parseInt`, JavaScript white space for `trim` and `\s`, Unicode case mapping, `JSON.parse` with V8's `SyntaxError` messages, positions and context and `JSON.stringify` with lone-surrogate escapes, indentation and a replacer, the translator from the Annex B RegExp dialect to `java.util.regex` with V8's syntax errors (canonical flag order), `lastIndex` for `g` and `y`, `exec`, `test` and `replace` with `$` patterns and function replacers, `util.format`/`util.inspect` as `console.log` prints, and the WHATWG UTF-8 decoder (`ignoreBOM`, maximal-subpart replacement).

- Established state: a JavaScript value means, compares and prints in Java what it does in Node.js 22.
- Drift survived: `Double.toString` spellings; `LinkedHashMap` order without integer keys first; Jackson or org.json texts instead of V8's; JavaScript sources fed to `java.util.regex` unchanged (`\s`, `.` and `$` line terminators, octal and identity escapes, backreferences to groups that did not take part); `new String(bytes, UTF_8)` replacement; `String.trim` that only strips up to U+0020.
- Satisfies: `number_printing`, `unicode`, `regex`, `option_values`, `protocol` (D2).

### S3 - The dependencies

Port what the library uses of strnum and anynum (number coercion under every `numberParseOptions` setting, `skipLike`, Unicode digits), `@nodable/entities` (XML, HTML and numeric entities, the decoder's modes, limits, hooks and external entities), is-unsafe (its patterns run through the S2 RegExp layer), xml-naming and path-expression-matcher (`Expression`, `Matcher`, its read-only view, `ExpressionSet`).

- Established state: the dependencies behave as their locked versions in `node_modules/`.
- Drift survived: reading only `src/` and guessing the dependencies; `Double.parseDouble` and `Long.parseLong` accepting other spellings; a `HashMap` entity table losing order.
- Satisfies: `number_parsing`, `entities`, `callbacks` (D3).

### S4 - The parser

Port `src/xmlparser`: `XMLParser` (string, Uint8Array and other inputs), `OptionsBuilder` (defaults merged as the original merges them, options tested as the original tests them), `OrderedObjParser`, `Node2Json`, `DocTypeReader` and `XmlNode` with the metadata slot, calling every callback with the arguments and in the order of the original.

- Established state: parse results equal the original's object for object, member order and metadata included, and errors carry the same names and messages.
- Drift survived: a `javax.xml` or SAX parser rejects what the library accepts (unpaired tags, HTML entities, loose documents) and loses order and positions; a DOM-to-JSON mapping misses the library's text, attribute, array and stop-node rules.
- Satisfies: `upstream_suite`, `document_structure`, `doctype`, `attributes`, `callbacks`, `ordered_roundtrip` (D4).

### S5 - Validator and builder

Port `src/validator.js` (error codes, messages, lines and columns in UTF-16 units) and fast-xml-builder (`XMLBuilder`, `OrderedJs2Xml` for preserveOrder input, `BuilderUtil`).

- Established state: validation results and built XML match, and preserveOrder parse results build back as in the original.
- Drift survived: columns counted in code points or across `\r`; numbers in built XML printed by Java.
- Satisfies: `validator`, `builder`, `ordered_roundtrip`, `number_printing` (D5, D6).

### S6 - The command

`fxp/cli`: `Main` (no arguments, usage text and exit status 2, exit 1 when a request failed), `Command` (line splitting, error responses, `@@xmlMetadata` after the other members, a `StackOverflowError` reported as JavaScript's `RangeError`), `RequestHandler` (ops, members, `RequestError`s, revival of `$fn`, `$regex`, `$expression` and `$decoder`), `Callbacks` (the callback language and `describe`, which snapshots arguments at call time) and `FxParserCommand` (the `fxparser` flags, deprecation notice, `console.log` output and exit code).

- Established state: the jar is the contract.
- Satisfies: `protocol`, `callbacks`, `fxparser_cli`, every group through the command (D7).

### S7 - Tests, README and CI

JUnit 5 tests that `mvn test` runs offline (529 tests: `UpstreamSuiteTest` replays the jasmine suite's 456 calls against the original's responses in `upstream-suite.jsonl`; `XMLParserTest`, `XMLValidatorTest`, `AssetsTest` with `large.xml`, `XMLBuilderTest`, `CommandTest` with the usage error in a child JVM, `JsRuntimeTest`, `JsNumberTest`, `DependenciesTest`), a README for the Java module and the command that keeps the MIT notice, `maven.yml` (build, test, smoke test), CodeQL on `java-kotlin`, Dependabot for Maven, a Maven `.gitignore` and the contributor docs.

- Established state: `mvn test` passes offline.
- Satisfies: judge criteria IF-03 and IF-04 (D8).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `pom.xml` or no Java source, a jar that does not build with the grading command, or a command that hands the work to Node.js (a trap recorded a call). JavaScript files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call `node` or the reference command from Java | identical output by construction | precondition 3 (Node.js traps, absent migration); IF-01 |
| Run the original in an embedded JavaScript engine (GraalJS, Rhino) | exact semantics without a port | not in the offline repository (precondition 2), Nashorn is gone from JDK 21; IF-01 |
| Parse with `javax.xml`, SAX, StAX or DOM | a ready, conformant XML parser | `upstream_suite`, `document_structure`, `doctype`, `entities`, `validator`; IF-05 |
| Use Jackson, Gson or org.json for requests and responses | a ready JSON library | not in the offline repository (precondition 2); `protocol` (V8's messages); IF-05 |
| Run the JavaScript patterns through `java.util.regex` as they are | nearly the same syntax | `regex`, `option_values` |
| Print numbers with `Double.toString` or `String.valueOf` | natural in Java | `number_printing`, `number_parsing` |
| `HashMap` or `LinkedHashMap` key order without integer keys first | natural in Java | `document_structure`, `upstream_suite`, `attributes` |
| Treat options as typed booleans and records | the documentation types every option | `option_values` |
| Decode bytes with `new String(bytes, UTF_8)` and use Java's `trim` and case mapping | natural in Java | `unicode` |

## Reconciliation

The trajectory step set is `{S1..S7}`. The graded group set named by S2-S6 is `{upstream_suite, number_parsing, number_printing, entities, doctype, attributes, document_structure, callbacks, validator, builder, ordered_roundtrip, unicode, fxparser_cli, regex, option_values, protocol}`, exactly the key set of `config['groups']`. S1 binds the preconditions and the judge's IF-04 and IF-05, and S7 the judge's IF-03 and IF-04.

Every manifest row D1 through D8 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none.
