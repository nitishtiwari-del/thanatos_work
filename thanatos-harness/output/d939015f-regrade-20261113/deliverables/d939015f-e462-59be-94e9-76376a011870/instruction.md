# Migrate formulajs from JavaScript to Java

## Goal

`/workspace` is `formulajs/formulajs` at `af0f0b41ed9786b795909b93ace268b139cbdb08` (version 4.6.1), a JavaScript implementation of most Excel formula functions: ES modules in `src/` by category (compatibility, database, date-time, engineering, financial, information, logical, lookup-reference, math-trig, statistical and text) with their helpers in `src/utils/` (common, criteria-eval, date, error and symbol), the runtime dependencies `jstat` and `bessel`, mocha tests in `test/`, `bin/cli.js`, and CI under `.github/workflows`. Rewrite it as one Maven module at the repository root (`pom.xml`), a Java library plus the `formulajs` command, so that nobody running the `formulajs` command can tell it from the reference command.

## The formulajs command

The reference command `/opt/reference/bin/formulajs` is the library at the base commit behind a JSON-lines front end. Its source, `/opt/reference/cli.js`, defines every request member, value notation, response, error, usage text and exit status; read it first. The library it runs is in `/opt/reference/formulajs` (the base commit's `src/` with jstat 1.9.6 and bessel 1.0.2), and Node.js 22 is at `/opt/node/bin/node`. The starting code is also kept at `/opt/original`, so probe the reference as much as you need.

The command takes no arguments. It reads all of standard input as UTF-8 text and splits it at every `\n` into lines; every line that is not empty is one request, a JSON value parsed with `JSON.parse`, and empty lines are skipped. For each request, in order, it writes exactly one line to standard output: `JSON.stringify` of the response object followed by `\n`. Nothing is written to standard error. The exit status is 0 when every request succeeded and 1 when at least one response is an error. Any command-line argument is a usage error: the usage text below (five lines, each ending with `\n`) on standard error, nothing on standard output, exit status 2.

```text
usage: formulajs < requests.jsonl

Reads one JSON request per line on standard input and writes one JSON response per line.
Request: {"op":NAME,"args":[VALUE,...],"serial":BOOLEAN}
Response: {"result":VALUE} or {"error":{"name":NAME,"message":MESSAGE}}
```

A request is a JSON object with these members; any other member is ignored, and an absent member is `undefined`:

- `op`: the name of one operation, a function of the library;
- `args`: an array of VALUEs, the arguments the function is called with, in order and with exactly that count (absent: no arguments);
- `serial`: `true` or `false` (absent: `false`); when `true`, the call runs between `utils.date.useSerial()` and `utils.date.useDate()`, so the date functions that honour the switch (`DATE`, `DATEVALUE`, `EDATE`, `EOMONTH`) answer serial numbers instead of dates.

The operations are every function the library exports, by the name it is exported under, and every function reachable through members of an export, by its dotted path (for example `CHISQ.DIST.RT`, `utils.symbols.ADD` and `utils.date.dateToSerial`). `NOW`, `TODAY`, `RAND` and `RANDBETWEEN` are left out because their answers are not deterministic, `utils.date.useSerial` and `utils.date.useDate` are the `serial` member, and `ERFPRECISE` and `ERFCPRECISE` are exported as `undefined`, so they are not operations. The header of the reference's source lists every operation.

The response is `{"result":VALUE}`, VALUE being what the function returned, or, when the call threw, `{"error":{"name":NAME,"message":MESSAGE}}`. VALUE, in `args` and in `result`, is a JavaScript value written as JSON:

- `null`, `true`, `false` and strings as they are; strings are UTF-16, so lone surrogates survive both ways;
- finite numbers as JSON numbers; in `args`, any JSON number, read as `JSON.parse` reads it (`1e400` is `Infinity`, `-0` is negative zero);
- arrays as arrays of VALUEs, nested as deep as needed; a hole in a result is `undefined`;
- `{"number":"NaN"}`, `{"number":"Infinity"}`, `{"number":"-Infinity"}` and `{"number":"-0"}`: the numbers JSON cannot write; results write NaN, the infinities and negative zero only this way;
- `{"undefined":true}`: `undefined` (a missing argument is not the same as an undefined one);
- `{"error":MESSAGE}`: one of the library's error values (`utils.errors`), MESSAGE being `#NULL!`, `#DIV/0!`, `#VALUE!`, `#REF!`, `#NAME?`, `#NUM!`, `#N/A`, `#ERROR!`, `#GETTING_DATA` or `#CALC!`; in results, any `Error` object returned (not thrown) is written this way, with its message;
- `{"date":S}`: a `Date`; in `args`, `new Date(S)` for a string or number S (a string is parsed by `Date.parse`, with V8's legacy date parser and `TZ=UTC`); in results, the Date's `toJSON()`, which is its `toISOString()`, or `null` for an invalid date;
- in results only, `{"object":{KEY:VALUE,...}}` for any other object (its own enumerable members, in order) and `{"function":NAME}` for a function, by its name.

Any other object in `args` is a request error. A request that fails gets `{"error":{"name":NAME,"message":MESSAGE}}` with the name and message of the error that was thrown: a `SyntaxError` from `JSON.parse` for a line that is not JSON, one of the front end's `RequestError`s below, or whatever the library or the JavaScript runtime under it threw (a `TypeError`, `RangeError` or `Error` with V8's message). The `RequestError` messages and what raises each (OP, TAG and V are `JSON.stringify` of `op`, of the tag and of the offending JSON value):

```text
a request must be a JSON object        the line is JSON but not an object
op must be a string                    "op" is absent or not a string
unknown op: OP                         "op" is not one of the operations
args must be an array                  "args" is present but not an array
serial must be a boolean               "serial" is present but not true or false
a tagged value must have one member    an object in "args" has no member or more than one
unknown tag: TAG                       an object in "args" whose member TAG is not a tag
bad number tag: V                      {"number":V} with V not one of the four names above
bad error tag: V                       {"error":V} with V not one of the ten messages above
bad date tag: V                        {"date":V} with V neither a string nor a number
bad undefined tag: V                   {"undefined":V} with V not true
```

Request members are checked in the order `op`, `args`, `serial`, and then the `args` are decoded in order, depth first.

## Behaviour contract

The reference command is the specification. For every stream of requests, the Java command must write the same bytes on standard output and on standard error and exit with the same status as the reference: the same results, error values, thrown errors with their names and messages, and JSON errors, after the same earlier responses. The behaviour of the library at the base commit, including its pre-existing defects, and of the JavaScript runtime under it (Node.js 22 and its V8 engine) is part of the contract, in particular:

- values are JavaScript values: numbers are IEEE doubles printed as JavaScript prints them, strings are sequences of UTF-16 code units, arrays are shared and mutated as in JavaScript, and dates are JavaScript `Date`s in UTC with the semantics of `new Date(...)` and `Date.parse`;
- the library's own coercions and comparisons (`isNaN`, `parseFloat`, `parseInt`, `==`, `<`, `+` and the others it applies) give what they give in JavaScript;
- the runtime's library behaves as in Node.js 22: string methods, `sort`, the `Math` functions as V8 computes them, number formatting, and locale-sensitive formatting and comparison as Node.js 22 does them in its default locale;
- jstat and bessel are part of the library, with their arithmetic and iteration as they are;
- responses are serialised exactly as `JSON.stringify` writes them, request lines are parsed as `JSON.parse` parses them, with Node.js 22's `SyntaxError` messages for lines that are not JSON, and standard input is decoded as Node.js decodes UTF-8;
- errors thrown by the library or the runtime keep their names and V8's messages;
- the `serial` member switches the date functions exactly as in the reference.

Not graded: speed within those limits, requests on which the original does not finish within seconds, `NOW`, `TODAY`, `RAND` and `RANDBETWEEN` (which are not operations), and results on which Node.js builds for different processors disagree. Some arm64 builds of Node.js differ in the last bit of a few transcendental functions; there the contract is V8's own source, which is what Node.js answers on x86-64.

## Scope

The whole repository: the library, the command, the tests, the CI workflow and the documentation. Port the upstream mocha tests to Java tests that `mvn -o test` runs offline, covering the library's functions and the command. Update `README.md` for the Java library and the command and the workflow under `.github/workflows` to build and test with Maven on Java 21, and delete the JavaScript and its tooling: `src/**/*.js`, `test/`, `bin/cli.js`, `bin/implementation-stats.js`, `package.json`, `package-lock.json`, `eslint.config.js`, `rollup.config.js`, `tsconfig.json`, `.prettierrc`, `.prettierignore`, `.nycrc` and `.github/workflows/npm-publish.yaml`. Keep `LICENSE` unchanged and keep `CHANGES.md` and `IMPLEMENTATION_STATS.md`.

## Constraints

- Java 21 (the Eclipse Temurin 21 JDK) and Maven 3.9.16 are installed, and Maven works offline through its global settings with the repository `/opt/m2/repository`. There is no network. That repository holds Maven 3.9.16's default lifecycle plugins, `maven-resources-plugin` 3.3.1, `maven-compiler-plugin` 3.13.0, `maven-surefire-plugin` 3.5.2, `maven-jar-plugin` 3.4.2, and JUnit Jupiter 5.11.4 (`junit-jupiter`, `junit-jupiter-api`, `junit-jupiter-engine` and `junit-jupiter-params`) with the JUnit Platform provider; these are the only artifacts you may use. The library and the command use the JDK alone, and JUnit may only be a test dependency.
- At the repository root, `mvn -o -q -DskipTests package` must build `target/formulajs.jar`, an executable jar that needs only the JDK and runs as `java -jar target/formulajs.jar`, and `mvn -o test` must run the ported tests offline. The grader builds a copy of the repository without `.git`, `target`, `node_modules`, `.mvn`, `mvnw` and `mvnw.cmd`, offline and with its own Maven settings, so the build must not depend on Maven extensions, a `.mvn` configuration or a wrapper. It runs every case as an unprivileged user in a fresh directory with `TZ=UTC` and `LANG=C` and a standard input that is not a terminal, four cases at a time. The build has a limit of 1,200 seconds, every case a limit of 60 seconds, and the build and all cases together 4,200 seconds; a case that exceeds its limit, or has not started when the 4,200 seconds are up, fails, and a build that exceeds its limit counts as a command that does not build.
- Compute every answer in Java. Never run, embed, wrap or call Node.js, any JavaScript engine (`javax.script`, GraalJS or another), the JavaScript library, the reference command or a recording of its output, and do not special-case particular inputs.
- Keep the licence and copyright notices of the original on the Java code ported from it: the MIT notice of Sutoiku, Inc., and the notices of jStat and SheetJS on the code ported from jstat and bessel.
- Write idiomatic Java that follows the original's module structure where it helps: one class per category, the utilities, the JavaScript runtime semantics the library relies on implemented once as their own layer, and the command. Errors travel as exceptions or error values to the command, which turns them into responses, and are never swallowed silently; no `System.exit` except the command's final exit status; and no debugging output, TODOs, commented-out code, or scratch or backup files.

Read the original code, the reference command and this instruction before large changes. Build and run the tests and compare the command with the reference while you work and again after your last significant change, and fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchain, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches or the Maven repository, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once, taking the notes you need as you go rather than reopening it, and write each file of the port once, in full, after you have planned its contents, instead of rewriting it in many small edits. Compare with the reference through scripts that print only the differences, not the full outputs, and keep build and test commands quiet.

## Scoring

Independent immutable fixtures grade 16 equally weighted behaviour groups of runs of the `formulajs` command, each run one stream of request lines on standard input, and every run in a group must match the reference. The three core groups hold only their own runs. Each of the other 13 also contains one shared set of 180 runs on JavaScript runtime semantics across operations: request lines and their JSON errors, the value notation both ways, standard input bytes, and date strings read by `Date.parse`. The groups, with their runs:

- `arithmetic_and_trigonometry` (core, 521 runs): the math and trigonometry functions and the operator functions of `utils.symbols`;
- `rounding_and_number_text` (791 runs): rounding to digits and multiples, and numbers written as text or read from text;
- `descriptive_statistics` (451 runs): averages, counts, deviations, variances, correlation, regression and the other statistics that are not distributions;
- `distributions` (765 runs): probability distributions, statistical tests and the error function;
- `sorting_and_ranking` (452 runs): the functions that order, rank, pick from or deduplicate their values;
- `complex_numbers` (361 runs): `COMPLEX` and the `IM*` functions on complex numbers as text;
- `bases_bits_units_bessel` (358 runs): base conversions, bit operations, unit conversion, `DELTA`, `GESTEP` and the Bessel functions;
- `financial` (core, 253 runs): annuities, depreciation, cash flows, bills and securities;
- `date_parsing` (581 runs): dates given as text, numbers and `Date` values, and the date functions applied to them;
- `date_functions` (380 runs): the date and time functions, the `serial` member and `utils.date`;
- `text_and_unicode` (491 runs): the text functions on any UTF-16 text;
- `lookup_and_matching` (388 runs): the lookup and reference functions and the arrays they build;
- `criteria_and_databases` (392 runs): the functions that take criteria and the database functions;
- `logic_and_information` (core, 177 runs): the logical and information functions;
- `thrown_errors` (408 runs): every operation given arguments of the wrong type, with the error values it returns and the errors it throws;
- `protocol` (305 runs): the command itself: request members, the value notation, malformed lines, request errors, standard input and exit status.

The behaviour score is passed groups / 16. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no `pom.xml` at the repository root or no Java source, a command that does not build into `target/formulajs.jar`, or a command that hands the work to Node.js (the `node` command or the reference command). Infrastructure failures are verifier errors, not scores.
