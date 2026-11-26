# Commons CLI — JavaScript port (in progress)

This is the JS port of Apache Commons CLI 1.11.0 (base `d74613321325f6081fa0206c4ab608ab65d80e2e`), plus the
`commons-cli` command that speaks the reference harness protocol (`/opt/reference/ReferenceCli.java` header = the
complete protocol spec: ops, value encodings, call signatures, result shapes, errors, usage text).

## Layout
- `src/main/js/org/apache/commons/cli/` — the library, one ES module per Java class.
- `src/main/js/internal/java/` — Java runtime behaviour the library leans on: `numbers.js` (Number/BigInteger/
  BigDecimal + exact shortest-digits rendering), `dates.js`, `format.js` (java.util.Formatter), `objects.js`
  (JChar/hashCode/toString), `chars.js`, `exceptions.js` (Error subclasses carrying the Java binary class name),
  `paths.js`, `urls.js`.
- `src/main/js/internal/front/` — the command's front end (JSON request/response protocol).
- `src/main/js/index.js` — the package entry point; `bin/commons-cli.js` — the `commons-cli` bin.
- `src/test/js` — `node:test` ports of the Java tests.

## The command protocol (see the ReferenceCli.java header for the full text)
- No arguments; anything else → the usage text on stderr, exit 2. Reads stdin as UTF-8, splits at "\n", answers
  each non-empty line with one line of ASCII-only JSON + "\n". Exit 0 unless an error was reported, then 1.
- Response JSON: members in the header's order; strings escape `"` `\` `\b \t \n \f \r` and every other unit < 0x20
  or ≥ 0x7f as `\uXXXX` (lower-case hex); numbers in decimal; nothing extra on stderr.
- `{"op": ...}` ops: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,
  optionFormatter, textHelp, textStyle.
- Errors: `{"error":{"name": binary class name, "message": getMessage() (null when none)}}`; the front end's own
  errors are `RequestError`. A top-level error aborts the request (earlier results are not reported). Per-call
  errors become `{"error": ERR}` inside `results`.
- The front end's stdout/stderr capture: the library's `System.out`/`System.err` output appears as the response's
  `stdout`/`stderr` members (each only when non-empty, after every other member).
- Exit status 1 when any error was reported, at the top level or inline in a result list.

## Porting conventions
- Keep the Apache licence header of the original file on the ported code.
- Follow the Java class structure; private state as JS fields; builders return `this`.
- Exceptions: `Error` subclasses in `internal/java/exceptions.js` and `.../cli/exceptions.js` that carry the Java
  binary class name and the Java message — never swallow one the original lets through.
- No mutable module-level state beyond what the original keeps static (OptionBuilder's static builder is the one
  case: every `"optionBuilder"` spec resets it by creating its option).
- Node.js 22, ES modules, no npm dependencies, only built-in imports (`node:test` in tests).

## Verified behaviours (probe results)
- `String.format` driver: the whole format string is parsed before anything is written; a malformed specifier
  anywhere throws `UnknownFormatConversionException` naming the character after the `%`. A lone trailing `%`
  names the conversion `%`. `%<` reuses the argument the last specifier took (ordinary specifiers update it,
  `%n`/`%%` do not); the ordinary sequence is independent of `%n$`.
- `MissingFormatArgumentException` message: `Format specifier '%s'` (the specifier as written).
- `%g` of a BigDecimal: the zero test is `BigDecimal.equals` (value AND scale), so `new BigDecimal("0.0")` is NOT
  zero and prints scientifically (`0.00000e-01`).
- Date/time: `calendarFields` (internal/java/dates.js) gives Julian-calendar fields before the 1582 cutover;
  BC years print as `1 - year`; `%tY` is the year padded to four digits; `T` uppercases the whole result.
- The date argument must be a `Long` (an `Integer` → `IllegalFormatConversionException`).
- `shortestDigits` (numbers.js) is exact BigInt interval arithmetic; it matches the JDK on 9594/9604 probes. The
  ten known diffs are the smallest subnormals (double significands 1, 2, 10, 12, 14, 16, 18, 20 and the float
  ones), where the JDK's alignment (R = round(v × 10^(-floor(e·log10 2)))) prints two digits where one would
  round-trip. Accepted residual risk.
- `Converter.NUMBER` = `s.indexOf('.') != -1 ? Double.valueOf(s) : Long.valueOf(s)` — floats never come from it.

## Probe harnesses (outside the repo, in /tmp/dprobe)
- `fmtharness.mjs` + `diff.py`: the 17,704-case format corpus diff (now 358 diffs, all the three smallest
  subnormals). Run: `python3 diff.py` (compares against `corpus_expected.txt`).
- `sdcheck2.mjs` (random-doubles shortest-digits vs the JDK's `DoubleToDecimal.split` probe),
  `flcheck.mjs` (float rendering vs the reference), `genrand.py`, `SplitProbe.java`.
