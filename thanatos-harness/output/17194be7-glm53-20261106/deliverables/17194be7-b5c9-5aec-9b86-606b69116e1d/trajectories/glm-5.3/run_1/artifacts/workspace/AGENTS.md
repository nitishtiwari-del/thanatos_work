# Notes for the yup Java port

## Layout
- `pom.xml` at the root builds Java 21, `target/yup.jar` is the executable jar
  (`mvn -o -q -DskipTests package`). Sources in `src/main/java`, tests in `src/test/java`.
- `com.jquense.yup.js` — the JavaScript runtime behaviour we rebuild: values (Js, JsNumber,
  JsString, JsDate, JsArray, JsObject, JsFunction, JsError, JsRegExp, Promise), JSON (JsJson),
  UTF-8/UTF-16 handling (Utf8, CaseTables), microtask order (Microtasks).
- `com.jquense.yup.js.regexp` — the RegExp dialect: RegexNode (AST), RegexParser, RegexMatcher,
  JsRegExp.
- `com.jquense.yup` — the schema layer (the port of the TypeScript library).
- `com.jquense.yup.cli` — the JSON-lines command (`Main`).

## Pinned V8/Node 22 semantics (probed empirically, do not guess)
- JSON parse errors: `... in JSON at position N (line L column C)`; the "Unexpected non-whitespace
  character after JSON" message has no "in JSON"; positions are code-unit offsets.
- JSON.stringify escapes lone surrogates as `\udXXX` but keeps valid pairs; `String(-0)` is "0".
- Number printing: shortest round-trip digits (fewest, then closest, tie → even last digit),
  computed with BigDecimal (`JsNumber.shortestDigits`); plain form for 1 ≤ n ≤ 21, `0.000ddd`
  down to n = -6, exponential otherwise; Java's `Double.toString` is NOT shortest (4.9e-324).
- Decimal literal parsing: `digits` + `E(exponent - fractionDigits)` keeps IEEE rounding; the sign
  must be re-applied (`toNumber`).
- RegExp error message: `Invalid regular expression: /source/flags: message` (the source is not
  escaped, the flags are included). The pattern compiles before the flags are validated
  ("Invalid flags supplied to RegExp constructor '...'").
- RegExp error precedence: parse errors in text order; a group's NAME is registered only after its
  body parses (so `(?<a>(?<a>x)(?<b>{2,1}))` reports the quantifier error, while
  `(?<a>x)(?<a>y){1,0}` reports the duplicate). Then "Duplicate capture group name" beats
  "Invalid named capture referenced" (both after the parse). `\k<` + a malformed name →
  "Invalid capture group name"; `\k` + anything else in a pattern that names a group →
  "Invalid named reference"; with no named groups `\k` is the literal 'k' and the rest parses as
  itself. `\k` inside a class + named groups → "Invalid escape".
- Quantifier errors: assertion quantified → "Nothing to repeat"; then "numbers out of order in {}
  quantifier"; then a look-behind quantified → "Invalid quantifier". A non-capturing group wraps
  its body, so `(?:(?<=a))+` is legal.
- `(?` at the end → "Invalid group"; `(?<` → "Invalid capture group name"; a trailing `\`
  (anywhere, even in a class) → "\ at end of pattern".
- `\c` inside a class: the control form only for `\w` characters; otherwise the literal
  backslash + 'c' + the char. Outside a class, `\c` + a non-letter matches nothing.
- Back references: the escape's first digit must be non-zero and the whole number ≤ the total
  captures (named groups count); otherwise the legacy octal (`\0` NUL unless an octal digit
  follows, `\NNN` ≤ 3 digits, `\8`/`\9` are identity escapes).
- Group names: each `\uXXXX`/`\u{X}` escape is one code unit; ID_Start/ID_Continue per code unit
  (`Character.isUnicodeIdentifierPart` lies — use the categories), so surrogate pairs and braced
  escapes past the BMP are invalid names; `\u{110000}` → "Invalid Unicode escape".
- Case-insensitive classes: a range matches any member of the input character's case class
  (itself, its canonical form, and the lower case of that form). Canonicalize is the simple
  uppercase unless that crosses the ASCII boundary.
- `String.prototype.search` honours the `y` flag but not lastIndex.
- The reference command rejects the `u` and `v` flags with RequestError
  "the u and v flags are not supported" before compiling.

## Harnesses (in /tmp/jt, not part of the repository)
- `T.java` spot tests, `Cmp.java` + `node.js` fixed suites, `Gen.java`/`Gen2.java` random regex
  case generators, `GenRun.java`/`GenRun2.java` + `noderand.js`/`noderand2.js` differential runs,
  `N.java` + `nodenum.js` number printing, `RD.java` AST dump, `both.sh` single-pattern compare.
- The regex engine is validated at 0 mismatches over ~60k random cases and the fixed suites.

## Env quirks
- Long terminal heredocs truncate: use the file editor or `cat > file` and verify the size.
- The file editor cannot overwrite a file: `rm` first.
- `cd X && cmd` chains sometimes swallow output: run commands separately.
- Node 22: `/opt/node/bin/node`; the reference: `/opt/reference/bin/yup`; its source:
  `/opt/reference/cli.ts`; the library: `/opt/reference/yup/src`.
