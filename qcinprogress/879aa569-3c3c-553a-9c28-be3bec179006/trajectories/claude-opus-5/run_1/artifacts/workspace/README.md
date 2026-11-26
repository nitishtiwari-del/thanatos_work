# html2text

html2text is a Java library which converts HTML to plain text (as a `String`)
or to text spans with annotations like colours, optionally using CSS.

It makes use of [jsoup](https://jsoup.org/)'s HTML parser, and renders the
resulting document tree as text (which can optionally include annotations for
some features such as hyperlinks).

The project aims to do a reasonable job of rendering reasonable HTML in a
terminal or other places where HTML needs to be converted to text (for example
the text/plain fallback in HTML e-mails).

This is a port of the [Rust crate of the same
name](https://github.com/jugglerchris/rust-html2text/); it keeps the structure,
the behaviour and the output of version 0.17.4 of that crate, built with its
`css` feature.

## AI Policy

At this time, this project is not able to accept code contributions produced
with generative AI/LLMs due to the uncertain copyright status.

## Examples

The simple methods of `Html2Text` return formatted text:

```java
import html2text.Html2Text;
import java.nio.charset.StandardCharsets;

String html = """
        <ul>
          <li>Item one</li>
          <li>Item two</li>
          <li>Item three</li>
        </ul>""";
String text = Html2Text.fromRead(html.getBytes(StandardCharsets.UTF_8), 20);
// * Item one
// * Item two
// * Item three
```

A `Config` gives more control over the rendering: which decorations are added,
whether the document's own CSS is used, how wide blocks of text are wrapped,
and so on.  Each builder method returns the configuration, so calls can be
chained:

```java
import html2text.config.Config;

String text = Config.plain()
        .useDocCss()
        .linkFootnotes(false)
        .maxWrapWidth(72)
        .stringFromRead(html.getBytes(StandardCharsets.UTF_8), 80);
```

The rich decorator keeps the structure of the document as annotations on the
spans of text, which an application can turn into terminal escapes or anything
else:

```java
import html2text.render.RichAnnotation;

String coloured = Config.rich()
        .useDocCss()
        .coloured(html.getBytes(StandardCharsets.UTF_8), 80, (annotations, span) -> {
            for (var annotation : annotations) {
                if (annotation instanceof RichAnnotation.Fg colour) {
                    return "\u001b[38;2;" + colour.colour().r() + ";"
                            + colour.colour().g() + ";" + colour.colour().b() + "m"
                            + span + "\u001b[39m";
                }
            }
            return span;
        });
```

`Html2Text.parse()` builds a render tree once, which can then be rendered at
several widths with `Config.renderToString()` or `Config.renderToLines()`.

## Building

The project is built with Maven and needs JDK 21:

```sh
mvn package
```

That builds `target/html2text.jar` and copies the runtime dependencies into
`target/lib`.  `mvn test` runs the test suite.

## The command

`bin/html2text` runs the command of this repository once the project has been
built.  It reads one JSON request per line on standard input and writes one
JSON response per line, which is how this port is compared with the original
implementation; the requests are documented in
`src/main/java/html2text/command/Requests.java`.

The program which renders HTML from standard input as text is
`html2text.cli.Cli`, the port of the `html2text` command line program of the
original, with the options that program has:

```
Usage:
  html2text [OPTIONS] [INFILE]

Optional arguments:
  -h,--help             Show this help message and exit
  -w,--width WIDTH      Column width to format to (default is 80)
  -W,--wrap-width WRAP_WIDTH
                        Maximum text wrap width (default same as width)
  -o,--output OUTPUT    Output file (default is standard output)
  -L,--literal          Output only literal text (no decorations)
  --pad-width           Pad blocks to their full width
  --link-footnotes      Enable link footnotes
  --no-link-footnotes   Enable link footnotes
  --colour              Use ANSI terminal colours
  --css                 Enable CSS
  --ignore-css-colour   With --css, ignore CSS colour information (still hides
                        elements with e.g. display: none)
  --only-css            Don't use default non-CSS colours
  --show-css            Show the parsed CSS instead of rendered output
  --agent-css AGENT_CSS Add some CSS rules (to the agent spreadsheet)
```

## Structure

| Package | What is in it |
| --- | --- |
| `html2text` | The entry points, the errors, and the measurement of text |
| `html2text.dom` | Parsing a document into the tree the renderer walks |
| `html2text.css` | The CSS parser, the selectors and the cascade |
| `html2text.tree` | The render tree, its sizes, and the two walks over it |
| `html2text.render` | Wrapping text, drawing tables, and the decorators |
| `html2text.config` | The configuration of a rendering |
| `html2text.cli` | The command line program |
| `html2text.command` | The JSON lines front end used to compare with the original |

## Licence

MIT, as the original: see [LICENSE](LICENSE).
