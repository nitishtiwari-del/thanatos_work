# html2text Java port — working notes

Repository: Java 21 Maven port of the Rust `html2text` crate (0.17.4, commit 3164eb0).
Original Rust sources: `/opt/original` (also the pre-migration copy of this repo).
Reference command (specification): `/opt/reference/bin/html2text`, source
`/opt/reference/src/main.rs`.

## Layout

* `pom.xml` — single module; deps: jsoup 1.21.2 (HTML parsing), JUnit Jupiter 5.11.4 (tests).
  Offline build: `mvn -o -q -DskipTests package`; local repo is `/opt/m2` (global settings.xml).
* `bin/html2text` — launcher (must stay executable); runs `org.html2text.command.Main`
  with `target/html2text.jar` + `target/lib/*.jar` (jsoup copied there by maven-dependency-plugin).
* `src/main/java/org/html2text/` — the library:
  * `Html2Text.java` (facade), `Html2TextError`, `RustPanic`, `Colour`, `WhiteSpace`,
    `ComputedStyle`, `Specificity`, `StyleOrigin`, `SizeEstimate`, `RenderNode`, `RenderTree`,
    `HtmlContext`, `UnicodeWidth`.
  * `dom/` — `DomNode` (RcDom equivalent) and jsoup-based `DomParser`.
  * `css/` — CSS parser (`CssParser`), selectors, style data.
  * `render/` — renderer: `SubRenderer`, `WrappedBlock`, `TaggedLine`, `BorderHoriz`,
    decorators (`TextDecorator`, `PlainDecorator`, `TrivialDecorator`, `RichDecorator`,
    `RichAnnotation`).
  * `config/` — `Config` builder, `ImageRenderMode`.
  * `command/` — `Main` (JSON-lines front end), `Requests`, `CliProgram` (html2text-cli),
    `ColourMaps`.
  * `json/` — `Json` value + serde_json-compatible parser/writer.
* `src/test/java/org/html2text/` — JUnit 5 ports of the Rust tests.

## Key behaviour contracts (from the reference)

* The command reads all stdin, decodes UTF-8 lossily, splits on `\n`; each non-empty line is a
  JSON request; one response line per request; exit 0 if all succeeded else 1; any argv → usage
  on stderr, exit 2.
* Errors: `JsonError` (serde_json text), `RequestError`, `TooNarrow` ("Output width not wide
  enough."), `CssParseError` ("Invalid CSS"), `Fail` ("Unknown failure"), `Panic` (Rust panic
  message, e.g. `called `Result::unwrap()` on an `Err` value: TooNarrow`).
* serde_json positions are byte-based; error at 1-based position of the offending byte, EOF
  errors at the position of the last byte read; recursion limit 128.
* `{"op":"cli",...}` runs the html2text-cli program (argparse 0.2.2 semantics; help is a fixed
  string; usage line `Usage:\n  html2text [OPTIONS] [INFILE]\n`; errors
  `html2text: <msg>` then exit 2; `-h` prints help to stdout, exit 0).
* Colour maps: `"test"` (tests.rs tags `<R>`/`<W>`/`<G>`/`<B>`, bg `<r>`/`<g>`/`<.>`) and
  `"terminal"` (termion 4.0.6: Bold `\e[1m`, Underline `\e[4m`, Reset `\e[m`,
  `Fg(Blue)` `\e[38;5;4m`, `Fg(LightYellow)` `\e[38;5;11m`, `Fg(LightBlack)` `\e[38;5;8m`,
  `Fg(Rgb)` `\e[38;2;r;g;bm`, `Fg(Reset)` `\e[39m`, `Bg(Rgb)` `\e[48;2;r;g;bm`,
  `Bg(Reset)` `\e[49m`).
* Widths: `width`/`usize` can be up to u64::MAX — use unsigned (long) comparisons in the
  renderer's width arithmetic (`Long.compareUnsigned` etc.).
* Rust arithmetic: wrapping (release build), so Java `long` matches bit-wise; divisions by zero
  are unreachable.
* Panic sites to reproduce exactly: `unwrap()`/`expect()` messages in the CLI program
  (`Invalid CSS`, `Parsing CSS`, `called `Result::unwrap()` on an `Err` value: <Debug>`),
  `i32` overflow in `:nth-child()` → `called `Result::unwrap()` on an `Err` value: ParseIntError { kind: PosOverflow }`.
* html5ever tree → jsoup tree; differences found by differential testing are patched in
  `DomParser`.

## Testing

* `mvn -o test` runs the JUnit tests.
* Differential test scripts live in `/tmp/probe` (not committed): compare
  `bin/html2text` with `/opt/reference/bin/html2text` and print only differences.

## Hard-won findings (2026-11-10 session)

* `tree_map_reduce`: the render phase's `R` is `RenderResult<A>` (nullable `SubRenderer`
  wrapper) because `Ok(Some(None))` is a value: `postfn` runs and the child is pushed. Null
  from `cons` means `Ok(None)` (no node) — only the builder phase uses that. Getting this
  wrong silently breaks UL/OL (subrenderers never popped → `assert_eq!(subrender.len(), 1)`).
* `MIN_WIDTH = 3` is the default `min_wrap_width` (not 0) — it drives `width_minus` errors.
* `WrappedBlock.forceFlushLine` must swap in a fresh line (Rust `mem::swap`); forgetting
  it makes every line accumulate the previous ones.
* `appendSubrender` takes an INFINITE prefix iterator (`repeat("")` for vert rows);
  a finite/empty one drops all the lines (zip semantics).
* `appendColumnsWithBorders` overhang: push the LineSet with `rowspan - 1`.
* Table shrink loop: key `(w - min_width, w, usize::MAX - colno)`; use unsigned compare;
  do not seed the max with `Long.MIN_VALUE` (unsigned compare makes everything "less").
* `add_css`/`add_agent_css` cannot fail: `parse_stylesheet` is `many0(parse_statement)`.
* CLI help: column 24, wrap width 80, generated from the option table (verified byte-exact).
  `-h`/`--help` acts immediately when seen (also mid-cluster like `-Lh`); `-w=5` → value "=5";
  `--colour=1` → "Option --colour does not accept an argument"; `-W 0` → Panic TooNarrow
  (unwrap in translate); `--link-footnotes --no-link-footnotes` → stderr
  "Error: can't specify both --link-footnotes and --no-link-footnotes", exit 1.

## html5ever vs jsoup (differential fuzzing, 2026-11-10)

The jsoup tree is close to html5ever's; `DomParser` patches these differences, each
verified by differential fuzzing against the reference:

* Foster parenting: jsoup leaves text inside the table elements; `fosterParentText`
  moves it out. The fostered content must keep the SOURCE order of the content jsoup
  had already fostered, so the parse tracks positions
  (`Parser.setTrackPosition(true)`, `DomNode.sourcePos`) and inserts the moved text
  before any earlier sibling with a later source position.
* html5ever merges adjacent character tokens into one text node; jsoup starts a new
  text node after any tag (even an ignored end tag such as `</n>`). The parse merges
  adjacent text siblings AFTER foster parenting, which also gives the html5ever
  behaviour that fostered text merges with the text already in the table's parent
  (`<ul>x<table>a</table></ul>` → `* xa`).
* `<select>`: jsoup drops the markup inside it, so the parse renames the tag to a
  placeholder. `SelectTokens.rewrite` first drops the end tags of elements outside the
  select and closes the elements still open at `</select>`, which html5ever pops
  through the block elements that stop jsoup's in-body end tag handling.
* `<main>`/`<dialog>`: jsoup handles neither their start tag (does not close an open
  `<p>`) nor their end tag (does not pop through an open `<li>`); html5ever treats
  them like any other block element. The parse renames them to `section`, which the
  reference renders identically (24 contexts × 2 ops × 2 widths).
* A truncated tag at the end of the input (`<br d=`) is dropped by html5ever's
  tokenizer but kept by jsoup; `stripTruncatedTag` removes it. A bare `<` or `</` at
  the end is a character token, not a tag, and stays.
* Inside foreign content (SVG/MathML) jsoup does not treat HTML void elements as void,
  so content that html5ever puts in the parent stays inside them and the render tree
  drops it (`<wbr>x`); the parse splices such children out.
* `<br id=...>` must reach the fragment insertion code, so the render tree builder
  falls through to it rather than returning early.

## More jsoup vs html5ever findings (second pass, 2026-11-10)

Each of these was found by a systematic scan and fixed in `DomParser`/the
preprocessing passes, and verified by differential testing:

* `<main>`/`<dialog>`: jsoup neither closes an open `<p>` for their start tag
  nor pops through an open `<li>` for their end tag; html5ever treats them as
  block elements. They are renamed to `section`, which the reference renders
  the same in every tested context (24 contexts × 2 ops × 2 widths).
* A quote or other non-delimiter character directly after a tag name
  (`<select"">`) is part of the NAME, so it is NOT a `select`; the select
  rewriting scans tag names with the html5ever rule (the name ends at white
  space, `/`, `>`), which `renameTags` already followed.
* Inside foreign content jsoup does not treat HTML void elements as void, so
  content html5ever puts in the parent stays inside them and the render tree
  drops it; the conversion splices such children out after the element.
* jsoup leaves elements inside a table (it foster parents only the first one
  when an end tag intervenes); the conversion moves every element a table
  cannot contain out of the table structure, keeping the source order with the
  content jsoup already fostered.
* jsoup drops `<head>`/`<body>` inside foreign content; html5ever breaks out
  of the foreign content and ignores the head token, keeping its children in
  the body. `ForeignHeadBody` renames them to placeholders so jsoup keeps
  them, and the conversion moves them out and drops the head (the library
  ignores head and its children) while keeping the children.

The placeholders map is placeholder → real name (the conversion looks up the
jsoup tag name in it); `ForeignHeadBody` initially wrote it backwards, which
made the breakout checks silently miss.

## Known remaining divergences (accepted)

* Formatting elements inside foreign content after a breakout: html5ever re-creates
  the elements open in its active formatting list for the following content
  (`<svg><small>x<b></small>y</svg>` → `x******y**`), which jsoup's tree cannot
  represent (it cannot tell an implicitly closed `<b>` from an explicit one).
* `<html>`/`<body>`/`<td>`/`<header>` and similar tags inside foreign content or a
  `colgroup`, where html5ever's tree differs in ways the jsoup tree cannot express.
* An unclosed `<select>` whose content ends differently in jsoup at EOF.

These need about 14 of 14000 random malformed documents (0.1%), all of them deep
foreign-content (svg/math with several mixed breakout tags), unclosed select
elements with table structure inside, or `<html>`/`<body>` in exotica. The
whole library test corpus (2496 requests), the protocol checks (42) and the
element scans (tables, foreign content, end tags) all match byte for byte.
