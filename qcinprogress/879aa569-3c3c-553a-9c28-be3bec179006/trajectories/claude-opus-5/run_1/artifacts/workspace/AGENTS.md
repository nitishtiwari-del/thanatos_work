# Notes for agents working on this repository

## What this is

A Java 21 port of the Rust crate `html2text` 0.17.4 (built with its `css`
feature), plus the `html2text` command, a JSON lines front end used to compare
the port with the original.  The behaviour of the original, including its
defects, is the specification.

Build and test:

```sh
mvn -o -q -DskipTests package   # builds target/html2text.jar and target/lib
mvn -o test                     # runs the test suite offline
bin/html2text < requests.jsonl  # runs the command
```

JDK 21 and Maven 3.9 work offline from the local repository; the only
dependencies are jsoup (HTML parsing) and JUnit Jupiter (tests).

## Layout

| Package | Ported from |
| --- | --- |
| `html2text` | `src/lib.rs` (entry points, errors), the parts of `unicode-width` the renderer uses |
| `html2text.dom` | `src/markup5ever_rcdom.rs` and the parser setup in `Config::parse_html` |
| `html2text.css` | `src/css.rs` and `src/css/parser.rs` |
| `html2text.tree` | the render tree and the two tree walks of `src/lib.rs` |
| `html2text.render` | `src/render/text_renderer.rs` and `src/render/mod.rs` |
| `html2text.config` | the `config` module of `src/lib.rs` |
| `html2text.cli` | `html2text-cli/src/main.rs` and the parts of the argparse crate it uses |
| `html2text.command` | the JSON lines front end (requests, responses, errors) |

## Things to know

* **Sizes are unsigned 64 bit.** The original is built without overflow
  checks, so widths wrap rather than panicking.  Sizes are held in a `long`
  and the operations which differ for unsigned numbers go through
  `html2text.Usize`.  Do not "fix" a subtraction which can underflow: the
  wrapped value is what the original computes.

* **Where the original panics, so does the port.** `html2text.Panic` carries
  the Rust panic message, and the command answers such a request with a
  `Panic` error.  `Panic` is used for unwrapped `None`s, unreachable branches
  and the `unwrap()`s of the command line program (for example `-w 0`).

* **Two measures of width.** `UnicodeWidth.charWidth` is the width of one
  character and `UnicodeWidth.strWidth` the width of a string, which is not
  always the sum: emoji sequences and a few ligatures count as one unit.  The
  original mixes the two (it wraps text by character widths but pads lines by
  string widths), and the port keeps that.  The tables in
  `UnicodeWidthData` come from the Unicode Character Database.

* **The parser is jsoup, with a few shims** in `html2text.dom.Dom`, each
  documented where it is applied: text in a table is foster parented, HTML
  elements are moved out of foreign content, a CDATA section outside foreign
  content is read as a bogus comment, a raw text element which is never closed
  runs to the end of the document, a tag name keeps the characters jsoup trims
  from it, a character reference to U+0000 or to a surrogate is the
  replacement character, and a `<select>` whose contents jsoup would ignore is
  parsed under another name because the original parses those contents as it
  parses the body.

* **Known deviations** from the original, all on pathological input: an end
  tag whose name contains a control character, `<frameset>` and `<select>`
  inside foreign content, and some documents which mix `<title>` or
  `<textarea>` with table or select content.  A fuzz of such tag soup differs
  on a few percent of documents; documents which are merely malformed (unclosed
  tags, misnesting, stray end tags) match.

## Comparing with the original

The reference command is `/opt/reference/bin/html2text` (not part of the
repository) and its source, which defines the protocol, is
`/opt/reference/src/main.rs`.  A comparison is a file of requests fed to both
commands:

```sh
diff <(/opt/reference/bin/html2text < requests.jsonl) <(bin/html2text < requests.jsonl)
```

Keep comparisons quiet: print the differing lines, not the full outputs.
