// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import static html2text.TestHelpers.bytes;
import static html2text.TestHelpers.call;
import static html2text.TestHelpers.lines;
import static html2text.TestHelpers.richLines;
import static html2text.TestHelpers.testHtml;
import static html2text.TestHelpers.testHtmlConf;
import static html2text.TestHelpers.testHtmlConfDec;
import static html2text.TestHelpers.testHtmlDecorator;
import static html2text.TestHelpers.testHtmlError;
import static html2text.TestHelpers.testHtmlErrorConf;
import static html2text.TestHelpers.testHtmlMaxWrap;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.util.List;

import org.junit.jupiter.api.Test;

import html2text.config.Config;
import html2text.config.ImageRenderMode;
import html2text.render.Annotation;
import html2text.render.RichAnnotation;
import html2text.render.TaggedLine;
import html2text.render.TaggedLineElement;
import html2text.render.TaggedString;
import html2text.render.TrivialDecorator;
import html2text.render.Unit;

/** The rendering tests of the original library. */
class RenderTest {

    @Test
    void table() {
        testHtml("""
                   <table>
                     <tr>
                       <td>1</td>
                       <td>2</td>
                       <td>3</td>
                     </tr>
                   </table>
                """,
                """
                ─┬─┬─
                1│2│3
                ─┴─┴─
                """, 12);
    }

    @Test
    void table2() {
        testHtml("""
                   <table>
                     <tr><td>1</td><td>2</td><td>3</td></tr>
                     <tr><td>4</td><td>5</td><td>6</td></tr>
                   </table>
                """,
                """
                ─┬─┬─
                1│2│3
                ─┼─┼─
                4│5│6
                ─┴─┴─
                """, 12);
    }

    @Test
    void thead() {
        testHtml("""
                   <table>
                     <thead>
                       <tr><th>Col1</th><th>Col2</th><th>Col3</th></tr>
                     </thead>
                     <tbody>
                       <tr><td>1</td><td>2</td><td>3</td></tr>
                     </tbody>
                   </table>
                """,
                """
                ────┬────┬────
                Col1│Col2│Col3
                ────┼────┼────
                1   │2   │3   \n────┴────┴────
                """, 15);
    }

    @Test
    void colspan() {
        testHtml("""
                   <table>
                     <tr><td>1</td><td>2</td><td>3</td></tr>
                     <tr><td colspan="2">12</td><td>3</td></tr>
                     <tr><td>1</td><td colspan="2">23</td></tr>
                   </table>
                """,
                """
                ─┬─┬─
                1│2│3
                ─┴─┼─
                12 │3
                ─┬─┴─
                1│23 \n─┴───
                """, 12);
    }

    @Test
    void colspanZero() {
        testHtml("""
                   <table>
                     <tr><td>1</td><td>2</td><td>3</td></tr>
                     <tr><td colspan="2">12</td><td>3</td></tr>
                     <tr><td>1</td><td colspan="0">23</td></tr>
                   </table>
                """,
                """
                ─┬─┬─
                1│2│3
                ─┴─┼─
                12 │3
                ─┬─┴─
                1│23 \n─┴───
                """, 12);
    }

    @Test
    void colspanLarge() {
        testHtml("""
                   <table>
                     <tr><td>1</td><td>2</td><td>3</td></tr>
                     <tr><td colspan="2">12</td><td>3</td></tr>
                     <tr><td>1</td><td colspan="99">23</td></tr>
                   </table>
                """,
                """
                ─┬─┬─
                1│2│3
                ─┴─┼─
                12 │3
                ─┬─┴──
                1│23  \n─┴────
                """, 12);
    }

    @Test
    void sillyColspan() {
        testHtml("""
                  <table>
                    <tr>
                      <td colspan="9007199254740991">foo</td.
                    </tr>
                  </table>
                """,
                """
                ───
                foo
                ───
                """, 80);
    }

    @Test
    void paragraphs() {
        testHtml("<p>Hello</p>", "Hello\n", 10);
        testHtml("<p>Hello, world!</p>", "Hello, world!\n", 20);
    }

    @Test
    void blockquote() {
        testHtml("""
                <p>Hello</p>
                    <blockquote>One, two, three</blockquote>
                    <p>foo</p>
                """,
                """
                Hello

                > One, two,
                > three

                foo
                """, 12);
    }

    @Test
    void unorderedList() {
        testHtml("""
                        <ul>
                          <li>Item one</li>
                          <li>Item two</li>
                          <li>Item three</li>
                        </ul>
                """,
                """
                * Item one
                * Item two
                * Item
                  three
                """, 10);
    }

    @Test
    void orderedList() {
        testHtml("""
                        <ol>
                          <li>Item one</li>
                          <li>Item two</li>
                          <li>Item three</li>
                        </ol>
                """,
                """
                1. Item one
                2. Item two
                3. Item
                   three
                """, 11);
    }

    @Test
    void orderedListWide() {
        testHtml("""
                        <ol>
                          <li>Item one</li><li>Item two</li><li>Item three</li>
                          <li>Item four</li><li>Item five</li><li>Item six</li>
                          <li>Item seven</li><li>Item eight</li><li>Item nine</li>
                          <li>Item ten</li>
                        </ol>
                """,
                """
                1.  Item one
                2.  Item two
                3.  Item three
                4.  Item four
                5.  Item five
                6.  Item six
                7.  Item seven
                8.  Item eight
                9.  Item nine
                10. Item ten
                """, 20);
    }

    @Test
    void orderedListStart() {
        testHtml("<ol start=\"3\"><li>Item three</li><li>Item four</li></ol>",
                "3. Item three\n4. Item four\n", 20);
        testHtml("<ol start=\"9\"><li>Item nine</li><li>Item ten</li></ol>",
                "9.  Item nine\n10. Item ten\n", 20);
        testHtml("<ol start=\"-1\"><li>Item minus one</li><li>Item zero</li><li>Item one</li></ol>",
                "-1. Item minus one\n0.  Item zero\n1.  Item one\n", 20);
    }

    @Test
    void stripNewlines() {
        testHtml("<p>\n   One\n   Two\n   Three\n</p>", "One Two Three\n", 40);
        testHtml("<p>\n One\n <span>\n  Two\n </span>\n Three\n</p>", "One Two Three\n", 40);
    }

    @Test
    void stripNewlinesInTable() {
        testHtml("""
                       <table>
                         <tr>
                            <td>
                               One
                               <span>
                                   Two
                               </span>
                               Three
                            </td>
                          </tr>
                        </table>
                """,
                """
                ──────────────
                One Two Three \n──────────────
                """, 20);
    }

    @Test
    void unknownElement() {
        testHtml("""
                       <foo>
                       <table>
                         <tr>
                            <td>
                               One
                               <span><yyy>
                                   Two
                               </yyy></span>
                               Three
                            </td>
                          </tr>
                        </table>
                        </foo>
                """,
                """
                ──────────────
                One Two Three \n──────────────
                """, 20);
    }

    @Test
    void preformatted() {
        testHtml("""
                       <pre>foo
                bar
                wib   asdf;
                </pre>
                <p>Hello</p>
                """,
                """
                foo
                bar
                wib   asdf;

                Hello
                """, 20);
        testHtml("<pre>Hello  sp\nworld</pre>", "Hello  sp\nworld\n", 21);
    }

    @Test
    void preservesEmptyLinesInPre() {
        String html = "<pre>\nTest.\n\n\nEnd.\n</pre>";
        assertEquals("Test.\n\n\nEnd.\n",
                call(() -> Html2Text.fromReadWithDecorator(bytes(html), 20,
                        new TrivialDecorator())));
    }

    @Test
    void preformattedSpans() {
        testHtml("""
                <pre>Hello <span>$</span>sp
                <span>Hi</span> <span>$</span><span>foo</span>
                <span>Hi</span> <span>foo</span><span>, </span><span>bar</span>
                </pre>""",
                """
                Hello $sp
                Hi $foo
                Hi foo, bar
                """, 21);
    }

    @Test
    void preformattedTabs() {
        testHtml("<pre>\tworld</pre>", "        world\n", 40);
        testHtml("<pre>H\tworld</pre>", "H       world\n", 40);
        testHtml("<pre>He\tworld</pre>", "He      world\n", 40);
        testHtml("<pre>Hel\tworld</pre>", "Hel     world\n", 40);
        testHtml("<pre>Hell\tworld</pre>", "Hell    world\n", 40);
        testHtml("<pre>Hello\tworld</pre>", "Hello   world\n", 40);
        testHtml("<pre>Helloo\tworld</pre>", "Helloo  world\n", 40);
        testHtml("<pre>Hellooo\tworld</pre>", "Hellooo world\n", 40);
        testHtml("<pre>Helloooo\tworld</pre>", "Helloooo        world\n", 40);
    }

    @Test
    void preformattedTabsAtTheWidth() {
        String html = "<pre>\tt\nx\tt\nxx\tt\nxxx\tt\nxxxx\tt\nxxxxx\tt\nxxxxxx\tt\n"
                + "xxxxxxx\tt\nxxxxxxxx\tt\nxxxxxxxxx\tt</pre>";
        testHtml(html, """
                        t
                x       t
                xx      t
                xxx     t
                xxxx    t
                xxxxx   t
                xxxxxx  t
                xxxxxxx t
                xxxxxxxx  \nt
                xxxxxxxxx \nt
                """, 10);
        testHtml(html, """
                        t
                x       t
                xx      t
                xxx     t
                xxxx    t
                xxxxx   t
                xxxxxx  t
                xxxxxxx t
                xxxxxxxx \nt
                xxxxxxxxx
                        t
                """, 9);
    }

    @Test
    void links() {
        testHtml("<p>Hello, <a href=\"http://www.example.com/\">world</a></p>",
                "Hello, [world][1]\n\n[1]: http://www.example.com/\n", 80);
        testHtml("<p>Hello, <a href=\"http://www.example.com/\">world</a>!</p>",
                "Hello, [world][1]!\n\n[1]: http://www.example.com/\n", 80);
        testHtml("<p>Hello, <a href=\"http://www.example.com/\">w</a>orld</p>",
                "Hello, [w][1]orld\n\n[1]: http://www.example.com/\n", 80);
    }

    @Test
    void linkWrapping() {
        testHtml("<a href=\"http://www.example.com/\">Hello</a>",
                "[Hello][1]\n\n[1]: http:\n//www.exam\nple.com/\n", 10);
    }

    @Test
    void linkFootnotes() {
        testHtml("<p>Hello, <a href=\"http://www.example.com/\">world</a></p>",
                "Hello, [world][1]\n\n[1]: http://www.example.com/\n", 80);
        testHtmlConf("<p>Hello, <a href=\"http://www.example.com/\">world</a></p>",
                "Hello, [world]\n", 80, conf -> conf.linkFootnotes(false));
        testHtmlConfDec(new TrivialDecorator(),
                "<p>Hello, <a href=\"http://www.example.com/\">world</a></p>",
                "Hello, world[1]\n\n[1]: http://www.example.com/\n", 80,
                conf -> conf.linkFootnotes(true));
        testHtmlConfDec(new TrivialDecorator(),
                "<p>Hello, <a href=\"http://www.example.com/\">world</a></p>",
                "Hello, world\n", 80, conf -> conf);
    }

    @Test
    void wrapping() {
        testHtml("<p>Hello, world.  Superlongwordreally</p>",
                "Hello,\nworld.\nSuperlon\ngwordrea\nlly\n", 8);
        testHtml("<p>Hello, world.  This is a long sentence with a\n"
                        + "few words, which we want to be wrapped correctly.</p>",
                """
                Hello, world. This
                is a long sentence
                with a few words,
                which we want to be
                wrapped correctly.
                """, 20);
        testHtml("<p><a href=\"dest\">http://example.org/blah/</a> one two three",
                "[http://example.org/blah/\n][1] one two three\n\n[1]: dest\n", 25);
        testHtml("<table><tr><td colspan=\"2\"><p>Hello, this should be wrapped.</p></table>",
                """
                ──────────
                Hello,    \nthis      \nshould be \nwrapped.  \n──────────
                """, 10);
    }

    @Test
    void wrapMaxWidth() {
        testHtmlMaxWrap("""
                        <p>This is a bit of text to wrap<p>
                        <ul>
                          <li>This is a bit of text to wrap too</li>
                          </li>
                        </ul>""",
                """
                This is a
                bit of
                text to
                wrap

                * This is a
                  bit of
                  text to
                  wrap too
                """, 20, 10);
    }

    @Test
    void wrapWordBoundaries() {
        testHtml("Hello there boo", "Hello there boo\n", 20);
        testHtml("Hello there boo", "Hello there boo\n", 15);
        testHtml("Hello there boo", "Hello there\nboo\n", 14);
        testHtml("Hello there boo", "Hello there\nboo\n", 11);
        testHtml("Hello there boo", "Hello\nthere boo\n", 10);
        testHtml("Hello there boo", "Hello\nthere\nboo\n", 5);
        testHtml("Hello there boo", "Hell\no\nther\ne\nboo\n", 4);
        testHtml("Hello there boo", "H\ne\nl\nl\no\nt\nh\ne\nr\ne\nb\no\no\n", 1);
        testHtml("Hello <em>there</em> boo", "Hello *there* boo\n", 20);
        testHtml("Hello <em>there</em> boo", "Hello *there*\nboo\n", 13);
        testHtml("Hello <em>there</em> boo", "Hello\n*there* boo\n", 12);
        testHtml("Hello <em>there</em> boo", "Hello\n*there*\nboo\n", 10);
        testHtml("Hello <em>there</em> boo", "Hello\n*there\n* boo\n", 6);
        testHtml("Hello <em>there</em> boo", "Hello\n*ther\ne*\nboo\n", 5);
        testHtml("Hello <em>there</em> boo", "Hell\no\n*the\nre*\nboo\n", 4);
    }

    @Test
    void nonBreakingSpace() {
        testHtml("<p>Don't break a line between the words Foo\u00a0and\u00a0Bar</p>",
                "Don't break a line between the words\nFoo\u00a0and\u00a0Bar\n", 40);
        testHtml("<p>Don't break a line between the words Foo&nbsp;and&nbsp;Bar</p>",
                "Don't break a line between the words\nFoo\u00a0and\u00a0Bar\n", 40);
    }

    @Test
    void zeroWidthSpaceBreaks() {
        testHtml("<p>Do break a line somewhere in foo\u200bbar\u200bfoo\u200bbar\u200bfoo\u200bbar"
                        + "\u200bfoo\u200bbar\u200bfoo\u200bbar\u200bfoo\u200bbar</p>",
                "Do break a line somewhere in foobarfoo\nbarfoobarfoobarfoobarfoobar\n", 40);
        testHtml("<p>Do break a line somewhere in foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar"
                        + "<wbr>foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar</p>",
                "Do break a line somewhere in foobarfoo\nbarfoobarfoobarfoobarfoobar\n", 40);
    }

    @Test
    void nestedLists() {
        testHtml("""
                    <ul>
                      <li>Item 1</li>
                      <li>Item 2
                      <ul>
                        <li>SubItem 2.1</li>
                        <li>SubItem 2.2
                          <ul>
                            <li>Sub Item 2.2.1</li>
                          </ul>
                        </li>
                      </ul>
                    </ul>""",
                """
                * Item 1
                * Item 2
                  * SubItem 2.1
                  * SubItem 2.2
                    * Sub Item 2.2.1
                """, 80);
        testHtml("""
                    <ol>
                      <li>Item 1</li>
                      <li>Item 2
                      <ol>
                        <li>SubItem 2.1</li>
                        <li>SubItem 2.2
                          <ol>
                            <li>Sub Item 2.2.1</li>
                          </ol>
                        </li>
                      </ol>
                    </ol>""",
                """
                1. Item 1
                2. Item 2
                   1. SubItem 2.1
                   2. SubItem 2.2
                      1. Sub Item 2.2.1
                """, 80);
    }

    @Test
    void divs() {
        testHtml("<p>Hello</p><div>Div</div>", "Hello\n\nDiv\n", 20);
        testHtml("<p>Hello</p><div>Div</div><div>Div2</div>", "Hello\n\nDiv\nDiv2\n", 20);
    }

    @Test
    void imageAltText() {
        testHtml("<p>Hello <img src='foo.jpg' alt='world'></p>", "Hello [world]\n", 80);
    }

    @Test
    void imageWithoutAltText() {
        testHtml("<p>Hello x<img src='foo.jpg'>y</p>", "Hello xy\n", 80);
        testHtml("<p>Hello x<img src='foo.jpg' alt=''>y</p>", "Hello xy\n", 80);
        testHtmlConf("<p>Hello x<img src='foo.jpg' alt=''>y</p>", "Hello x[foo.jpg]y\n", 80,
                conf -> conf.emptyImgMode(ImageRenderMode.filename()));
        testHtmlConf("<p>Hello x<img src='http://www.example.com/path/foo.jpg' alt=''>y</p>",
                "Hello x[foo.jpg]y\n", 80,
                conf -> conf.emptyImgMode(ImageRenderMode.filename()));
        testHtmlConf("<p>Hello x<img src='foo.jpg'>y</p>", "Hello x[]y\n", 80,
                conf -> conf.emptyImgMode(ImageRenderMode.showAlways()));
        testHtmlConf("<p>Hello x<img src='foo.jpg'>y</p>", "Hello x[XYZ]y\n", 80,
                conf -> conf.emptyImgMode(ImageRenderMode.replace("XYZ")));
    }

    @Test
    void imageWithoutSource() {
        testHtml("<p>Hello x<img alt='myalt'>y</p>", "Hello xy\n", 80);
    }

    @Test
    void inlineSvg() {
        testHtml("<p>Hello <svg><title>world</title></svg></p>", "Hello [world]\n", 80);
        testHtml("<p>Hello<svg><style>blah</style></svg></p>", "Hello\n", 80);
        testHtml("<p>Hello<svg></svg></p>", "Hello\n", 80);
    }

    @Test
    void noscript() {
        testHtml("<p>Hello</p>\n        <noscript><p><strong>There</strong></p></noscript>",
                "Hello\n\n**There**\n", 80);
    }

    @Test
    void breaks() {
        testHtml("<p>Hello<br/>World</p>", "Hello\nWorld\n", 20);
        testHtml("<p>Hello<br/><br/>World</p>", "Hello\n\nWorld\n", 20);
        testHtml("<p>Hello<br/> <br/>World</p>", "Hello\n\nWorld\n", 20);
        testHtml("<pre>Foo<br>Bar</pre>", "Foo\nBar\n", 10);
    }

    @Test
    void subBlocks() {
        testHtml("""
                <div>
                     <div>Here's a <a href="https://example.com/">link</a>.</div>
                     <div><ul>
                     <li>Bullet</li>
                     <li>Bullet</li>
                     <li>Bullet</li>
                     </ul></div>
                     </div>""",
                """
                Here's a [link][1].
                * Bullet
                * Bullet
                * Bullet

                [1]: https://example.com/
                """, 80);
    }

    @Test
    void controlCharacters() {
        testHtml("Foo\u0080Bar", "FooBar\n", 80);
        testHtml("Foo\u0080Bar", "FooB\nar\n", 4);
        testHtml("FooBa\u0080r", "FooB\nar\n", 4);
    }

    @Test
    void nestedTables() {
        testHtml("""
                   <table>
                     <tr>
                       <td><table><tr><td>1</td><td>2</td><td>3</td></tr></table></td>
                       <td><table><tr><td>4</td><td>5</td><td>6</td></tr></table></td>
                       <td><table><tr><td>7</td><td>8</td><td>9</td></tr></table></td>
                     </tr>
                   </table>
                """,
                """
                ─┬─┬─┬─┬─┬─┬─┬─┬─
                1│2│3│4│5│6│7│8│9
                ─┴─┴─┴─┴─┴─┴─┴─┴─
                """, 21);
    }

    @Test
    void nestedTableWithPre() {
        testHtml("""
                   <table>
                     <tr>
                       <td>
                          <table>
                             <tr><td>1</td><td>a</td></tr>
                             <tr><td>2</td><td>b</td></tr>
                          </table>
                       </td>
                       <td><pre>one
                two
                three
                four
                five
                </pre>
                       </td>
                     </tr>
                   </table>
                """,
                """
                ─┬─┬───────
                1│a│one    \n─┼─│two    \n2│b│three  \n │ │four   \n │ │five   \n─┴─┴───────
                """, 11);
    }

    @Test
    void headers() {
        testHtml("<h1>Hi</h1><p>foo</p>", "# Hi\n\nfoo\n", 21);
        testHtml("<h3>Hi</h3><p>foo</p>", "### Hi\n\nfoo\n", 21);
    }

    @Test
    void emphasisAndStrong() {
        testHtml("<p>Hi <em>em</em> <strong>strong</strong></p>", "Hi *em* **strong**\n", 21);
        testHtml("<p>Hi <b>bold</b></p>", "Hi **bold**\n", 21);
    }

    @Test
    void nonBreakingSpaceIndent() {
        testHtml("""
                   <div>Top</div>
                   <div>&nbsp;Indented</div>
                   <div>&nbsp;&nbsp;Indented again</div>
                """,
                "Top\n\u00a0Indented\n\u00a0\u00a0Indented again\n", 21);
    }

    @Test
    void deeplyNested() {
        testHtml("<foo>".repeat(1000), "", 10);
    }

    @Test
    void deeplyNestedTable() {
        int repeat = 1000;
        String html = "<table><tr><td>hi</td><td>".repeat(repeat)
                + "</td></tr></table>".repeat(repeat);
        String expected = "──────────\nhi\n//////////\n".repeat(repeat - 3)
                + "──┬──┬───\nhi│hi│hi \n──┴──┴───\n"
                + "──────────\n".repeat(repeat - 3);
        testHtml(html, expected, 10);
    }

    @Test
    void tableIdentifiers() {
        String expected = "─────────\nhi, world\n─────────\n";
        testHtml("<html><body><table><tr><td>hi, world</td></tr></table></body></html>",
                expected, 10);
        testHtml("<html><body><table><tr><td id=\"bodyCell\">hi, world</td></tr>"
                + "</table></body></html>", expected, 10);
        testHtml("<html><body><table><tr id=\"bodyrow\"><td>hi, world</td></tr>"
                + "</table></body></html>", expected, 10);
        testHtml("<html><body><table id=\"bodytable\"><tr><td>hi, world</td></tr>"
                + "</table></body></html>", expected, 10);
        testHtml("<html><body><table><tbody id=\"tb\"><tr><td>hi, world</td></tr></tbody>"
                + "</table></body></html>", expected, 10);
    }

    @Test
    void headerWidth() {
        testHtmlError("""
                        <h2>
                            <table>
                                        <h3>Anything</h3>
                            </table>
                        </h2>
                """, Html2TextException.Kind.TOO_NARROW, 7);
        testHtmlError("""
                        <h2>
                            <table>
                                <h3>Anything</h3>
                            </table>
                        </h2>
                """, Html2TextException.Kind.TOO_NARROW, 5);
    }

    @Test
    void trivialDecorator() {
        testHtmlDecorator("""
                <div>
                     <div>Here's a <a href="https://example.com/">link</a>.</div>
                     <div><ul>
                     <li>Bullet</li>
                     <li>Bullet</li>
                     <li>Bullet</li>
                     </ul></div>
                     </div>""",
                "Here's a link.\nBullet\nBullet\nBullet\n", 80, new TrivialDecorator());
    }

    @Test
    void emptyListItemWithComment() {
        testHtml("<ul><li><!----></li></ul>", "", 10);
    }

    @Test
    void preformattedEmptyLine() {
        testHtml("<pre>X<span id=\"i\"> </span></pre>", "X \n", 10);
    }

    @Test
    void linkWithIdAndLongLine() {
        testHtml("<a href=\"foo\" id=\"i\">quitelongline</a>",
                "[quitelong\nline][1]\n\n[1]: foo\n", 10);
    }

    @Test
    void descriptionList() {
        testHtml("<dl><dt>Foo</dt><dd>Definition of foo</dd></dl>",
                "*Foo*\n  Definition of foo\n", 40);
    }

    @Test
    void strikeout() {
        testHtml("Hi <s>you</s>thee!", "Hi y\u0336o\u0336u\u0336thee!\n", 40);
    }

    @Test
    void multipleRenderWidths() {
        String html = "one two three four five six seven eight nine ten eleven twelve thirteen "
                + "fourteen fifteen sixteen seventeen";
        RenderTree tree = call(() -> Html2Text.parse(bytes(html)));
        assertEquals("one two three four five six seven eight nine ten eleven twelve thirteen "
                        + "fourteen\nfifteen sixteen seventeen\n",
                call(() -> Config.plain().renderToString(tree, 80)));
        assertEquals("one two three four five six seven eight nine ten eleven twelve\n"
                        + "thirteen fourteen fifteen sixteen seventeen\n",
                call(() -> Config.plain().renderToString(tree, 70)));
        assertEquals("one two three four five six seven eight nine ten\n"
                        + "eleven twelve thirteen fourteen fifteen sixteen\n"
                        + "seventeen\n",
                call(() -> Config.plain().renderToString(tree, 50)));
    }

    @Test
    void readRich() {
        List<TaggedLine<List<Annotation>>> rendered = richLines("<strong>bold</strong>", 80);
        assertEquals(List.of(TaggedLine.fromString("bold",
                List.<Annotation>of(RichAnnotation.Strong.INSTANCE))), rendered);
    }

    @Test
    void readCustom() {
        List<TaggedLine<List<Annotation>>> rendered =
                call(() -> Config.withDecorator(new TrivialDecorator())
                        .linesFromRead(bytes("<strong>bold</strong>"), 80));
        assertEquals(List.of(TaggedLine.fromString("bold",
                List.<Annotation>of(Unit.INSTANCE))), rendered);
    }

    @Test
    void preformattedRich() {
        assertEquals(List.of(TaggedLine.fromString("test",
                        List.<Annotation>of(new RichAnnotation.Preformat(false)))),
                richLines("<pre>test</pre>", 100));
        assertEquals(List.of(
                        TaggedLine.fromString("test",
                                List.<Annotation>of(new RichAnnotation.Preformat(false))),
                        TaggedLine.fromString("long",
                                List.<Annotation>of(new RichAnnotation.Preformat(true)))),
                richLines("<pre>testlong</pre>", 4));
        assertEquals(List.of(
                        TaggedLine.fromString("test", List.<Annotation>of()),
                        TaggedLine.fromString("long", List.<Annotation>of())),
                call(() -> Config.rich().useDocCss()
                        .linesFromRead(bytes("<p style=\"white-space: pre\">testlong</p>"), 4)));
    }

    @Test
    void emptyRowsAndColumns() {
        testHtml("""
                   <table>
                     <tr><td>1</td><td>2</td><td>3</td></tr>
                     <tr><td></td><td></td><td></td></tr>
                     <tr><td>4</td><td>5</td><td>6</td></tr>
                   </table>
                """,
                "─┬─┬─\n1│2│3\n─┼─┼─\n4│5│6\n─┴─┴─\n", 12);
        testHtml("""
                   <table>
                     <tr><td></td><td>1</td><td></td><td>2</td><td></td></tr>
                     <tr><td></td><td>3</td><td></td><td>4</td><td></td></tr>
                     <tr><td></td><td>5</td><td></td><td>6</td><td></td></tr>
                   </table>
                """,
                "─┬─\n1│2\n─┼─\n3│4\n─┼─\n5│6\n─┴─\n", 12);
    }

    @Test
    void emptyTables() {
        testHtml("<table></table>", "", 12);
        testHtml("<table><tr></tr></table>", "", 12);
        testHtml("<table><tr><td></td></tr></table>", "", 12);
        testHtml("<table><tr><td> </td></tr></table>", "", 12);
        testHtml("<table><tr><td>\n</td></tr></table>", "", 12);
    }

    @Test
    void zeroWidthRenderer() {
        testHtmlError("<ul><li><table><tr><td>x</td></tr></table></li></ul>\n",
                Html2TextException.Kind.TOO_NARROW, 2);
    }

    @Test
    void listWithTinyTable() {
        testHtml("<ul><li><table><tr><td>x</td></tr></table></li></ul>\n",
                "* ─\n  x\n  ─\n", 12);
    }

    @Test
    void nestedTablesWithNonBreakingSpaces() {
        testHtml("""
                <html>
                <body>
                    <table>
                        <tr>
                            <td>
                                <table>
                                    <tr>
                                        <td>&nbsp;</td>
                                        <td>
                                            <table>
                                                <tr>
                                                    <td>Blah blah blah
                                                    </td>
                                                </tr>
                                            </table>
                                        </td>
                                        <td>&nbsp;</td>
                                    </tr>
                                </table>
                            </td>
                        </tr>
                    </table>
                </body>
                """,
                "─┬──────┬─\n\u00a0│Blah  │\u00a0\n │blah  │ \n │blah  │ \n─┴──────┴─\n", 10);
    }

    @Test
    void verticalTableRows() {
        testHtml("""
                <table>
                    <tr>
                        <td>wid</td>
                        <td>kin</td>
                        <td>der</td>
                    </tr>
                </table>
                """,
                "─────\nwid\n/////\nkin\n/////\nder\n─────\n", 5);
    }

    /** Cells with several lines of content, used by the table layout tests. */
    private static final String MULTILINE_CELLS = """
            <table><tr>
                <td><ol><li></li></ol></td>
                <td><ol><li>
                    Aliquam erat volutpat.  Nunc eleifend leo vitae magna.  In id erat non orci commodo lobortis.
                </li>
                <li>
                    Aliquam erat volutpat.
                </li>
                <li></li>
                </ol></td>
                <td><ol><li>
                    Lorem ipsum dolor sit amet, consectetuer adipiscing elit.  Donec hendrerit tempor tellus.
                </li></ol></td>
            </tr>
            </table>""";

    @Test
    void tableWithoutBorders() {
        testHtmlConfDec(new TrivialDecorator(), MULTILINE_CELLS,
                "Aliquam erat volutpat. Nunc eleifend leo     Lorem ipsum dolor sit amet,"
                + "       \nvitae magna. In id erat non orci commodo     consectetuer adipiscing"
                + " elit.     \nlobortis.                                    Donec hendrerit"
                + " tempor tellus.    \nAliquam erat volutpat.                                 "
                + "                        \n",
                80, Config::noTableBorders);
    }

    @Test
    void tableRawMode() {
        testHtmlConfDec(new TrivialDecorator(), MULTILINE_CELLS,
                """
                Aliquam erat volutpat. Nunc eleifend leo vitae magna. In id erat non orci
                commodo lobortis.
                Aliquam erat volutpat.
                Lorem ipsum dolor sit amet, consectetuer adipiscing elit. Donec hendrerit tempor
                tellus.
                """,
                80, conf -> conf.rawMode(true));
    }

    @Test
    void unicodeTable() {
        testHtml("""
                <table>
                      <td>နတမစ</td>
                      <td>နတမစ</td>
                      <td>aaa</td>
                </table>""",
                "────┬────┬───\nနတမစ│နတမစ│aaa\n────┴────┴───\n", 15);
    }

    @Test
    void listInTable() {
        testHtml("""
                <table>
                <td><ol>
                <li>0</li><li>1</li><li>2</li><li>3</li><li>4</li>
                <li>5</li><li>6</li><li>7</li><li>8</li><li>9</li>
                <li>10</li>
                </ol></td>
                </table>""",
                "──────\n1.  0 \n2.  1 \n3.  2 \n4.  3 \n5.  4 \n6.  5 \n7.  6 \n8.  7 \n"
                + "9.  8 \n10. 9 \n11. 10\n──────\n", 6);
    }

    @Test
    void superscript() {
        testHtml("Exponential x<sup>y</sup>", "Exponential x^{y}\n", 80);
        testHtml("Exponential 2<sup>32</sup>", "Exponential 2\u00b2\u00b3\u00b2\n".replace(
                "\u00b2\u00b3\u00b2", "\u00b3\u00b2"), 80);
    }

    @Test
    void headerOverflow() {
        String html = "<blockquote><h3>Foo</h3></blockquote>";
        testHtml(html, "> ### Foo\n", 20);
        testHtmlConf(html, "> ### F\n> ### o\n> ### o\n", 7, conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 6,
                conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 7,
                conf -> conf.minWrapWidth(3));
        testHtmlConf(html, "> ### F\n> ### o\n> ### o\n", 6,
                conf -> conf.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(html, "> ### Foo\n", 7, conf -> conf.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void blockquoteOverflow() {
        String html = "<blockquote><blockquote>Foo</blockquote></blockquote>";
        testHtml(html, "> > Foo\n", 20);
        testHtmlConf(html, "> > F\n> > o\n> > o\n", 5, conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 3,
                conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 4,
                conf -> conf.minWrapWidth(3));
        testHtmlConf(html, "> > F\n> > o\n> > o\n", 3,
                conf -> conf.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(html, "> > Foo\n", 4, conf -> conf.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void listOverflow() {
        String ul = "<ul><li><ul><li>Foo</li></ul></li></ul>";
        testHtml(ul, "* * Foo\n", 20);
        testHtmlConf(ul, "* * F\n    o\n    o\n", 5, conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(ul, Html2TextException.Kind.TOO_NARROW, 3, conf -> conf.minWrapWidth(1));
        testHtmlConf(ul, "* * Foo\n", 4, conf -> conf.minWrapWidth(3).allowWidthOverflow());
        String ol = "<ol><li><ol><li>Foo</li></ol></li></ol>";
        testHtml(ol, "1. 1. Foo\n", 20);
        testHtmlConf(ol, "1. 1. F\n      o\n      o\n", 7, conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(ol, Html2TextException.Kind.TOO_NARROW, 5, conf -> conf.minWrapWidth(1));
        testHtmlConf(ol, "1. 1. Foo\n", 6, conf -> conf.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void definitionOverflow() {
        String html = "<blockquote><dl><dt>Foo</dt><dd>Hello</dd></dl></blockquote>";
        testHtml(html, "> *Foo*\n>   Hello\n", 20);
        testHtmlConf(html, "> *Fo\n> o*\n>   H\n>   e\n>   l\n>   l\n>   o\n", 5,
                conf -> conf.minWrapWidth(1));
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 3,
                conf -> conf.minWrapWidth(1));
        testHtmlConf(html, "> *Foo*\n>   Hel\n>   lo\n", 4,
                conf -> conf.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void overflowWideCharacter() {
        String html = "\uD83D\uDE03";
        testHtmlErrorConf(html, Html2TextException.Kind.TOO_NARROW, 1,
                conf -> conf.minWrapWidth(1));
        testHtmlConf(html, "\uD83D\uDE03\n", 1, conf -> conf.minWrapWidth(1).allowWidthOverflow());
    }

    @Test
    void narrowWidthNested() {
        for (String html : List.of("<h1>Hi</h1>", "<blockquote>Hi</blockquote>",
                "<ul><li>Hi</li></ul>", "<ol><li>Hi</li></ul>",
                "<dl><dt>Foo</dt><dd>Definition of foo</dd></dl>")) {
            Html2TextException thrown = assertThrows(Html2TextException.class,
                    () -> Config.plain().stringFromRead(bytes(html), 1));
            assertEquals(Html2TextException.Kind.TOO_NARROW, thrown.kind());
        }
    }

    @Test
    void tableTooNarrowDoesNotFail() {
        String html = """
                <table><tr>
                    <td><ol><li></li></ol></td>
                    <td>
                        <ol><li>Aliquam erat volutpat. Lorem ipsum dolor sit amet,</li></ol>
                    </td>
                    <td>
                        <ol><li>Lorem ipsum dolor sit</li></ol>
                    </td>
                </tr></table>""";
        call(() -> Html2Text.fromRead(bytes(html), 80));
    }

    @Test
    void emptyTableInList() {
        testHtml("\n<ul>\n  <table>\n    <tr></tr>\n  </table>\n</ul>", "", 80);
    }

    @Test
    void fenceTables() {
        testHtmlConf("""
                   <p>text</p>
                   <table>
                     <tr><th>1</th><th>2</th></tr>
                     <tr><td>3</td><td>4</td></tr>
                     <tr><td>5</td><td>6</td></tr>
                   </table>
                   <p>text</p>
                """,
                """
                text

                ```
                ─┬─
                1│2
                ─┼─
                3│4
                ─┼─
                5│6
                ─┴─
                ```

                text
                """, 12, Config::fenceTables);
    }

    @Test
    void fenceTablesNested() {
        testHtmlConf("""
                   <p>text</p>
                   <table>
                     <tr><th>1</th><th>2</th></tr>
                     <tr>
                       <td>3</td>
                       <td>
                         <table>
                           <tr><td>4</td><td>5</td></tr>
                           <tr><td>6</td><td>7</td></tr>
                         </table>
                       </td>
                     </tr>
                   </table>
                   <p>text</p>
                """,
                """
                text

                ```
                ─┬─────
                1│2    \n─┼─┬───
                3│4│5  \n │─┼───
                 │6│7  \n─┴─┴───
                ```

                text
                """, 12, Config::fenceTables);
    }

    @Test
    void rowspan() {
        testHtml("""
                <table>
                    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>
                    <tr><td>X</td><td rowspan=2>Boo
                            Foo</td><td colspan=3>oh no</td></tr>
                    <tr><td>X123213</td><td rowspan=1 colspan=2>O</td><td rowspan=2>one two</td></tr>
                    <tr><td>Y</td><td colspan=3>Hmm oh</td></tr>
                </table>""",
                """
                ────┬────┬──┬──┬────
                H0  │H1  │H2│H3│H4  \n────┼────┼──┴──┴────
                X   │Boo │oh no     \n────┤Foo ├─────┬────
                X123│    │O    │one \n213 │    │     │two \n────┼────┴─────┤    \nY   │Hmm oh    │    \n────┴──────────┴────
                """, 20);
    }

    @Test
    void rowspanWithEmptyRow() {
        testHtml("""
                <table>
                    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>
                    <tr><td>X</td><td rowspan=3>Boo
                            Foo</td><td colspan=3>oh no</td></tr>
                    <tr><td>X123213</td><td rowspan=2 colspan=2>O</td><td rowspan=3>one two</td></tr>
                    <tr></tr>
                    <tr><td>Y</td><td colspan=3>Hmm oh</td></tr>
                </table>""",
                """
                ────┬────┬──┬──┬────
                H0  │H1  │H2│H3│H4  \n────┼────┼──┴──┴────
                X   │Boo │oh no     \n────┤Foo ├─────┬────
                X123│    │O    │one \n213 │    │     │two \n────┤    │     │    \n────┼────┴─────┤    \nY   │Hmm oh    │    \n────┴──────────┴────
                """, 20);
    }

    @Test
    void rowspanWithShortRow() {
        testHtml("""
                <table>
                    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>
                    <tr><td>foo</td></tr>
                    <tr><td>X</td><td rowspan=2>B
                            F b b o t the</td><td colspan=3>oh no</td></tr>
                    <tr><td>Y</td><td rowspan=1 colspan=2>O</td><td rowspan=2>one two thr fou fiv</td></tr>
                    <tr><td>W</td><td colspan=2>Hmm oh</td></tr>
                </table>""",
                """
                ───┬────┬──┬──┬─────
                H0 │H1  │H2│H3│H4   \n───┴────┴──┴──┴─────
                foo
                ───┬────┬───────────
                X  │B F │oh no      \n   │b b │           \n───┤o t ├─────┬─────
                Y  │the │O    │one  \n   │    │     │two  \n───┼────┴──┬──┤thr  \nW  │Hmm oh │  │fou  \n   │       │  │fiv  \n───┴───────┴──┴─────
                """, 20);
    }

    @Test
    void rowspanUnderflow() {
        testHtml("""
                <table>
                  <tr>
                    <td></td>
                    <td rowspan="2"></td>
                  </tr>
                  <tr>
                    <td></td>
                  </tr>
                </table>
                        """, "\n", 20);
    }

    @Test
    void rowspanZero() {
        testHtml("<table><tr><td rowspan=\"0\">x</td></tr></table>", "─\nx\n─\n", 80);
    }

    @Test
    void fragmentStart() {
        List<List<TaggedLineElement<List<Annotation>>>> rendered = lines("<p id=\"my_id\">Hi</p>", 10)
                .stream().map(TaggedLine::elements).toList();
        assertEquals(List.of(List.of(
                new TaggedLineElement.FragmentStart<List<Annotation>>("my_id"),
                new TaggedLineElement.Str<>(new TaggedString<>("Hi",
                        List.<Annotation>of())))), rendered);
    }

    @Test
    void fragmentStartInList() {
        List<List<TaggedLineElement<List<Annotation>>>> rendered = lines("""
                <ul id="my_id">
                            <li>One</li>
                            <li>Two</li>
                        </ul>""", 10).stream().map(TaggedLine::elements).toList();
        assertEquals(List.of(
                List.of(new TaggedLineElement.FragmentStart<List<Annotation>>("my_id"),
                        new TaggedLineElement.Str<>(new TaggedString<>("* One",
                                List.<Annotation>of()))),
                List.of(new TaggedLineElement.Str<>(new TaggedString<>("* Two",
                        List.<Annotation>of())))), rendered);
    }

    @Test
    void issue252() {
        testHtml("<table><td rowspan=8><tr><tr>", "\n\n\n", 10);
    }

    @Test
    void issue93DoesNotPanic() {
        int[] data = {
            60, 116, 97, 98, 108, 101, 62, 60, 116, 114, 62, 60, 116, 100, 62, 120, 105, 60, 48,
            62, 0, 0, 0, 60, 116, 97, 98, 108, 101, 62, 58, 58, 58, 62, 58, 62, 62, 62, 58, 60,
            112, 32, 32, 32, 32, 32, 32, 32, 71, 87, 85, 78, 16, 16, 62, 60, 15, 16, 16, 16, 16,
            16, 16, 15, 38, 16, 16, 16, 15, 1, 16, 16, 16, 16, 16, 16, 162, 111, 107, 99, 91,
            112, 57, 64, 94, 100, 60, 111, 108, 47, 62, 127, 60, 108, 73, 62, 125, 109, 121, 102,
            99, 122, 110, 102, 114, 98, 60, 97, 32, 104, 114, 101, 102, 61, 98, 111, 103, 32,
            105, 100, 61, 100, 62, 60, 111, 15, 15, 15, 15, 15, 15, 15, 39, 15, 15, 15, 106, 102,
            59, 99, 32, 32, 32, 86, 102, 122, 110, 104, 93, 108, 71, 114, 117, 110, 100, 96, 121,
            57, 60, 107, 116, 109, 247, 62, 60, 32, 60, 122, 98, 99, 98, 97, 32, 119, 127, 127,
            62, 60, 112, 62, 121, 116, 60, 47, 116, 100, 62, 62, 60, 111, 98, 62, 123, 110, 109,
            97, 101, 105, 119, 60, 112, 101, 101, 122, 102, 63, 120, 97, 62, 60, 101, 62, 60,
            120, 109, 112, 32, 28, 52, 55, 50, 50, 49, 52, 185, 150, 99, 62, 255, 112, 76, 85,
            60, 112, 62, 73, 100, 116, 116, 60, 75, 50, 73, 116, 120, 110, 127, 255, 118, 32, 42,
            40, 49, 33, 112, 32, 36, 107, 57, 60, 5, 163, 62, 49, 55, 32, 33, 118, 99, 63, 60,
            109, 107, 43, 119, 100, 62, 60, 104, 58, 101, 163, 163, 163, 163, 220, 220, 220, 220,
            220, 220, 220, 220, 220, 220, 220, 220, 1, 107, 117, 107, 108, 44, 102, 58, 60, 116,
            101, 97, 106, 98, 59, 60, 115, 109, 52, 58, 115, 98, 62, 232, 110, 114, 32, 60, 117,
            93, 120, 112, 119, 111, 59, 98, 120, 61, 206, 19, 61, 206, 19, 59, 1, 110, 102, 60,
            115, 0, 242, 64, 203, 8, 111, 50, 59, 121, 122, 32, 42, 35, 32, 37, 101, 120, 104,
            121, 0, 242, 59, 63, 121, 231, 130, 130, 130, 170, 170, 1, 32, 0, 0, 0, 28, 134, 200,
            90, 119, 48, 60, 111, 108, 118, 119, 116, 113, 59, 100, 60, 117, 43, 110, 99, 9, 216,
            157, 137, 216, 157, 246, 167, 62, 60, 104, 61, 43, 28, 134, 200, 105, 119, 48, 60,
            122, 110, 0, 242, 61, 61, 114, 231, 130, 130, 130, 170, 170, 170, 233, 222, 222, 162,
            163, 163, 163, 163, 163, 163, 163, 85, 100, 116, 99, 61, 60,
        };
        byte[] bytes = new byte[data.length];
        for (int i = 0; i < data.length; i++) {
            bytes[i] = (byte) data[i];
        }
        try {
            Config.withDecorator(new TrivialDecorator()).stringFromRead(bytes, 1);
        } catch (Html2TextException e) {
            // Either outcome is acceptable; this document must not crash the renderer.
        }
    }

    @Test
    void issue187DoesNotPanic() {
        String html = "<div><table><tbody><tr><td><div><table><tbody><tr><td><div><pre>"
                + "na na na na na na na na na na na na na na na</p></div></td></tr>/<tbody>"
                + "</table></div></td></tr>/<tbody></table></div>";
        try {
            Config.plain().stringFromRead(bytes(html), 17);
        } catch (Html2TextException e) {
            // Either outcome is acceptable; the document must not crash the renderer.
        }
    }

    @Test
    void maximumWidth() {
        String html = "<table><td><p>3,266</p>";
        call(() -> Html2Text.fromReadWithDecorator(bytes(html), Usize.MAX,
                new html2text.render.PlainDecorator()));
    }

    @Test
    void linksOutsideTable() {
        String html = """
                <table>
                <tbody>
                <tr><td><a href="https://example.com/verylonglinks"><img src="http://www.twitter.com/img/icon_twitter.png" alt="Twitter"></a></td>
                    <td><a href="http://www.facebook.com/pages"><img src="http://www.facebook.com/icon_facebook.png" alt="Facebook"></a></td>
                        </tr>
                        </tbody>
                        </table>
                """;
        assertEquals("""
                ──────────────┬───────────────
                [[Twitter]][1]│[[Facebook]][2]
                ──────────────┴───────────────

                [1]: https://example.com/verylonglinks
                [2]: http://www.facebook.com/pages
                """, call(() -> Html2Text.fromRead(bytes(html), 80)));
    }
}
