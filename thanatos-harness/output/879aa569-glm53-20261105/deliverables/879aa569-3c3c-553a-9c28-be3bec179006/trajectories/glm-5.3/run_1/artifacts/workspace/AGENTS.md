# html2text Java port — working notes

Rust `html2text` 0.17.4 (css feature) ported to Java 21 / Maven. The grader
runs `bin/html2text` and compares bytes with `/opt/reference/bin/html2text`
(JSON-lines protocol defined in `/opt/reference/src/main.rs`).

## Build and test

- `mvn -o -q -DskipTests package` builds; `bin/html2text` runs the command
  (classpath relative to the repo root, jar glob unquoted).
- JDK 21 at `/opt/java/openjdk/bin`; jsoup 1.21.2 from `/opt/m2`.
- Differential testing: `/tmp/rdiff.py <file.jsonl>` runs both commands one
  request at a time and prints only differences (exact line mapping);
  `/tmp/which.sh <file.jsonl>` runs both over the whole file (faster).

## Key fidelity decisions

- **HTML parsing**: jsoup (allowed), with `org.html2text.dom.HtmlInput`
  rewriting the input first. jsoup deviates from html5ever in three ways:
  numeric character references to 0 or a surrogate decode to NUL / a lone
  surrogate (html5ever: U+FFFD); a raw NUL is kept in text (html5ever's tree
  builder drops it in text, U+FFFD in attribute values and RCDATA);
  `<![CDATA[` is read as a CDATA section (html5ever: a bogus comment up to the
  first `>`). HtmlInput rewrites only those cases, tracking raw text
  (script/style/xmp/iframe/noembed/noframes), RCDATA (textarea/title),
  comments, doctypes and attribute values.
- **Widths** are `usize` (u64) in the original; they are read as unsigned and
  clamped by `Html2Text.renderWidth` to 2^31 (anything wider cannot be
  materialised and such runs are not graded).
- **serde_json errors**: peek errors (expected value / `:` / `,` or `]`/`}`,
  key must be a string, trailing comma, trailing characters, EOF in an
  object/list/value, invalid number at a peeked character) report the column
  of the character counted in (`min(len, index+1)`); consumed errors (invalid
  escape, EOF while parsing a string, expected ident, the exponent's invalid
  number) report the consumed index. A comma before the closing bracket is a
  "trailing comma"; EOF after a comma is "EOF while parsing a value"; a bare
  `[` is "EOF while parsing a list".
- **argparse (0.2.2)**: help column 24, wrap width 78, two blank lines after
  the usage line, options joined with `,` (e.g. `-h,--help`), a metavar only
  for value options, "Bad value X" for a value which is not a usize (which
  accepts `+` and leading zeros), "Option [\"-w\", \"--width\"] requires an
  argument" (the debug form of the option list), unknown options and short
  options quoted. `-h`/`--help` prints to stdout with status 0; usage errors
  print the usage plus `html2text: <message>` to stderr with status 2.
- **CSS**: `parse_stylesheet` is `many0(statement)`, which never fails, so
  `add_css`/`add_agent_css` never return `CssParseError`; inline styles are
  parsed with `unwrap_or_default`. The CLI's `add_agent_css` uses
  `.expect("Invalid CSS")`.
- **CLI**: `--link-footnotes` with `--no-link-footnotes` prints "Error: can't
  specify both --link-footnotes and --no-link-footnotes" to stderr and exits
  1; library errors are `unwrap()`ed (so `-w 0` panics with
  "called `Result::unwrap()` on an `Err` value: TooNarrow"); an infile or -o
  argument is a request error ("the cli op reads and writes no files").

## Port map

- `org.html2text.dom`: `Dom` (jsoup wrapper), `HtmlInput` (char-ref pre-pass).
- `org.html2text.render`: decorators, `SubRenderer`, `TextRenderer`,
  `TaggedLine`, `WrappedBlock`, `BorderHoriz`.
- `org.html2text`: `RenderNode`/`RenderTable`, `DomToRenderTree` (DOM phase),
  `TreeRenderer` (render phase), `RenderTree`, `Config`, `Html2Text`, `Main`.
- `org.html2text.css`: `CssParser`, `StyleData`, `ComputedStyle`.
- `org.html2text.cli`: `CliProgram`, `ColourMaps`.
- `org.html2text.util`: `Json`, `Text`, `Utf8`, `UnicodeWidth`.

## Remaining / next

- Broader differential testing of CSS cascades, coloured output, links and
  footnotes, `parsed_style`, and float formatting.
- JUnit 5 tests, README, CI workflow; delete the Rust sources.
