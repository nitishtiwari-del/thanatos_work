# html2text

html2text is a Java library which converts HTML to plain text or to text
spans with annotations like colours, optionally using CSS.

This is the Java port of the Rust
[`html2text`](https://github.com/jugglerchris/rust-html2text) crate (version
0.17.4): the same rendering behaviour, including the original's CSS support
and its rendering of tables, lists, links and images, as plain Java without
the Rust toolchain. HTML is parsed with
[jsoup](https://jsoup.org/), using the same DOM structure the original's
[html5ever](https://github.com/servo/html5ever) parser produces.

The project aims to do a reasonable job of rendering reasonable HTML in a
terminal or other places where HTML needs to be converted to text (for
example the text/plain fallback in HTML e-mails).

Licensed under the MIT licence, as the original (Copyright (c) 2016 Chris
Emerson); see [LICENSE](LICENSE).

## Building and running

The project is a single [Maven](https://maven.apache.org/) module for Java 21:

```sh
mvn -DskipTests package    # build the library and the command
mvn test                   # run the test suite (JUnit 5)
```

The build produces `target/html2text.jar` (the library, with the command)
and `target/lib/` (its dependency). `bin/html2text` runs the command:

```sh
... | bin/html2text
```

## Library

The simple functions in `Html2Text` return formatted text:

```java
import org.html2text.Html2Text;

byte[] html = """
        <ul>
          <li>Item one</li>
          <li>Item two</li>
          <li>Item three</li>
        </ul>""".getBytes();

assertEquals("""
        * Item one
        * Item two
        * Item three
        """, Html2Text.fromRead(html, 20));
```

A lower level API gives a bit more control: a `Config` carries the decorator
and other options, and can render the same document more than once.

```java
import org.html2text.Html2Text;
import org.html2text.config.Config;

RenderTree tree = Html2Text.parse(html);
assertEquals("""
        * Item one
        * Item two
        * Item three
        """, Config.plain().renderToString(tree, 20));
```

### Decorations and annotations

`Html2Text.fromRead` uses the plain decorator, `fromReadWithDecorator`
takes any decorator (`PlainDecorator`, `TrivialDecorator` or
`RichDecorator`), and `Html2Text.fromReadRich` returns the rendered lines
as a list of `TaggedLine`s: each line's text is split into spans carrying
the annotations of that text (`RichAnnotation.STRONG`, `RichAnnotation.LINK`,
colour and so on).

```java
List<TaggedLine<List<RichAnnotation>>> lines =
        Html2Text.fromReadRich(html, 20);
```

`Html2Text.fromReadColoured` instead applies a function of the annotations
to each span, which can emit terminal escape sequences:

```java
String text = Html2Text.fromReadColoured(html, 20, (annotations, s) -> ...);
```

## Command

`bin/html2text` is a small front end over the library which reads one JSON
request per line on standard input and writes one JSON response per line on
standard output. It takes no options; any argument is a usage error.

Each request is a JSON object naming an operation on a document:

```
{"op":"from_read","html":H,"width":W}                               {"text":S}
{"op":"from_read_with_decorator","decorator":D,"html":H,"width":W}  {"text":S}
{"op":"from_read_rich","html":H,"width":W}                          {"lines":LINES}
{"op":"from_read_coloured","colour_map":M,"html":H,"width":W}        {"text":S}
{"op":"config","config":C,"steps":[STEP...],"call":CALL, ...}
{"op":"parse","config":C,"steps":[STEP...],"output":OUT, ...}
{"op":"parsed_style","html":H}                                      {"text":S}
{"op":"cli","args":[A...],"stdin":S}                      {"status":N,"stdout":S,"stderr":S}
```

`html` is the document as a string (or `html_bytes` as an array of bytes);
`width` is the wrapping width. The `config` and `parse` ops build a
`Config` — `plain`, `plain_no_decorate`, `rich` or `trivial` — apply the
builder `steps` (`add_css`, `raw_mode`, `max_wrap_width`, ...), and call one
of the library's entry points. The `cli` op runs the bundled `html2text-cli`
program (the original's command line tool, with its `--help` text and error
handling) on the given arguments and standard input.

A request which fails is answered with an error object instead:

```
{"error":{"name":"TooNarrow","message":"Output width not wide enough."}}
```

## CSS support

Some simple CSS handling is available, as in the original.

Style rules are taken from:
* If `Config.useDocCss()` is called, then style from the document:
  * `<style>` elements
  * inline `style` attributes (`<div style="...">`)
  * `<font color=...>`
* Independently of `useDocCss`, extra rules can be added with
  `Config.addCss(...)`

The following CSS features are implemented:
* basic selector matching (including child and descendant selectors,
  classes and element types);
* attribute selectors, including `[foo]` and `[foo="bar"]`;
* the `nth-child` pseudo-class;
* CSS colours (`color`/`background-color`), which add colour annotations to
  the rendered text;
* rules with `display: none`, which remove matching elements from the render
  tree — the same is true of `overflow: hidden` or `overflow-y: hidden` when
  the `height` or `max-height` is 0;
* `content: "text"` inside a `::before`/`::after`;
* the `white-space` values `normal`, `pre` and `pre-wrap`.

The CSS handling is expected to improve in future (PRs welcome), but not to
a full-blown browser style system, which would be overkill for terminal
output.
