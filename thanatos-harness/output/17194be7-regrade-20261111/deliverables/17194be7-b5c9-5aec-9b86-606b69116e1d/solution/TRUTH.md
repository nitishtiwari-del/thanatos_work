# TRUTH.md - yup, TypeScript to Java

## Provenance

This is the private ground truth of the task `jquense/yup-typescript-to-java`: the rewrite of `jquense/yup` (https://github.com/jquense/yup, MIT, Copyright (c) 2014 Jason Quense) from TypeScript to one Maven project in Java with a `yup` command, graded differentially against the original behind a command-line front end.

- Upstream and base commit: `jquense/yup` at `12a82604a75a460452882f2c00bd3a593c9b2103` ("Publish v1.7.0", release v1.7.0). Both Docker builds fetch exactly this commit from the upstream (`https://github.com/jquense/yup.git`).
- Fork: `Zahgon/yup` (https://github.com/Zahgon/yup). Its branch `rewrite-typescript-to-java` holds the first gold, one ahead commit `Migrated from TypeScript to Java` (author vineetsingh577 <vineet.singh@ethara.ai>, no AI co-author). `reference_commit` is `1087f28a0a6f1bea9a2155f843ee22ac455c19e4` in `task.toml`, on the fork's branch `zero-gold-17194be7`: the base commit plus the shipped `solution/fix.patch`.
- `solution/fix.patch` is `git diff --binary --full-index` from the base commit to the completed tree: 140 files changed, +13,854 / -29,357 lines. The port's main code is 11,475 non-blank lines; its tests are about 1,200 lines; `pom.xml`, the CI workflow and `bin/yup` about 70.
- During authoring the gold matched the reference on its whole corpus (3,122 cases, 17,198 requests, each recorded twice: 0 unstable, 0 differing), and the task corpus keeps only cases the gold matches byte for byte.

Nothing here reaches the agent. The corpus lives only in `tests/config.json`, the expected outputs exist only inside the verifier image (recorded at build time into a root-only file), and no value stated here may be restated in `instruction.md`.

## What the reference port does

### The JavaScript runtime (`com.github.jquense.yup.js`)

yup is pure computation over JavaScript values, so the port carries the parts of a JavaScript runtime that yup and the front end touch:

- Values: `undefined` versus `null`, IEEE doubles with `-0` and `NaN`, UTF-16 strings, BigInt, Symbol, objects with V8 property order (integer-like keys first in ascending order, then insertion order), arrays with holes (`Js`, `Undefined`, `JsObject`, `JsArray`, `JsSymbol`).
- Abstract operations: ToNumber with the ECMAScript string grammar and white space set, ToString and ToPrimitive, `==`, `===`, `<`, `<=`, truthiness, `typeof`, SameValueZero for `Set` (with `-0` normalised to `+0`), ToInt32, `Math.round`, `parseFloat`, `String#trim` with JavaScript's `\s` set (`Js`, `JsNumbers`).
- `Number#toString`: shortest round-trip digits and JavaScript's exponent format (`JsNumbers`).
- `JSON.parse` with V8's exact `SyntaxError` messages (token, position, line and column, the "after JSON" variant) and `JSON.stringify` with its escapes, lone surrogates and the replacer and indent `printValue` uses (`JsonParser`, `JsonWriter`).
- `RegExp`: V8's dialect without `u` or `v` (Annex B syntax, lookbehind, backreferences, named groups, `Canonicalize` for `i`, `lastIndex` with `g` and `y`, stateful `test` on global expressions, V8's `SyntaxError` messages): a parser, a node tree and a backtracking matcher over UTF-16 code units (`RegExpParser`, `RegExpNode`, `RegExpMatcher`, `JsRegExp`).
- `Date`: `Date.parse` as V8 does it (the ECMAScript date-time format first, then V8's legacy parser with month names, two-digit years, `Jan 5` read as 2001, offsets and zone names), MakeDay, MakeTime, TimeClip, `toISOString` and `toString` in UTC (`DateParser`, `JsDate`).
- `toUpperCase` and `toLowerCase` with full Unicode mapping: special casing, Final_Sigma, and the Unicode 16 deltas over the JDK 21 Unicode 15 tables (`UnicodeCase`).
- Errors: `Error`, `TypeError`, `RangeError`, `SyntaxError` with V8's messages for the failures yup can hit (`x is not a function`, `Cannot read properties of undefined (reading 'k')`, spreading a non-iterable) (`JsError`, `JsException`).
- Promises: one FIFO job queue with ECMAScript ordering (adopting a promise takes two jobs, a thenable's `then` is called one job later), thenable assimilation and `await` (`JsPromise`).

### The library (`com.github.jquense.yup`, `util`)

`Schema`, `MixedSchema`, `StringSchema`, `NumberSchema`, `BooleanSchema`, `DateSchema`, `ObjectSchema`, `ArraySchema`, `TupleSchema`, `Lazy`, `Reference`, `Condition`, `ValidationError`, `Locale`, `StandardSchema`, `Reach`, `Test`, `TestContext` and the public entry point `Yup` follow the TypeScript closely: `clone` and `withMutation`, exclusive-test dedupe by function identity, the callback-based `runTests` with `abortEarly` and panics, `when` conditions, reference resolution, `sortByKeyOrder`, toposorted fields, `printValue`, `formatError`. `Prototype` models the prototype chain `addMethod` extends. `util` holds yup's utilities (`CloneDeep`, `ParseIsoDate`, `PrintValue`, `ReferenceSet`) and its three npm dependencies rebuilt in Java: `PropertyExpr` (property-expr), `TinyCase` (tiny-case), `Toposort` (toposort, with Marcel Klehr's MIT notice).

### The command (`com.github.jquense.yup.cli`)

`Main` (reads all of standard input, decodes UTF-8 as WHATWG does, splits at `\n`, skips empty lines, answers each request on a 1 GiB-stack worker thread, writes all responses at the end, exit status 0, 1 or 2 with the usage text, silent exit 0 when a request can never settle), `Requests` (the 23 operations and the request members in the order `cli.ts` reads them), `Decoder` and `Encoder` (tagged values), `Catalog` (the catalog functions), `Methods` (request-scoped `addMethod`), `Context` (request-scoped `functions`, `defs`, locale restore) and `RequestError`. `bin/yup` runs `target/yup.jar`.

### Build, tests, documentation, licence

- `pom.xml`: `com.github.jquense:yup:1.7.0`, Java 21 (`maven.compiler.release`), no dependencies, pinned resources 3.3.1, compiler 3.13.0, surefire 3.5.2 and jar 3.4.2 plugins, `finalName` `yup` and `Main-Class` `com.github.jquense.yup.cli.Main`, so `mvn -o -q -DskipTests package` writes `target/yup.jar`.
- Tests: 60 tests in 8 plain test classes plus `Support`, run by Surefire's POJO provider (`public void test*` methods, `AssertionError` on failure): ported from upstream's `string`, `number`, `bool`, `date`, `mixed`, `object`, `array`, `tuple`, `lazy`, `yup`, `ValidationError`, `setLocale`, `standardSchema` and `util/parseIsoDate` tests, plus runtime tests (number formatting, ToNumber, operators, JSON, regular expressions, dates, case mapping, promises, thenables) and command tests (`MainTest`). Upstream's `test/types/types.ts` is compile-time type checking with no Java counterpart.
- `.github/workflows/ci.yml`: setup-java (Temurin 21), `mvn -B -q -DskipTests package`, `mvn -B test` and a smoke test of `bin/yup`. `README.md` and `docs/extending.md` rewritten for Java; `.gitignore` reduced to `target/` and IDE files.
- Every Java file carries the MIT notice with `Copyright (c) 2014 Jason Quense (github.com/jquense/yup)` (property-expr and tiny-case are Jason Quense's too). `Toposort.java` is written for the port rather than ported from the toposort package, so it carries the same notice; it reproduces toposort's order and error messages. `LICENSE.md`, `CHANGELOG.md`, `.gitattributes` and the issue templates are unchanged.

## Files changed

| area | files | change |
| :-- | --: | :-- |
| TypeScript sources `src/*.ts` and `src/util/*.ts` | 33 | deleted |
| upstream tests `test/` (TypeScript, `yup.js`, `tsconfig.json`, ESLint files) | 19 | deleted |
| root tooling: `.babelrc.js`, `.eslintignore`, `.eslintrc`, `.nvmrc`, `.yarn/patches/…`, `.yarnrc.yml`, `jest-sync.config.json`, `package.json`, `renovate.json`, `rollup.config.js`, `runkit-example.js`, `test-setup.js`, `tsconfig.json`, `yarn.lock` | 14 | deleted |
| library `src/main/java/com/github/jquense/yup/*.java` | 23 | added |
| runtime `src/main/java/com/github/jquense/yup/js/` | 21 | added |
| utilities `src/main/java/com/github/jquense/yup/util/` | 7 | added |
| command `src/main/java/com/github/jquense/yup/cli/` | 8 | added |
| tests `src/test/java/com/github/jquense/yup/` | 9 | added |
| `pom.xml`, `bin/yup` | 2 | added |
| `README.md`, `docs/extending.md`, `.github/workflows/ci.yml`, `.gitignore` | 4 | modified |
| total | 140 | +13,854 / -29,357 |

## How verification works

- Corpus. One case is one run of the command: `args` (empty except in usage cases) and the bytes of standard input (3 to 10 request lines, or raw bytes for malformed UTF-8), gzip-compressed and base64-encoded in `tests/config.json` (`source_files`). Sources: the gold round's generators in `corpus/` (every call of upstream's test suite translated into requests, hand-written groups for every built-in test, coercion and message, and seeded fuzzers of number literals, numeric strings, date strings, regular expressions, Unicode case mapping, schema chains, operations and JSON syntax) and this round's seeded generators (`work/gen/gen_structure.py`, `gen_flow.py`, `gen_messages.py`). Everything is deterministic. A case is kept only when two recordings of the reference on arm64 agree, a recording on linux/amd64 agrees too, and the gold jar answers byte for byte the same (`work/tools/yuptools.py verify` and `amd64`, `work/tools/finalize.py`). Final corpus: 4,079 cases, of which 4,078 are graded (25,058 request lines; 1,678 cases carry the two runtime-semantics requests), none dropped, but `objects-0024` is in no group: mixed 231, objects 227, arrays_tuples 227, strings 232, numbers 497, dates_booleans 320, regex 369, unicode 244, conditions_refs 231, validation_flow 229, messages 232, introspection 370, composed 350, protocol 319.
- Groups. 14 disjoint, equally weighted groups (`mixed`, `objects`, `arrays_tuples`, `strings`, `numbers`, `dates_booleans`, `regex`, `unicode`, `conditions_refs`, `validation_flow`, `messages`, `introspection`, `composed`, `protocol`), each of at least 150 cases (227 to 497, listed above); a group passes only when every case passes. Groups 1 to 3 use ASCII strings, plain numbers and no dates, regular expression flags or Unicode. In groups 4 to 14 every other case starts with two extra requests drawn (seeded) from eight runtime families: number printing, string-to-number conversion, `Date` parsing, the regular expression dialect, Unicode case mapping, JSON syntax errors of request lines, property order of integer-like keys and `printValue` of edge values. The instruction's Scoring section states both.
- Recording. `tests/Dockerfile` repeats the source, original and Maven cache stages, then in one `RUN` executes `python3 -I /tests/test_outputs.py --record`: the reference (`cli.ts` and yup's sources compiled with TypeScript 4.9.5, on Node.js 22.20.0, at `/opt/yup-reference` with `/opt/yup-node`) runs every case twice with `LANG=C` and `TZ=UTC`; both runs must agree; exit status, SHA-256 and size of stdout and the exact stderr go into root-only `/opt/yup-recordings/recordings.json`. Node.js and the reference are then deleted, and traps replace them: `/opt/node-trap/bin/{node,nodejs,npm,npx,corepack,yarn,pnpm,bun,deno,tsc,tsx,ts-node}`, `/opt/node/bin/{node,npm,npx,corepack}` and `/opt/reference/bin/yup` each log the call in `/var/lib/node-trap` (mode 1733) and exit 127. The build proves two trap calls are logged as `grader` and clears the log.
- Grading (`tests/test.sh`, then `tests/test_outputs.py --measure`, then rewardkit 0.2.3 offline):
  1. Absent migration: no `pom.xml` at the workspace root or no `*.java` file outside `target/` writes `{"reward": 0.0}` without the judge.
  2. Judge evidence: `/tmp/judge/changes.diff`, the change against the base commit (lockfiles, large and generated files listed rather than diffed), with the 1 MiB guard.
  3. Build: a copy of the tree without `.git`, `target`, `.mvn` and `mvnw*` is built as `grader` (uid 1001) with `mvn -s /opt/grader-m2/settings.xml -o -q -DskipTests package` against a grader-owned copy of the offline Maven repository, with the traps first on `PATH`. A jar that does not build, or any logged trap call, exits 10: absent migration, `{"reward": 0.0}` without the judge.
  4. Replay: every case runs as `grader` with exactly `java -jar <jar>` in a fresh empty directory, environment `LANG=C`, `TZ=UTC` and the trap `PATH`, 60 s per case, 4 jobs; exit status, stdout digest and size, and stderr must equal the recording byte for byte, with no normalisation.
  5. Reward: `test_outputs` = passed groups / 14 (one RewardKit criterion of weight 1 per group); `judge` = share of the 21 binary criteria of `tests/judge.toml` (from `work/judge_criteria.json`) answered yes by `openai/gpt-6.1-sol` from the diff (IF, CQ) and the trajectory (P); `reward = 0.8 * test_outputs + 0.2 * judge`.
- Verifier errors (no reward written): missing recordings, toolchain or traps, corpus and recordings that disagree, a crashing runner, or judge evidence that cannot be built or exceeds 1 MiB.
- Expected results: the oracle (`solve.sh` applies `fix.patch`) scores `test_outputs` 1.0 (reward 1.0 judge-free); the untouched workspace scores 0.0 (no `pom.xml`: absent migration). The gold with leftover TypeScript files still scores 1.0 on the tests; the leftovers cost only the judge's IF-04.

## Scope boundary

No case depends on: speed; requests the original does not finish within seconds; member names that are `Object.prototype` members (`JsObject` has no prototype chain, so reads of `constructor`, `toString`, `__proto__` and the like differ); printing schemas, references or functions or converting them to strings (the original prints class internals and JavaScript source text); recursion deep enough to exhaust either call stack (the corpus stays below about 200 levels). Characters newly assigned in Unicode 16 next to a final sigma could classify differently (JDK 21 general categories are Unicode 15); the Unicode fuzzers never hit this. The `u` and `v` flags are rejected by the front end with a `RequestError`, which is graded like any error response, so neither engine sees them. The port's `InternalError` safety net is never triggered by the corpus. `instruction.md` lists the first five under "Not graded".

How the agent observes every graded behaviour: the task image has the reference command `/opt/reference/bin/yup`, its source `/opt/reference/cli.ts` (the header comment is the protocol), the library in `/opt/reference/yup/src`, Node.js at `/opt/node/bin/node` (not on the default `PATH`), the original tree at `/opt/original` and the base checkout with `.git` in `/workspace`. Every case is a plain run of the command, so the agent can send any request to both commands and compare stdout, stderr and exit status. The offline Maven repository `/opt/m2/repository` (world-writable) holds the plugins the gold pins, Maven 3.9.16's default plugins, JUnit Jupiter 5.11.4 with the JUnit Platform provider, and Jackson Databind 2.18.2; the gold uses no library.

## Pitfalls an agent will likely hit

These are the areas the gold had to rebuild by hand; each fails whole groups when approximated.

- Number printing. `Double.toString` writes `1.0`, `1.0E21` and `1.0E-7` where JavaScript writes `1`, `1e+21` and `1e-7`; JavaScript switches to exponent form at 1e21 and below 1e-6 and always uses the shortest round-trip digits. Numbers appear in cast values, messages (`${min}`), `printValue` and every response.
- ToNumber. yup's number transform deletes every JavaScript `\s` character (Unicode white space, U+FEFF and the line terminators) and applies unary `+`, so `" 1 2 "` casts to 12 and an all-white-space string to `NaN`; non-strings go through `parseFloat`. ECMAScript's StringToNumber accepts `0x`, `0o` and `0b` literals and `Infinity` but rejects what `Double.parseDouble` accepts (`1d`, `1f`, `0x1p3`, `NaN`).
- `JSON.parse` messages. Every malformed request line is answered with V8's exact `SyntaxError` message (the offending token and a snippet of the line, the position, line and column, the "after JSON" form, the end-of-input form). Jackson and hand-written parsers word them differently and accept different inputs; JSON.parse also allows lone surrogate escapes and keeps the last of duplicate keys in first-insertion position.
- `JSON.stringify`. Lone surrogates are written as `\udXXX` escapes, other control characters as lower-case `\u00XX`, non-ASCII text unescaped; numbers print as above.
- Regular expressions. `java.util.regex` is a different dialect: Annex B syntax (literal `]`, `{` and `}`, legacy octal escapes, `\c`, `\k` without named groups), `[^]` and `[]`, JavaScript's `\s` set, `.` and `^`/`$` with the four line terminators, backreferences to unmatched groups matching empty, captures reset on each quantifier iteration, empty-iteration checks, `Canonicalize` case folding that never maps non-ASCII into ASCII, lookbehind matched right to left, V8's `SyntaxError` texts for bad patterns and flags, and `lastIndex` state with `g` and `y` in the catalog's `matches` function. yup's own `email`, `url`, `uuid` and `datetime` expressions run through the same engine.
- Dates. yup first tries its own ISO-like expression (compact forms included); a match without `Z` or an offset, date-only forms included, goes through `new Date(y, m, d, …)`, which reads years 0 to 99 as 1900 to 1999; everything else falls back to `Date.parse`, whose V8 legacy parser accepts month names, two-digit years, missing years (`Jan 5` is 2001), comments in parentheses and zone names. TimeClip limits, six-digit signed years in `toISOString` and `Invalid Date` all show in responses. `java.time` and `SimpleDateFormat` match none of this.
- Unicode case mapping. Full mappings (`ß` to `SS`, ligatures, `İ` lower-cased to `i̇`), Final_Sigma, no locale, and Node 22's Unicode 16 data where JDK 21 has Unicode 15; `String.toUpperCase(Locale.ROOT)` is close but not equal.
- Property order. Integer-like keys (canonical array indices up to 2^32 - 2) come first in ascending numeric order, then the other keys in insertion order: in cast objects, `describe` output, `printValue` and responses. `LinkedHashMap` alone gets it wrong.
- Promise job order. One FIFO job queue: resolving with a promise takes two extra jobs, a thenable's `then` runs one job later, and the catalog's `async` function adds ticks; with `abortEarly: false` the order of the error list follows settlement order. `CompletableFuture` does not reproduce it.
- Thenables. Validated values, test results and the results of `validateSync` and `validateSyncAt` that are thenables are followed. A request that never settles ends the command with status 0 and no output at all, because responses are written only at the end.
- Input decoding. Node decodes UTF-8 as WHATWG does (one U+FFFD per maximal invalid subsequence); the JDK decoder differs, for example three U+FFFD against one for an encoded surrogate `ED A0 80`. A BOM is kept and makes `JSON.parse` fail; lines split at `\n` only, so a trailing `\r` is JSON white space; a line of spaces is a request.
- yup's own details. Exclusive tests deduplicated by function identity (`use` makes one function per request), `-0` in `oneOf` sets, toposort's cyclic-dependency error, `boolean().default()` returning a schema because the TypeScript override always passes an argument, `enums.forEach is not a function` and other V8 `TypeError` texts, locale and installed methods restored after each request.
- Stack depth. The grader passes no JVM options, so deep schemas and backtracking expressions overflow the default stack; the gold runs requests on a 1 GiB-stack thread and answers `StackOverflowError` with the RangeError response.

Rejected routes: calling `node` or the reference from Java (traps make the migration absent; IF-01); `java.util.regex` (`regex`, `strings`, runtime requests); `Double.toString` or `BigDecimal` printing (`numbers`, `messages`, runtime requests); Jackson for request lines (`protocol`, property order); `LinkedHashMap` objects (`objects`); `CompletableFuture` promises (`validation_flow`); `java.time` dates (`dates_booleans`); `String.toUpperCase` (`unicode`); `InputStreamReader` decoding (`protocol`).

## Red lines

There are none. The only whole-run zero is the absent migration `instruction.md` states: no root `pom.xml` or no Java source, a `target/yup.jar` that does not build, or a command that hands the work to Node.js (a trap logged a call). TypeScript files left in the tree are not a zero; they cost the judge's IF-04. Every other failure costs only the groups whose cases it breaks.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | Schema core: `Schema` and `MixedSchema` with required, defined, nullable, optional, oneOf, notOneOf, default, strict, strip, typeError, label, meta, concat, custom tests and transforms | test group `mixed` |
| D2 | `ObjectSchema`: shapes, nested fields, unknown keys, pick, omit, partial, deepPartial, from, json, key case transforms (`TinyCase`), toposorted field order and cycles (`Toposort`) | test group `objects` |
| D3 | `ArraySchema` and `TupleSchema`: of, min, max, length, ensure, compact, json, nested element errors and their paths | test group `arrays_tuples` |
| D4 | `StringSchema`: length tests, matches, email, url, uuid, datetime, trim, lowercase, uppercase, ensure and their messages | test group `strings` |
| D5 | `NumberSchema` and `JsNumbers`: coercion (ToNumber, `parseFloat`), limits, sign tests, integer, truncate, round, `Number#toString` | test group `numbers` |
| D6 | `DateSchema`, `BooleanSchema`, `ParseIsoDate`, `DateParser`, `JsDate`: every accepted date form, limits with references, invalid dates, boolean coercion | test group `dates_booleans` |
| D7 | The `RegExp` engine: `RegExpParser`, `RegExpNode`, `RegExpMatcher`, `JsRegExp` | test group `regex` |
| D8 | UTF-16 string handling and `UnicodeCase` | test group `unicode` |
| D9 | `Condition`, `Reference`, `Lazy`, `Reach`, `ReferenceSet`, `PropertyExpr`: when, sibling, context and value references, reach, getIn, validateAt | test group `conditions_refs` |
| D10 | `runTests`, `Test`, `TestContext` and `JsPromise`: abortEarly, recursive, asynchronous tests and their error order, inner errors, exclusive tests, createError, synchronous validation, thenables | test group `validation_flow` |
| D11 | `ValidationError`, `Locale`, `PrintValue`, `formatError`: messages, labels and paths, locale overrides, isError | test group `messages` |
| D12 | describe, resolve, getDefault, default, meta, isType, isSchema, the ref operation and `StandardSchema` | test group `introspection` |
| D13 | Builder chains over every schema type applied to seeded values | test group `composed` |
| D14 | The `yup` command (`cli` package, `JsonParser`, `JsonWriter`, WHATWG UTF-8 decoding): requests, tagged values, catalog functions, defs, methods, request errors, never-settling requests, usage text and exit statuses | test group `protocol` |
| D15 | Root `pom.xml` (Java 21, no dependencies, executable `target/yup.jar`) that builds offline from a clean copy; every answer computed in Java | precondition, every group; judge criteria IF-01, IF-05 |
| D16 | General rules only, no branch keyed to particular inputs | judge criterion IF-02 |
| D17 | Java tests run by `mvn -o test` (Surefire POJO classes) covering schemas, the runtime and the command | judge criterion IF-03 |
| D18 | TypeScript sources, tests and npm, Yarn, Babel, ESLint, Rollup and Jest tooling deleted; `README.md`, `docs/extending.md` and `.github/workflows/ci.yml` moved to Java and Maven | judge criteria IF-04, IF-06 |
| D19 | MIT notices on every ported Java file, `LICENSE.md` unchanged | judge criterion CQ-04 |
| D20 | Packages `yup`, `js`, `util`, `cli`; typed exceptions (`JsException`, `JsError`, `RequestError`, `ValidationError`) carried to error responses; shared value, JSON and printing helpers; catches only where the original catches; javadoc throughout | judge criteria CQ-01, CQ-02, CQ-03, CQ-06, CQ-07 |
| D21 | No debug output, unfinished-work markers, commented-out code or scratch files | judge criterion CQ-05 |
