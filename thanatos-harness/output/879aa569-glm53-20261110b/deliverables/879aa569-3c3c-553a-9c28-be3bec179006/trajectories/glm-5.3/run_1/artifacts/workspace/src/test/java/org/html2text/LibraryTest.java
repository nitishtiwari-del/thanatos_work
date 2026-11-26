// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.util.ArrayList;
import java.util.List;

import org.html2text.config.Config;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichAnnotation;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TextDecorator.DecoratedText;
import org.html2text.render.TrivialDecorator;
import org.html2text.dom.DomNode;
import org.html2text.render.RichDecorator;
import org.junit.jupiter.api.Test;

/**
 * Ports of the original crate's tests which need more than a single call to a
 * {@code test_html*} helper: repeated inputs, rendering a tree more than once,
 * annotated lines, a custom decorator and DOM serialisation.
 */
class LibraryTest extends Html2TextTestBase {
    /** The HTML the original calls {@code get_lines} on, with a fragment id. */
    private static List<TaggedLine<List<Void>>> getLines(byte[] html, long width)
            throws Exception {
        return Config.plain().linesFromRead(html, width);
    }

    @Test
    void testDeeplyNested() {
        deeply(() -> {
            try {
                testHtml(bytes("<foo>".repeat(1000)), "", 10);
            } catch (Exception e) {
                throw new RuntimeException(e);
            }
        });
    }

    @Test
    void testDeeplyNestedTable() throws Exception {
        int rpt = 1000;
        String open = "<table><tr><td>hi</td><td>".repeat(rpt);
        String close = "</td></tr></table>".repeat(rpt);
        byte[] html = bytes(open + close);

        String cell = "──────────\nhi\n//////////\n";
        String result = cell.repeat(rpt - 3)
                + "──┬──┬───\nhi│hi│hi \n──┴──┴───\n"
                + "──────────\n".repeat(rpt - 3);
        testHtml(html, result, 10);
    }

    @Test
    void testMultiParse() throws Exception {
        byte[] html = bytes(
                "one two three four five six seven eight nine ten eleven twelve thirteen "
                        + "fourteen fifteen sixteen seventeen");
        RenderTree tree = Html2Text.parse(html);
        assertEquals("one two three four five six seven eight nine ten eleven twelve "
                + "thirteen fourteen\nfifteen sixteen seventeen\n",
                Config.plain().renderToString(tree, 80));
        assertEquals("one two three four five six seven eight nine ten eleven twelve\n"
                + "thirteen fourteen fifteen sixteen seventeen\n",
                Config.plain().renderToString(tree, 70));
        assertEquals("one two three four five six seven eight nine ten\n"
                + "eleven twelve thirteen fourteen fifteen sixteen\nseventeen\n",
                Config.plain().renderToString(tree, 50));
    }

    @Test
    void testReadRich() throws Exception {
        List<TaggedLine<List<RichAnnotation>>> lines = Config.rich()
                .renderToLines(Html2Text.parse(bytes("<strong>bold</strong>")), 80);
        List<RichAnnotation> tag = List.of(RichAnnotation.STRONG);
        TaggedLine<List<RichAnnotation>> line = TaggedLine.fromString("bold", tag);
        assertEquals(List.of(line), lines);
    }

    @Test
    void testReadRichNodecorate() throws Exception {
        List<TaggedLine<List<RichAnnotation>>> lines = Config.rich()
                .renderToLines(Html2Text.parse(bytes("<strong>bold</strong>")), 80);
        List<RichAnnotation> tag = List.of(RichAnnotation.STRONG);
        TaggedLine<List<RichAnnotation>> line = TaggedLine.fromString("bold", tag);
        assertEquals(List.of(line), lines);
    }

    @Test
    void testReadCustom() throws Exception {
        List<TaggedLine<List<Void>>> lines = Config.withDecorator(new TrivialDecorator())
                .renderToLines(Html2Text.parse(bytes("<strong>bold</strong>")), 80);
        // The original expects a tag of vec![()], the trivial decorator's unit
        // annotation, which is null here.
        List<Void> tag = java.util.Collections.singletonList(null);
        TaggedLine<List<Void>> line = TaggedLine.fromString("bold", tag);
        assertEquals(List.of(line), lines);
    }

    @Test
    void testPreRich() throws Exception {
        assertEquals(
                List.of(TaggedLine.fromString("test", List.of(RichAnnotation.preformat(false)))),
                Config.rich().renderToLines(Html2Text.parse(bytes("<pre>test</pre>")), 100));
        assertEquals(
                List.of(TaggedLine.fromString("test", List.of(RichAnnotation.preformat(false))),
                        TaggedLine.fromString("long", List.of(RichAnnotation.preformat(true)))),
                Config.rich().renderToLines(Html2Text.parse(bytes("<pre>testlong</pre>")), 4));
        // The similar html with <p> and white-space: pre should not have the
        // Preformat tags.
        assertEquals(
                List.of(TaggedLine.fromString("test", List.of()),
                        TaggedLine.fromString("long", List.of())),
                Config.rich().renderToLines(
                        Html2Text.parse(bytes("<p style=\"white-space: pre\">testlong</p>")), 4));
    }

    /**
     * The original's {@code TestDecorator}: plain text decoration, but with a
     * {@code finalise} which adds an empty tagged line.
     */
    private static final class TestDecorator implements TextDecorator<Boolean> {
        @Override
        public Boolean defaultAnnotation() {
            return false;
        }

        @Override
        public DecoratedText<Boolean> decorateLinkStart(String url) {
            return new DecoratedText<>("", false);
        }

        @Override
        public String decorateLinkEnd() {
            return "";
        }

        @Override
        public DecoratedText<Boolean> decorateEmStart() {
            return new DecoratedText<>("", false);
        }

        @Override
        public String decorateEmEnd() {
            return "";
        }

        @Override
        public DecoratedText<Boolean> decorateStrongStart() {
            return new DecoratedText<>("", false);
        }

        @Override
        public String decorateStrongEnd() {
            return "";
        }

        @Override
        public DecoratedText<Boolean> decorateStrikeoutStart() {
            return new DecoratedText<>("", false);
        }

        @Override
        public String decorateStrikeoutEnd() {
            return "";
        }

        @Override
        public DecoratedText<Boolean> decorateCodeStart() {
            return new DecoratedText<>("", false);
        }

        @Override
        public String decorateCodeEnd() {
            return "";
        }

        @Override
        public Boolean decoratePreformatFirst() {
            return false;
        }

        @Override
        public Boolean decoratePreformatCont() {
            return false;
        }

        @Override
        public DecoratedText<Boolean> decorateImage(String src, String title) {
            return new DecoratedText<>("", false);
        }

        @Override
        public String headerPrefix(long level) {
            return "#".repeat((int) level) + " ";
        }

        @Override
        public String quotePrefix() {
            return "> ";
        }

        @Override
        public String unorderedItemPrefix() {
            return "* ";
        }

        @Override
        public String orderedItemPrefix(long i) {
            return i + ". ";
        }

        @Override
        public List<TaggedLine<Boolean>> finalise(List<String> links) {
            return List.of(TaggedLine.fromString("", true));
        }

        @Override
        public TextDecorator<Boolean> makeSubblockDecorator() {
            return new TestDecorator();
        }
    }

    @Test
    void testFinalise() throws Exception {
        assertEquals(List.of(TaggedLine.fromString("test", List.of()),
                new TaggedLine<>(),
                new TaggedLine<>()),
                Config.withDecorator(new TestDecorator()).linesFromRead(bytes("test"), 80));
    }

    @Test
    void testMaxWidth() throws Exception {
        String html = "<table><td><p>3,266</p>";
        PlainDecorator decorator = new PlainDecorator();
        // usize::MAX
        Html2Text.fromReadWithDecorator(bytes(html), USize.MAX_VALUE, decorator);
    }

    @Test
    void testPreservingEmptyNewlinesInPreBlocks() throws Exception {
        String html = "<pre>\nTest.\n\n\nEnd.\n</pre>";
        TrivialDecorator decorator = new TrivialDecorator();
        String text = Html2Text.fromReadWithDecorator(bytes(html), 20, decorator);
        assertEquals("Test.\n\n\nEnd.\n", text);
    }

    @Test
    void testLinksOutsideTable() throws Exception {
        String html = "\n<table>\n<tbody>\n<tr><td><a href=\"https://example.com/verylonglinks\">"
                + "<img src=\"http://www.twitter.com/img/icon_twitter.png\" alt=\"Twitter\">"
                + "</a></td>\n"
                + "    <td><a href=\"http://www.facebook.com/pages\">"
                + "<img src=\"http://www.facebook.com/icon_facebook.png\" alt=\"Facebook\">"
                + "</a></td>\n        </tr>\n        </tbody>\n        </table>\n";
        String text = Html2Text.fromRead(bytes(html), 80);
        assertEquals("──────────────┬───────────────\n[[Twitter]][1]│[[Facebook]][2]\n"
                + "──────────────┴───────────────\n\n"
                + "[1]: https://example.com/verylonglinks\n"
                + "[2]: http://www.facebook.com/pages\n", text);
    }

    @Test
    void testNarrowWidthNested() {
        // Check different things which cause narrowing
        String[] cases = {
            "<h1>Hi</h1>",
            "<blockquote>Hi</blockquote>",
            "<ul><li>Hi</li></ul>",
            "<ol><li>Hi</li></ul>",
            "<dl><dt>Foo</dt><dd>Definition of foo</dd></dl>",
        };
        for (String html : cases) {
            assertTooNarrow(bytes(html), 1);
        }
    }

    @Test
    void testIssue93X() throws Exception {
        byte[] data = bytesOf(60, 116, 97, 98, 108, 101, 62, 60, 116, 114, 62, 60, 116, 100,
                62, 120, 105, 60, 48, 62, 0, 0, 0, 60, 116, 97, 98, 108, 101, 62, 58, 58, 58, 62,
                58, 62, 62, 62, 58, 60, 112, 32, 32, 32, 32, 32, 32, 32, 71, 87, 85, 78, 16, 16, 62,
                60, 15, 16, 16, 16, 16, 16, 16, 15, 38, 16, 16, 16, 15, 1, 16, 16, 16, 16, 16, 16,
                162, 111, 107, 99, 91, 112, 57, 64, 94, 100, 60, 111, 108, 47, 62, 127, 60, 108,
                73, 62, 125, 109, 121, 102, 99, 122, 110, 102, 114, 98, 60, 97, 32, 104, 114, 101,
                102, 61, 98, 111, 103, 32, 105, 100, 61, 100, 62, 60, 111, 15, 15, 15, 15, 15, 15,
                15, 39, 15, 15, 15, 106, 102, 59, 99, 32, 32, 32, 86, 102, 122, 110, 104, 93, 108,
                71, 114, 117, 110, 100, 96, 121, 57, 60, 107, 116, 109, 247, 62, 60, 32, 60, 122,
                98, 99, 98, 97, 32, 119, 127, 127, 62, 60, 112, 62, 121, 116, 60, 47, 116, 100, 62,
                62, 60, 111, 98, 62, 123, 110, 109, 97, 101, 105, 119, 60, 112, 101, 101, 122, 102,
                63, 120, 97, 62, 60, 101, 62, 60, 120, 109, 112, 32, 28, 52, 55, 50, 50, 49, 52,
                185, 150, 99, 62, 255, 112, 76, 85, 60, 112, 62, 73, 100, 116, 116, 60, 75, 50, 73,
                116, 120, 110, 127, 255, 118, 32, 42, 40, 49, 33, 112, 32, 36, 107, 57, 60, 5, 163,
                62, 49, 55, 32, 33, 118, 99, 63, 60, 109, 107, 43, 119, 100, 62, 60, 104, 58, 101,
                163, 163, 163, 163, 220, 220, 220, 220, 220, 220, 220, 220, 220, 220, 220, 220, 220,
                1, 107, 117, 107, 108, 44, 102, 58, 60, 116, 101, 97, 106, 98, 59, 60, 115, 109, 52,
                58, 115, 98, 62, 232, 110, 114, 32, 60, 117, 93, 120, 112, 119, 111, 59, 98, 120,
                61, 206, 19, 61, 206, 19, 59, 1, 110, 102, 60, 115, 0, 242, 64, 203, 8, 111, 50,
                59, 121, 122, 32, 42, 35, 32, 37, 101, 120, 104, 121, 0, 242, 59, 63, 121, 231,
                130, 130, 130, 170, 170, 1, 32, 0, 0, 0, 28, 134, 200, 90, 119, 48, 60, 111, 108,
                118, 119, 116, 113, 59, 100, 60, 117, 43, 110, 99, 9, 216, 157, 137, 216, 157, 246,
                167, 62, 60, 104, 61, 43, 28, 134, 200, 105, 119, 48, 60, 122, 110, 0, 242, 61, 61,
                114, 231, 130, 130, 130, 170, 170, 170, 233, 222, 222, 162, 163, 163, 163, 163,
                163, 163, 163, 85, 100, 116, 99, 61, 60, 163, 163, 163, 163, 163, 220, 220, 1, 109,
                112, 105, 10, 59, 105, 220, 215, 10, 59, 122, 100, 100, 121, 97, 43, 43, 43, 102,
                122, 100, 60, 62, 114, 116, 122, 115, 61, 60, 115, 101, 62, 215, 215, 215, 215,
                215, 98, 59, 60, 109, 120, 57, 60, 97, 102, 113, 229, 43, 43, 43, 43, 43, 43, 43,
                43, 43, 35, 43, 43, 101, 58, 60, 116, 98, 101, 107, 98, 43, 43, 43, 43, 43, 43,
                43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43, 43,
                43, 98, 99, 62, 60, 112, 102, 59, 124, 107, 111, 97, 98, 108, 118, 60, 116, 102,
                101, 104, 97, 62, 60, 255, 127, 46, 60, 116, 101, 62, 60, 105, 102, 63, 116, 116,
                60, 47, 116, 101, 62, 62, 60, 115, 98, 62, 123, 109, 108, 97, 100, 119, 118, 60,
                111, 99, 97, 103, 99, 62, 60, 255, 127, 46, 60, 103, 99, 62, 60, 116, 98, 63, 60,
                101, 62, 60, 109, 109, 231, 130, 130, 130, 213, 213, 213, 233, 222, 222, 59, 101,
                103, 58, 60, 100, 111, 61, 65, 114, 104, 60, 47, 101, 109, 62, 60, 99, 99, 172,
                97, 97, 58, 60, 119, 99, 64, 126, 118, 104, 100, 100, 107, 105, 60, 120, 98, 255,
                255, 255, 0, 60, 255, 127, 46, 60, 113, 127);
        // The original only checks that this does not panic.
        swallow(data, 1);
    }

    @Test
    void testTableTooNarrow() throws Exception {
        byte[] tbl = bytes("<table><tr>\n    <td><ol><li></li></ol></td>\n    <td>\n"
                + "        <ol><li>Aliquam erat volutpat. Lorem ipsum dolor sit amet,</li></ol>\n"
                + "    </td>\n    <td>\n        <ol><li>Lorem ipsum dolor sit</li></ol>\n"
                + "    </td>\n</tr></table>");
        Html2Text.fromRead(tbl, 80);
    }

    @Test
    void testIssue187() {
        byte[] html = bytes("<div><table><tbody><tr><td><div><table><tbody><tr><td><div>"
                + "<pre>na na na na na na na na na na na na na na na</p></div></td></tr>/"
                + "<tbody></table></div></td></tr>/<tbody></table></div>");
        swallow(html, 17);
    }

    @Test
    void fragSimple() throws Exception {
        List<TaggedLine<List<Void>>> lines = getLines(bytes("<p id=\"my_id\">Hi</p>"), 10);
        List<List<TaggedLine.Element<List<Void>>>> elements = new ArrayList<>();
        for (TaggedLine<List<Void>> line : lines) {
            elements.add(new ArrayList<>(line.elements()));
        }
        assertEquals(List.of(List.of(TaggedLine.Element.fragment("my_id"),
                TaggedLine.Element.of(new TaggedLine.TaggedString<>("Hi", List.<Void>of())))),
                elements);
    }

    @Test
    void fragList() throws Exception {
        List<TaggedLine<List<Void>>> lines = getLines(bytes("<ul id=\"my_id\">\n"
                + "            <li>One</li>\n            <li>Two</li>\n        </ul>"), 10);
        List<List<TaggedLine.Element<List<Void>>>> elements = new ArrayList<>();
        for (TaggedLine<List<Void>> line : lines) {
            elements.add(new ArrayList<>(line.elements()));
        }
        assertEquals(List.of(
                List.of(TaggedLine.Element.fragment("my_id"),
                        TaggedLine.Element.of(new TaggedLine.TaggedString<>("* One", List.<Void>of()))),
                List.of(TaggedLine.Element.of(
                        new TaggedLine.TaggedString<>("* Two", List.<Void>of())))),
                elements);
    }

    @Test
    void testSerialiseFull() {
        DomNode dom = Config.plain().parseHtml(bytes("<p>Hello</p>"));
        assertEquals("<html><head></head><body><p>Hello</p></body></html>", dom.serialize());
    }

    @Test
    void testColouredMulti() throws Exception {
        Config<RichAnnotation> config = Config.rich().useDocCss();
        DomNode dom = config.parseHtml(bytes("""
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <p>Test paragraph with <span class="red">red</span> text</p>
                """));
        RenderTree rt = config.domToRenderTree(dom);
        assertEquals("Test\nparagraph\nwith <R>red</R>\ntext\n",
                config.renderColoured(rt, 10, Html2TextTestBase::testColourMap));
        assertEquals("Test paragraph with <R>red</R> text\n",
                config.renderColoured(rt, 100, Html2TextTestBase::testColourMap));
    }

    @Test
    void testColouredImportant() throws Exception {
        Config<RichAnnotation> config = Config.rich().useDocCss();
        DomNode dom = config.parseHtml(bytes("""
                  <style>
                      .red {
                          color:#FF0000 !important;
                      }
                  </style>
                <p>Test paragraph with <span class="red">red</span> text</p>
                """));
        RenderTree rt = config.domToRenderTree(dom);
        assertEquals("Test\nparagraph\nwith <R>red</R>\ntext\n",
                config.renderColoured(rt, 10, Html2TextTestBase::testColourMap));
        assertEquals("Test paragraph with <R>red</R> text\n",
                config.renderColoured(rt, 100, Html2TextTestBase::testColourMap));
    }

    @Test
    void testIssue2851() {
        byte[] html = bytes("/p>\n<table><td colspan=\"3\"><td rowspan=\"3\" colspan=\"5\">"
                + "<tr><td rowspan=\"2\"><tr><td rowspan=\"2\"><tr><td><td rowspan=\"2\"><b>Foo"
                + "<td rowspan=\"2\" colspan=\"8\"><b><a href=\"/\" title=\"title\">Bar"
                + "<tr><td><td><");
        swallow(html, 10000);
    }

    @Test
    void testIssue2852() {
        byte[] html = bytes("\n    <table>\n    <td rowspan=\"2\">foo bar</table>\n"
                + "    <table>\n    <td>x<td>y");
        swallow(html, 10000);
    }

    @Test
    void testNestedPartial() {
        byte[] html = bytes("<ul><li>".repeat(15000));
        deeply(() -> assertTooNarrow(html, 78));
    }

    /** The trivial decorator is usable in the same way as the original's. */
    @Test
    void testTrivialDecoratorUsable() throws Exception {
        assertEquals("bold\n",
                Html2Text.fromReadWithDecorator(bytes("<strong>bold</strong>"), 80,
                        new TrivialDecorator()));
        assertEquals("bold\n",
                Html2Text.fromReadWithDecorator(bytes("<strong>bold</strong>"), 80,
                        new PlainDecorator()));
    }
}
