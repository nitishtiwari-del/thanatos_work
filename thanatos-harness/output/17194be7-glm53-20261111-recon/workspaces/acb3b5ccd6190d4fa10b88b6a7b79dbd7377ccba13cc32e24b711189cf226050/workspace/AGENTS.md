# yup Java port — working notes

Task: port jquense/yup (TypeScript, v1.7.0) to one Maven project (Java 21) whose `target/yup.jar`
runs a JSON-lines `yup` command byte-identical to `/opt/reference/bin/yup` (yup behind
`/opt/reference/cli.ts`). Reference sources: `/opt/reference/yup/src` (library), `/opt/reference/cli.ts`
(command spec). Node 22 at `/opt/node/bin/node`. Probe/compare with scripts that print only diffs.

## Project layout (created by this port)
- `pom.xml` — Java 21, offline (`/opt/m2/repository`), no external deps, `target/yup.jar` via jar plugin + Main-Class.
- `src/main/java/com/jquense/yup/js/` — the JavaScript runtime semantics we rebuild: values, promises/event loop,
  JSON (V8 SyntaxError messages), numbers (ECMAScript ToString), strings (case mapping/trim), dates (V8 parse/print),
  regexp (full Annex B non-unicode engine with V8 error messages), PropertyExpr, TinyCase, Toposort ports.
- `src/main/java/com/jquense/yup/` — the library port: Schema, Mixed/String/Number/Boolean/Date/Object/Array/Tuple
  schemas, Lazy, Reference, Condition, ValidationError, Locale, StandardSchema, utils (createValidation, printValue,
  reach, sortFields, sortByKeyOrder, cloneDeep, parseIsoDate, parseJson, ReferenceSet).
- `src/main/java/com/jquense/yup/cli/` — the command: Main, RequestError, decode/E encode, the function catalog,
  schema expressions, method installation, usage text.
- `src/test/java/...` — JUnit 5 ports of the original test suite plus command-level tests.

## Key behaviours pinned by probing the reference (all verified against Node 22)
- JSON.parse V8 error messages: two families — position messages
  (`Expected property name or '}' in JSON at position N (line 1 column N+1)`, `Expected ':' after property name…`,
  `Expected ',' or '}' after property value…`, `Expected double-quoted property name…`, `Expected ',' or ']' after array element…`,
  `Unexpected end of JSON input`, `Unexpected number in JSON…`, `Unterminated fractional number…`,
  `Exponent part is missing a number…`, `No number after minus sign…`, `Unterminated string…`,
  `Bad escaped character…`, `Bad Unicode escape…`, `Bad control character in string literal…`,
  `Unexpected non-whitespace character after JSON…`) and token messages
  (`Unexpected token 'C', "SNIPPET" is not valid JSON`; C is the failing character; input exactly `NaN`,
  `Infinity` or `undefined` → `"NaN" is not valid JSON`).
  Snippet rule: whole input when length ≤ 20 UTF-16 units; else window `[max(0,p-10), min(n-1,p+9)]`
  with `...` outside the quotes on the truncated side(s). Positions count UTF-16 code units; lone surrogates kept raw.
- Numbers: ECMAScript ToString(double) — shortest round-trip digits, exponent when exp < -6 or ≥ 21, `e+NN` form.
- Case mapping: Java `String.toUpperCase/toLowerCase(Locale.ROOT)` matches Node for every code point except 54
  added in Unicode ≥ 15.1 (U+019B, U+0264, U+1C89, U+1C8A, U+A7CB–U+A7DC, U+10D50–U+10D85, mirrored pairs) — see
  `Strings` override table.
- trim: 0x09-0x0D, 0x20, 0xA0, 0x1680, 0x2000-0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF only.
- RegExp (no u/v flags — CLI rejects them before the engine): Annex B escapes (`\c` rules: pattern `\c[A-Za-z]` =
  control, class `\c[0-9A-Za-z_]` = control, otherwise literal `\` then re-lex `c`; legacy octal `\1`-`\7` when no
  such group; `\8`/`\9` literal; `\0` NUL; `[]` never matches, `[^]` matches all). Class atom ranges: if either side
  is a class escape (`\d` etc.) the `-` is literal; single-char atoms make a real range (out-of-order → SyntaxError).
  Error messages: `Invalid regular expression: /SRC/FLAGS: <msg>` with msgs: `Unterminated group`, `Unmatched ')'`,
  `Unterminated character class`, `Range out of order in character class`, `numbers out of order in {} quantifier`,
  `Nothing to repeat`, `Invalid capture group name`, `Duplicate capture group name`, `Invalid named capture referenced`,
  `Invalid group`, `\ at end of pattern`. Flags: invalid → `Invalid flags supplied to RegExp constructor 'GG'`;
  valid flags normalize to sorted `dgimsy`.
  Lookbehind: reverse the term sequence within each alternative; alternatives stay in original order; assertions are
  evaluated at the current (leftward) position. `.` excludes only LF CR LS PS. `\s` set as above; `\w`/`\d`/`\b` ASCII.
- Date.parse (V8): ISO path first — `[+-]YYYY(±6-digit extended) [-M][-D] [T |space] HH:mm[:ss[.f+]] [Z|±HH[:]MM]`,
  must consume the whole input (no trailing whitespace); date-only → UTC; datetime w/o tz → local (TZ=UTC).
  Legacy path: tokens (numbers, month names ≥3 letters case-insensitive, AM/PM, GMT/UTC/UT/Z, US tz abbreviations
  EST/EDT/CST/CDT/MST/MDT/PST/PDT, parenthesised text skipped, separators - / , : whitespace). Number roles: with a
  month name present the numbers are day then year; otherwise a bare number ≤ 12 is the month (default year 2001),
  13–31 needs a month, ≥ 32 (or ≥ 3 digits) is the year; years with 1-2 digits normalize (<50 → +2000, else +1900).
  3 numbers: first is the year if it can only be a year (≥ 32 or ≥ 3 digits?), else month/day/year. Hours ≤ 24,
  minutes ≤ 59, seconds ≤ 60 (60 → 0), day ≤ 31 (values overflow via date arithmetic). No trailing garbage allowed
  after ISO but the legacy parser skips surrounding whitespace. Max range ±8.64e15 ms (year 275760-09-13).
- V8 runtime errors: `Cannot read properties of undefined (reading 'x')` / `…null…`, `Cannot set properties of
  undefined (setting 'x')` / `…null…`, `Cannot convert undefined or null to object`, `X is not a function`,
  `Do not know how to serialize a BigInt`, `Converting circular structure to JSON…`.
- CLI protocol details: usage text saved at `/tmp/usage-ref.txt`; exit 0 all ok, 1 any error response, 2 with args
  (usage on stderr, nothing on stdout). Empty lines skipped. A request whose promise can never settle → the command
  exits 0 with NO output at all (Node runs out of work).

## Gotchas to keep
- `clone()` while `_mutate` is on mutates in place (`withMutation`).
- `spec` is a JS-like object: `'default' in spec` decides whether ObjectSchema invents a default from `_nodes`
  (toposorted → reversed → `['b','a']` for {a,b}); `label`/`meta` may hold arbitrary decoded values.
- describe() key order: meta, label, optional, nullable, default, type, oneOf, notOneOf, tests (+ fields/innerType last).
- ValidationError with truthy disableStack is NOT an Error instance (`native: false` in EV) but still passes
  `instanceof yup.ValidationError` (Symbol.hasInstance) and `ValidationError.isError` (name check).
- E() encodes: undefined {$undefined}, ±0/NaN/±Infinity {$number}, bigint, symbol (E(description)), function
  {$function:name}, Date, RegExp, schema {$schema:type}, ref {$ref:key}, ValidationError, Error, array (holes → $hole),
  plain object in property order (wrapped in $object when a key starts with $).
- toposort.array(nodes, edges) visits from the END; sortFields reverses → fields order for {a,b} is ['b','a'].
- property-expr's SPEC_CHAR_REGEX is a module-global /g regex whose lastIndex leaks between calls (replicate!).
- Array.prototype.sort is stable (TimSort) — object field errors are sorted by sortByKeyOrder with Infinity for
  unmatched paths.

## Fixed during the parity work (see also git history)
- `Validation.copyParams` must skip null/undefined sources (an object spread of them adds nothing) —
  `Js.objectKeys` keeps the `Cannot convert undefined or null to object` TypeError.
- `InternalOptions.path` defaults to `Undefined.VALUE` (the destructuring `path = ''` then applies).
- `ValidationError.params` defaults to `Undefined.VALUE`; `ValidationError` implements `HasOwnKeys`.
- `JsArray.own("length")` returns the length (an own non-enumerable member) — `arr.length` reads broke
  every array test before this.
- `JsValues.toArray` also unwraps a `java.util.List` (`[].concat(list)`).
- `StandardSchema` issue lists are `JsArray`s.
- `Json.stringify(value, replacer, gap)` starts at depth 0 (printValue's indent was doubled).
- `ObjectSchema.clone` assigns a fresh fields map (`{...this.fields}`, and `{...null}` is `{}`) because the
  base constructor's `withMutation` runs before subclass field initialisers.
- `ObjectSchema.describe`/`describe` of a non-schema field: `TypeError "value.describe is not a function"`
  (call-site text), and `reach`/`getIn` use `"yup.reach(...).describe is not a function"` /
  `"result.schema.describe is not a function"`.
- `Reach.getIn` resolves the schema at every part; a non-schema there raises
  `TypeError "schema.resolve is not a function"`.
- The string schema's coerce transform keeps null as null (`value != null && value.toString ? … : value`).
- `Schema.runTransforms` passes its arguments as `Arrays.asList` (they may be null).
- `array`/`tuple` nested validation reads `options.originalValue` with `Js.isNotNull` (JS `!= null`).
- `isSchema` answers the value itself (`obj && obj.__isYupSchema__`), so the `isSchema` op encodes
  `JsValues.isSchemaRaw`.
- The locale's `notType` messages are named functions (`JsFunction.named`).
- `meta` operation calls the `meta` member (not a property read); `LazySchema` implements `HasOwnKeys`
  (`builder`, `type`, `__isYupSchema__`, `spec`, `_resolve`) so `isSchema(lazy)` is true.
- `LazySchema.meta(obj)` mutates the ORIGINAL meta object (its clone's spec shares it) — a pre-existing
  defect to keep.

