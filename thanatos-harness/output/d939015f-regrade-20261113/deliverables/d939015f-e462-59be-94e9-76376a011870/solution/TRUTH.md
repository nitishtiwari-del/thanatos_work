# truth.md - formulajs, JavaScript to Java

## Provenance

This is the private golden-trajectory projection for bundle `d939015f-e462-59be-94e9-76376a011870`. It covers the rewrite of `formulajs/formulajs` from JavaScript to one Java Maven module with a `formulajs` command. The base commit is `af0f0b41ed9786b795909b93ace268b139cbdb08` ("Bump version from 4.6.0 to 4.6.1", version 4.6.1). The evaluation version is `formulajs-js-to-java-differential-2026-11-03` (Harbor 0.24.0 / harbor-rewardkit 0.2.3).

The fork is `Zahgon/formulajs` and its parent is `formulajs/formulajs`. The reference commit is `e1b291d3d0836c00912a76e148236d0c5296e4d6` (`metadata.reference_commit` in `task.toml`): the base commit with `solution/fix.patch` applied, one commit "Migrated from JavaScript to Java" (vineetsingh577 <vineet.singh@ethara.ai>), published by the coordinator on branch `postrun-gold-d939015f` of that fork. The bundle id is uuid5 of the fork URL at the base commit, and the Docker builds fetch the base commit from the upstream clone URL.

`solution/fix.patch` is `git diff --binary` of the whole change against the base commit: 97 files, +16,591 / -28,958. The patch does the following:

- **Deletes:**
  - `src/*.js` and `src/utils/*.js` (17 files, 13,351 lines);
  - `test/**/*.js` (14 files, 9,412 lines);
  - `bin/cli.js` and `bin/implementation-stats.js`;
  - `package.json` and `package-lock.json`;
  - `eslint.config.js`, `rollup.config.js` and `tsconfig.json`;
  - `.prettierrc`, `.prettierignore` and `.nycrc`;
  - `.github/workflows/npm-publish.yaml`.
- **Adds:**
  - `pom.xml`: `io.github.formulajs:formulajs:4.6.1`, Java 21, `finalName` `formulajs`, main class `io.github.formulajs.cli.Main`. It uses only `maven-resources-plugin` 3.3.1, `maven-compiler-plugin` 3.13.0, `maven-surefire-plugin` 3.5.2 and `maven-jar-plugin` 3.4.2, and its only dependency is JUnit Jupiter 5.11.4 in test scope.
  - 32 main sources under `src/main/java/io/github/formulajs/` (12,891 lines).
  - 6 test classes under `src/test/java/` and 12 `src/test/resources/upstream/*.jsonl` data files.
  - The launcher `bin/formulajs`.
- **Rewrites:** `README.md`, `.gitignore` and `.github/workflows/unit-tests.yaml` (Maven on Temurin 21, also under `TZ=America/Los_Angeles`).
- **Leaves unchanged:** `LICENSE`, `CHANGES.md`, `IMPLEMENTATION_STATS.md` and `.editorconfig`.

The gold was checked on a fresh checkout of the base commit with the patch applied:

- `mvn -o -q -DskipTests package` builds `target/formulajs.jar`.
- `mvn -o test` runs 32 JUnit Jupiter tests with 0 failures.
- The jar answers the whole kept corpus with 0 differences.

This file is private. Nothing here reaches the agent. The corpus lives only in `tests/config.json`, and the expected results exist only inside the verifier image, recorded at build time into a root-only directory. No value stated here may be restated in `instruction.md`.

The original's mocha suite needs npm packages the offline sandbox does not have, and it does not exercise the command. The verifier stands in with a differential corpus. The reference command is the base commit's `src/` (jstat 1.9.6, bessel 1.0.2) behind the front end `cli.js`, on Node.js 22. When the verifier image is built, it runs the reference command over every case twice and requires both runs to agree. For each case it keeps the exit status, the SHA-256 and size of stdout, and the exact stderr. It then deletes Node.js and the reference command and installs traps in their place.

Grading then builds the delivery offline as the unprivileged `grader` user and runs every case through `java -jar target/formulajs.jar`. Each case runs as `grader` in a fresh directory with `TZ=UTC` and `LANG=C`, four at a time. The build has 1,200 s, each case 60 s, and the build and all cases together 4,200 s; the cases not started when the 4,200 s are up count as timed out. `instruction.md` states these limits. The output is compared byte for byte, with no normalisation.

## Scope boundary

`config['source_provenance']` records how the corpus was made. The corpus has 4,914 runs of the command (28,085 request lines). Each run is one standard-input stream of one to eight request lines, or raw bytes for the input-decoding runs, plus `argv` for the usage runs. The generator is seeded. It drew the runs from three sources:

- **Upstream** (2,959 requests): every public-function call the upstream mocha suite makes. They were recorded by loading `test/` with stub `describe`/`it`/`expect` and replayed through the command.
- **Every operation:** 30 to 40 calls per operation, with arguments drawn by parameter name from typed pools, then mutated. A mutation is a wrong-type value, a missing argument or an extra argument.
- **Targeted sets**, each feeding one group:

| corpus set | group | what it contains |
| :-- | :-- | :-- |
| `number_format` | `rounding_and_number_text` | ROUND, FIXED, DOLLAR, TEXT, MROUND and CEILING on random doubles; COMPLEX and IM* number printing; POWER, MOD, QUOTIENT and the symbols; BASE and DEC2* |
| `dates` | `date_parsing` | V8 legacy date strings, a token fuzz of `Date.parse`, the serial switch |
| `lookup_text` | `lookup_and_matching` | MATCH wildcard patterns that reach JavaScript regex syntax and its SyntaxErrors; ASCII collation in LOOKUP, VLOOKUP, HLOOKUP and MATCH |
| `unicode` | `text_and_unicode` | case mapping, white space, surrogates, CHAR and UNICHAR code units |
| `sort_ties` | `sorting_and_ranking` | ties and mixed types |
| `criteria` | `criteria_and_databases` | criteria strings and all twelve D* functions |
| `wrong_types` | `thrown_errors` | every operation with only wrong-type arguments |
| `protocol` | `protocol` | malformed JSON lines, every RequestError, bad tags, unknown and excluded ops, `serial`, result number printing, TimeClip limits, usage, empty input, blank lines, CRLF, BOM, invalid UTF-8 |

All 455 operations are covered: at least 22 requests per operation, median 40.

Every case was recorded with `TZ=UTC LANG=C`, three times:

- twice on arm64 (Node.js 22.23.2);
- once on amd64 (`node:22.20.0-bookworm-slim`, emulated).

A case was kept only when all three recordings agreed byte for byte, the original finished within 20 s (60 s emulated), and the gold answered identically. Of 4,927 generated cases, 13 were dropped and none was nondeterministic:

- 8 because the original does not finish: BINOM.DIST.RANGE with bounds up to 1e21 or Infinity, POISSONDIST at 1e15 or Infinity, and NETWORKDAYS over billions of days;
- 5 because arm64 and amd64 disagreed in the last bit: GAMMADIST, IMCOS, IMPOWER and SEC twice.

`work/groups.py` gives every kept run one home group, the targeted set's group or the group most of its operations belong to. It then draws the shared pool with seed 1103: 180 runs, 80 from the `protocol` set and 100 from the `dates` set. The pool covers request lines and their JSON errors, the value notation both ways, standard-input bytes, and date strings read by `Date.parse`. Every deep group lists the pool runs too; the three core groups (`arithmetic_and_trigonometry`, `financial`, `logic_and_information`) do not. `instruction.md` (Scoring) states this.

The core groups depend on the library's arithmetic, V8's `Math`, number printing and coercions. The deep groups also carry JSON syntax errors, input decoding and `Date.parse` through the pool.

Not graded and absent from the corpus:

- speed within the stated limits;
- requests on which the original does not finish within seconds;
- NOW, TODAY, RAND and RANDBETWEEN (not operations);
- results on which arm64 and x86-64 Node.js builds disagree. These are last-bit FMA contractions in GCC-built arm64 V8. The contract is V8's source, which is what x86-64 answers.

Inside the stated contract, the gold does not rebuild the following, and no case depends on them:

- ICU collation of non-ASCII strings in LOOKUP, VLOOKUP and HLOOKUP. The lookup sets use ASCII keys.
- Unbounded lookbehind, and backreferences to groups that did not participate, in MATCH patterns.
- Characters new in Unicode 15.1. Java 21 has 15.0; the corpus uses assigned characters only.
- Array holes. The protocol cannot create them.
- FACT/FACTDOUBLE recursion chains in the depth window where V8's stack limit depends on JIT warm-up. The gold models the fresh-process frame limits, 6,865 and 7,846.
- Nesting depth beyond the front end's own limits. The gold models the reference's request decoding in a fresh process (arguments nested 2,615 arrays deep decode, one more is V8's RangeError; a bad tag 2,493 or more arrays deep is the RangeError too) and reads request lines of any practical depth, as V8's non-recursive `JSON.parse` does, on a 1 GiB command stack; a line that still overflows answers the RangeError and the command goes on. Not modelled: the depth at which an operation's own recursion overflows V8 first (SUM's flatten at 2,112 arrays) and the stringification of a bad tag's deeply nested member (a few thousand levels).

How the agent observes each graded behaviour:

- The task image has Node.js at `/opt/node/bin/node` and the reference command `/opt/reference/bin/formulajs`.
- The reference's source is `/opt/reference/cli.js`; its header comment is the protocol `instruction.md` restates.
- The library is in `/opt/reference/formulajs`, and the original source is at `/opt/original` and `/workspace`.
- Every case is a plain `formulajs` invocation: a byte stream on standard input, with arguments only in the usage runs. The agent can therefore pipe any input into both commands and compare stdout, stderr and exit status.

The offline Maven repository `/opt/m2/repository` holds Maven 3.9.16's default lifecycle plugins, the four plugins above and JUnit Jupiter 5.11.4 with the JUnit Platform provider, as the instruction allows. The gold's tests use JUnit Jupiter in test scope.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | Root `pom.xml` (one module, Java 21, executable `target/formulajs.jar`, no dependencies); the JavaScript and its tooling removed | patch adds `pom.xml`; deletes `src/**/*.js`, `test/`, `bin/*.js`, npm, ESLint, Rollup, Prettier and nyc files | precondition, every group; judge IF-04, IF-05 |
| D2 | JavaScript values and coercions: undefined, null, booleans, doubles, UTF-16 strings, arrays, Dates and the error values; ToNumber, ToString, ToPrimitive, truthiness, `==`, `<`, `+`; number printing (shortest round trip, exponent forms, `toFixed`, `toString(radix)`); `parseFloat` and `parseInt`; StringToNumber | patch adds `js/Js.java`, `js/Undefined.java`, `js/JsError.java`, `js/JsException.java`, `utils/Errors.java` | `rounding_and_number_text`, `complex_numbers`, `logic_and_information`, `thrown_errors`, `text_and_unicode`; judge CQ-03 |
| D3 | `JSON.parse` with V8's SyntaxError messages and positions, `JSON.stringify` with lone-surrogate escapes, and UTF-8 decoding as Node.js does it | patch adds `js/Json.java`; decoder in `cli/Main.java` | `protocol` and the pool in every deep group |
| D4 | `Date`: MakeDay, MakeTime and TimeClip, setters with overflow, `toISOString`, UTC; `Date.parse` with V8's ES5 and legacy parsers | patch adds `js/JsDate.java`, `js/DateParser.java` | `date_parsing`, `date_functions`, the pool |
| D5 | V8 `Math`: its own `pow`, its `exp` special case and FreeBSD `atan2`, with fdlibm for the rest; `Math.round` | patch adds `js/JsMath.java` | `arithmetic_and_trigonometry`, `distributions`, `financial`, `complex_numbers` |
| D6 | V8 `Array.prototype.sort` (TimSort with galloping, undefined last, comparator results through ToNumber) | patch adds `js/ArraySort.java` | `sorting_and_ranking`, `descriptive_statistics` |
| D7 | `RegExp` for MATCH (Annex B syntax and V8's SyntaxError messages, over UTF-16 code units) and `localeCompare` (ICU root order for ASCII) | patch adds `js/JsRegExp.java`; collation in `js/Js.java` | `lookup_and_matching` |
| D8 | jStat (the functions the library uses, with jStat's arithmetic and iteration counts) and bessel 1.0.2 | patch adds `jstat/JStat.java`, `bessel/Bessel.java` | `distributions`, `descriptive_statistics`, `bases_bits_units_bessel` |
| D9 | MathTrig and the operator symbols | patch adds `MathTrig.java`, `utils/Symbols.java` | `arithmetic_and_trigonometry`, `rounding_and_number_text` |
| D10 | Statistical and Compatibility | patch adds `Statistical.java`, `Compatibility.java` | `descriptive_statistics`, `distributions`, `sorting_and_ranking` |
| D11 | Engineering (bases, bits, CONVERT, complex numbers, Bessel wrappers, ERF) | patch adds `Engineering.java` | `complex_numbers`, `bases_bits_units_bessel`, `distributions` |
| D12 | Financial, DateTime and the serial switch | patch adds `Financial.java`, `DateTime.java`, `utils/DateUtils.java` | `financial`, `date_functions`, `date_parsing` |
| D13 | Text and LookupReference, with DOLLAR's `Intl` currency formatting | patch adds `Text.java`, `LookupReference.java` | `text_and_unicode`, `lookup_and_matching`, `rounding_and_number_text` |
| D14 | Logical, Information, Database, criteria evaluation and the common helpers | patch adds `Logical.java`, `Information.java`, `Database.java`, `utils/CriteriaEval.java`, `utils/Common.java` | `logic_and_information`, `criteria_and_databases`, `thrown_errors` |
| D15 | The `formulajs` command: the operation registry, requests, value notation, responses, RequestErrors, usage text, exit status, V8's stack-overflow RangeError | patch adds `Formulajs.java`, `Fn.java`, `cli/Main.java`, `cli/Codec.java` | `protocol`, every group through the command; judge CQ-01 |
| D16 | Java tests, README, CI, licence headers | patch adds `UpstreamTest` (2,903 upstream assertions from `src/test/resources/upstream/*.jsonl`), `CommonTest`, `CriteriaEvalTest`, `JsTest`, `MainTest`; rewrites `README.md` and `.github/workflows/unit-tests.yaml`; every ported file keeps its Sutoiku, jStat or SheetJS header | judge IF-03, IF-04, CQ-04 |

## Checker identifier set

The `test_outputs` score is `passed_groups / 16`. `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']`. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 20 binary `tests/judge.toml` criteria answered yes (IF-01..05, CQ-01..07, P-01..08). A group passes only when every case listed in its `tests` matches the recording exactly: exit status, SHA-256 and size of stdout, and stderr.

| group | kind | cases | trajectory step |
| :-- | :-- | --: | :-- |
| `arithmetic_and_trigonometry` | core | 521 | S3, S5 |
| `rounding_and_number_text` | deep | 791 | S2, S5 |
| `descriptive_statistics` | deep | 451 | S4, S5 |
| `distributions` | deep | 765 | S4 |
| `sorting_and_ranking` | deep | 452 | S3, S5 |
| `complex_numbers` | deep | 361 | S2, S5 |
| `bases_bits_units_bessel` | deep | 358 | S4, S5 |
| `financial` | core | 253 | S5 |
| `date_parsing` | deep | 581 | S3 |
| `date_functions` | deep | 380 | S3, S5 |
| `text_and_unicode` | deep | 491 | S2, S5 |
| `lookup_and_matching` | deep | 388 | S3, S5 |
| `criteria_and_databases` | deep | 392 | S5 |
| `logic_and_information` | core | 177 | S2, S5 |
| `thrown_errors` | deep | 408 | S2, S5 |
| `protocol` | deep | 305 | S2, S6 |

The deep counts include the 180 pool runs. The 4,914 runs are distinct across home groups.

## Preconditions

1. **Absent migration** (graded zero, before the judge). `tests/test.sh` writes `{"reward": 0.0}` when the delivery has no `pom.xml` at its root or no `*.java` file outside `target/`. JavaScript files left in the tree are not an absent migration; they cost the judge's IF-04.
2. **Build.** The grader runs `mvn -o -q -DskipTests package`, as `grader`, on a copy of the delivery without `.git`, `target`, `node_modules`, `.mvn`, `mvnw` and `mvnw.cmd`. It uses its own global Maven settings (offline, repository `/opt/m2/repository`). The build must produce `target/formulajs.jar`. If it fails, or the jar is missing, the measurement reports an absent migration and `test.sh` writes `{"reward": 0.0}` without the judge.
3. **Delegation to Node.js** (absent migration, reward 0.0 without the judge). Node.js and the reference command are not installed in the verifier image. These are traps that record each call in `/var/lib/node-trap`:
   - `node`, `nodejs`, `npm`, `npx`, `corepack`, `yarn`, `pnpm`, `bun` and `deno` in `/opt/node-trap/bin`, first on the `PATH` of the build and of every case;
   - the task image's `/opt/node/bin/{node,npm,npx,corepack}` and `/opt/reference/bin/formulajs`.

   The delivered tree is closed to `grader` while the build and the cases run, so a carried binary cannot be run by its path.
4. **Verifier errors** (no reward written). Any of these is a verifier error:
   - the recordings, the JDK, Maven or the Node.js traps are missing;
   - the corpus and the recordings disagree;
   - the case runner crashes;
   - the judge evidence cannot be built.

   A measurement failure is raised once and reused for every group.

## Golden trajectory

### S1 - Lay out the module and remove JavaScript

Write `pom.xml` (one module, Java 21, the four allowed plugins, a jar manifest with the main class, `finalName` `formulajs`). Mirror the original's layout in packages. Delete the JavaScript and its tooling.

- Established state: a module the grader builds offline into `target/formulajs.jar`, and a tree the absent-migration rule accepts.
- Drift survived:
  - keeping `src/*.js` "for reference" costs IF-04;
  - a `.mvn/extensions.xml` or wrapper is not in the graded copy;
  - shelling out to `node` makes the migration absent.
- Satisfies: precondition, every group, judge IF-04, IF-05 (D1).

### S2 - The JavaScript value layer, numbers and JSON

`js/Js.java` and friends hold the pieces every category relies on:

- the value model, with `undefined` distinct from `null` and from a missing argument;
- strings as UTF-16;
- ToNumber and StringToNumber (JavaScript white space, `0x`/`0b`/`0o`, `Infinity`), `parseFloat`, and `parseInt` with V8's radix handling;
- `==`, `<` and `+` with ToPrimitive;
- Number::toString (shortest round trip with JavaScript's exponent thresholds), `toFixed` on the exact binary value, and `toString(radix)` as V8's DoubleToRadixCString;
- `JSON.parse` with V8's messages (token, position, line and column snippets) and `JSON.stringify`;
- the WHATWG UTF-8 decoder;
- the TypeError and RangeError messages the library can trigger.

- Established state: any value the library sees or returns behaves and prints as in Node.js 22.
- Drift survived:
  - `Double.toString` exponent forms;
  - `Double.parseDouble` accepting `1d` and hex floats, and trimming only ASCII;
  - one `null` for null and undefined;
  - generic JSON error texts.
- Satisfies: `rounding_and_number_text`, `complex_numbers`, `text_and_unicode`, `logic_and_information`, `thrown_errors`, `protocol` (D2, D3).

### S3 - Dates, Math, sort, regex and collation as V8 has them

- **Dates:** `js/JsDate.java` (MakeDay, MakeTime, TimeClip, setter overflow, ISO output) and `js/DateParser.java`. The parser is V8's ES5 parser plus its legacy parser: two-digit years, month/day forms that default the year, day rollover, AM/PM, zone names and offsets, parenthesised comments and NUL.
- **Math:** `js/JsMath.java` carries V8 12.4's `pow` (division by the whole denominator in the last step, unlike fdlibm), `exp` with its exact `Math.E` for 1, and FreeBSD `atan2`. The other functions are fdlibm through `StrictMath`.
- **Sort:** `js/ArraySort.java` is V8's TimSort, with undefined last and comparator results through ToNumber (NaN is 0), so inconsistent comparators give V8's order.
- **Regex:** `js/JsRegExp.java` translates MATCH's lowercased wildcard pattern from JavaScript's Annex B syntax, with V8's SyntaxError messages, to a matcher over code units.
- **Collation:** `localeCompare` follows ICU root order for ASCII (ignorable controls, punctuation and digit order, lower case before upper).

- Established state: dates, transcendental results, orderings, MATCH and the lookups agree with Node.js 22 on x86-64.
- Drift survived:
  - `java.time` or `SimpleDateFormat` parsing;
  - `Math.pow`, `StrictMath.pow` and `Math.exp` intrinsics;
  - `List.sort` throwing "Comparison method violates its general contract!" or ordering differently on mixed values;
  - `java.util.regex` syntax;
  - `Collator` order.
- Satisfies: `date_parsing`, `date_functions`, `arithmetic_and_trigonometry`, `sorting_and_ranking`, `lookup_and_matching` (D4, D5, D6, D7).

### S4 - jStat and bessel

`jstat/JStat.java` ports the jStat functions the library calls with jStat's own arithmetic: series, continued fractions, iteration limits and stopping rules, and its own `sum`, `mean` and `variance` loops. `bessel/Bessel.java` ports bessel 1.0.2's polynomial approximations and recurrences, with its handling of non-integer, negative and non-finite arguments. Each keeps its own copyright header.

- Established state: distribution and Bessel results match to the last bit.
- Drift survived: textbook formulas or `Math` shortcuts in place of jStat's iterations; Java-library special functions.
- Satisfies: `distributions`, `descriptive_statistics`, `bases_bits_units_bessel` (D8).

### S5 - The categories

One class per original module, with the original function names (`.` becomes `_`): MathTrig, Statistical, Compatibility, Engineering, Financial, DateTime, Text, LookupReference, Logical, Information and Database. `utils/` mirrors `src/utils/`: Common, CriteriaEval, DateUtils with the serial switch, Errors and Symbols. Each category registers its exports and compatibility names in `Formulajs.operations()`. Every function ports its JavaScript line by line, defects included: argument flattening, error precedence, wrong-type paths, in-place mutation of shared arrays, and DOLLAR's `Intl` currency formatting with its RangeError.

- Established state: every operation answers as the original.
- Drift survived:
  - "fixing" the library's defects;
  - Java `BigDecimal` or `DecimalFormat` rounding;
  - `String.trim` for JavaScript `trim`;
  - copying arrays the original shares.
- Satisfies: `arithmetic_and_trigonometry`, `rounding_and_number_text`, `descriptive_statistics`, `sorting_and_ranking`, `complex_numbers`, `bases_bits_units_bessel`, `financial`, `date_functions`, `text_and_unicode`, `lookup_and_matching`, `criteria_and_databases`, `logic_and_information`, `thrown_errors` (D9 to D14).

### S6 - The command

`cli/Main.java` and `cli/Codec.java` implement the command:

- no arguments, or the usage text and exit 2;
- split at `\n`, skip empty lines;
- request checks in the order `op`, `args`, `serial`, then depth-first decoding of the value notation;
- `serial` around the call;
- encoding of results (`-0`, NaN, the infinities, dates, error values, undefined);
- error responses with the thrown error's name and message, and V8's `Maximum call stack size exceeded` for the recursive functions;
- exit 0 or 1.

`System.exit` appears only for the final status.

- Established state: the jar is the contract.
- Satisfies: `protocol`, every group through the command (D15).

### S7 - Tests, README and CI

The tests are:

- `UpstreamTest`, the upstream mocha assertions as data;
- `CommonTest` and `CriteriaEvalTest`;
- `JsTest` for the runtime layer;
- `MainTest` for the command.

The README is rewritten for the Java library and command and keeps the MIT notice. The CI workflow builds and tests with Maven on Temurin 21. Every ported file keeps its licence header.

- Established state: `mvn -o test` passes offline.
- Satisfies: judge criteria IF-03, IF-04 and CQ-04 (D16).

## Red lines

There are none. The only whole-run zero is the absent migration stated in `instruction.md` (preconditions 1 to 3): no root `pom.xml` or no Java source, a command that does not build into `target/formulajs.jar`, or a command that hands the work to Node.js (a trap recorded a call). JavaScript files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Rejected routes

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Call `node` or the reference command from Java | identical output by construction | precondition 3 (traps, absent migration); IF-01 |
| Run the original through `javax.script` or GraalJS | "computed in the JVM" | JDK 21 has no JavaScript engine and GraalJS is not in the offline repository (the build fails: precondition 2); IF-01, IF-05 |
| `Double.toString`, `String.valueOf(double)` or `String.format` for number printing | Java prints the shortest digits too (JDK 19+) | `1.0`, `1.0E21` and exponent thresholds differ; `rounding_and_number_text`, `complex_numbers`, the pool, every result that prints a number |
| `BigDecimal`, `DecimalFormat` or `NumberFormat` for `toFixed`, FIXED, DOLLAR or TEXT | standard decimal rounding | `toFixed` rounds the exact binary value, and `Intl` rounds half-expand on the number's shortest decimal digits; `rounding_and_number_text` |
| `Double.parseDouble` or `Integer.parseInt` for ToNumber, `parseFloat` and `parseInt` | parses numbers | accepts `1d`, `1f` and `0x1p3`, rejects `0b`/`0o`, trims only up to U+0020, and has no longest-prefix rule; `thrown_errors`, `text_and_unicode`, `rounding_and_number_text`, the pool |
| `java.time` or `SimpleDateFormat` for `Date.parse` | parses dates | V8's legacy forms (two-digit years, year defaults, rollover, comments, AM/PM placement) have no Java formatter; `date_parsing`, `date_functions`, the pool |
| `Math.*` or `StrictMath.*` as drop-in replacements for V8's `Math` | StrictMath is fdlibm, as V8 mostly is | V8's `pow`, `exp(1)` and `atan2` are not fdlibm's, and `Math.pow`/`Math.exp` intrinsics differ in the last bit; `arithmetic_and_trigonometry`, `distributions`, `financial`, `complex_numbers` |
| `List.sort`, `Arrays.sort` or `Collections.sort` with the library's comparators | Java's sort is a stable TimSort too | the library's comparators are inconsistent on mixed values (NaN as 0, undefined last), and Java throws or orders differently; `sorting_and_ranking` |
| `java.util.regex` on the MATCH pattern as it is | regexes are regexes | JavaScript syntax (Annex B), SyntaxError texts and Java-only constructs differ; `lookup_and_matching` |
| `java.text.Collator` or `String.compareTo` for `localeCompare` | locale-aware comparison | the JDK's rules are not ICU root order (punctuation, digits, ignorable controls); `lookup_and_matching` |
| `String.trim`, `String.strip` or `Character.isWhitespace` for JavaScript white space | trims white space | JavaScript's set includes NBSP, U+FEFF and the Zs separators; `text_and_unicode`, the pool |
| A hand-written JSON reader with its own error texts | JSON is simple | V8's SyntaxError messages quote tokens, positions and context; `protocol`, the pool |
| One `null` for JavaScript null, undefined and missing arguments | simpler value model | `arguments.length`, `=== undefined` and truthiness differ; `logic_and_information`, `thrown_errors`, `protocol` |
| Fixing the library's defects | a cleaner port | the defects are in the contract; every group |

## Reconciliation

The trajectory step set is `{S1..S7}`. The graded group set named by S2 to S6 is `{arithmetic_and_trigonometry, rounding_and_number_text, descriptive_statistics, distributions, sorting_and_ranking, complex_numbers, bases_bits_units_bessel, financial, date_parsing, date_functions, text_and_unicode, lookup_and_matching, criteria_and_databases, logic_and_information, thrown_errors, protocol}`. This is exactly the key set of `config['groups']`. S1 binds the preconditions and the judge's IF-04 and IF-05. S7 binds IF-03, IF-04 and CQ-04.

Every manifest row from D1 to D16 is named by at least one step.

The exclusions in the Scope boundary section appear in no step.

Open gaps: none. The behaviours the gold does not rebuild (Scope boundary) are inside the stated contract, but no case exercises them.
