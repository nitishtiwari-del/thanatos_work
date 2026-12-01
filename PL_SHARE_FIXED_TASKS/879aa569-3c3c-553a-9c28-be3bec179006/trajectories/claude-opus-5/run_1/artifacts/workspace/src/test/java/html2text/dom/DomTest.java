// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.dom;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

/** Tests of the parsing of documents into the tree the renderer walks. */
class DomTest {

    /** Returns a compact description of the tree, one line per node. */
    private static String tree(String html) {
        StringBuilder result = new StringBuilder();
        describe(Dom.parse(html), 0, result);
        return result.toString();
    }

    private static void describe(DomNode node, int depth, StringBuilder out) {
        out.append(" ".repeat(depth));
        switch (node.kind()) {
            case DOCUMENT -> out.append("#document");
            case DOCTYPE -> out.append("!doctype ").append(node.name());
            case ELEMENT -> {
                out.append('<').append(node.name());
                if (!DomNode.HTML_NS.equals(node.namespace())) {
                    out.append(" @").append(node.namespace().replaceAll(".*/", ""));
                }
                for (Attribute attribute : node.attributes()) {
                    out.append(' ').append(attribute.name()).append('=')
                            .append(attribute.value());
                }
                out.append('>');
            }
            case COMMENT -> out.append("<!--").append(node.text()).append("-->");
            case TEXT -> out.append('"').append(node.text().replace("\n", "\\n")).append('"');
            default -> out.append('?');
        }
        out.append('\n');
        for (DomNode child : node.children()) {
            describe(child, depth + 1, out);
        }
    }

    @Test
    void simpleDocument() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <p>
                    "Hello"
                """, tree("<p>Hello</p>"));
    }

    @Test
    void attributesAreLowercased() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <div class=Foo id=bar>
                    "x"
                """, tree("<DIV CLASS=Foo ID=bar>x</DIV>"));
    }

    @Test
    void textNodesAreMerged() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   "ab"
                """, tree("a</b>b"));
    }

    @Test
    void commentsSeparateText() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <p>
                    "a"
                    <!-- c -->
                    "b"
                """, tree("<p>a<!-- c -->b"));
    }

    @Test
    void textInTableIsFosterParented() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   "text"
                   <table>
                    <tbody>
                     <tr>
                      <td>
                       "cell"
                """, tree("<table>text<tr><td>cell</td></tr></table>"));
    }

    @Test
    void fosterParentingKeepsTheOrderOfTheSource() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   "a"
                   <b>
                    "c"
                   "d"
                   <table>
                    <tbody>
                     <tr>
                      <td>
                       "e"
                """, tree("<table>a<b>c</b>d<tr><td>e</table>"));
    }

    @Test
    void htmlElementsBreakOutOfForeignContent() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <svg @svg>
                    "a"
                   <b>
                    "cd"
                """, tree("<svg>a<b>c</svg>d"));
    }

    @Test
    void svgTitleStaysInTheSvg() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <p>
                    <svg @svg>
                     <title @svg>
                      "t"
                """, tree("<p><svg><title>t</title></svg></p>"));
    }

    @Test
    void cdataSectionsAreBogusComments() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   "a"
                   <!--_CDATA_b-->
                   "c]]>d"
                """, tree("a<![CDATA[b>c]]>d"));
    }

    @Test
    void unclosedRawTextRunsToTheEnd() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <textarea>
                    "a<div>b</div>"
                """, tree("<textarea>a<div>b</div>"));
    }

    @Test
    void templateContentsAreNotChildren() {
        assertEquals("""
                #document
                 <html>
                  <head>
                   <template>
                  <body>
                   <p>
                    "y"
                """, tree("<template><p>x</p></template><p>y"));
    }

    @Test
    void noscriptInTheHeadIsMarkupInTheBody() {
        // The element is parsed under another name so that its contents are markup, which puts
        // it in the body; as the renderer renders such an element transparently, the text comes
        // out where the original puts it.
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <noscript>
                    <p>
                     "a"
                   <p>
                    "b"
                """, tree("<noscript><p>a</p></noscript><p>b</p>"));
        // A stylesheet in such an element is still found by the CSS extraction, wherever the
        // element ends up.
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <noscript>
                    <style>
                     "p{}"
                   <p>
                    "b"
                """, tree("<noscript><style>p{}</style></noscript><p>b</p>"));
    }

    @Test
    void tagNamesKeepTheirControlCharacters() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <p\u0010>
                    "x"
                """, tree("<p\u0010>x"));
        // A tag the parser renames keeps its new name.
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <img src=x alt=y>
                """, tree("<image src=x alt=y>"));
    }

    @Test
    void characterReferences() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   "a&b\u00a0cA\uFFFD"
                """, tree("a&amp;b&nbsp;c&#65;&#0;"));
    }

    @Test
    void lossyDecoding() {
        assertEquals("A\uFFFDB", Dom.decodeUtf8Lossy(new byte[] {65, (byte) 0xFF, 66}));
        assertEquals("A\uFFFD", Dom.decodeUtf8Lossy(new byte[] {65, (byte) 0xC3}));
        assertEquals("A\uFFFD(", Dom.decodeUtf8Lossy(new byte[] {65, (byte) 0xC3, 0x28}));
        assertEquals("A\uFFFD\uFFFDA",
                Dom.decodeUtf8Lossy(new byte[] {65, (byte) 0xE0, (byte) 0x80, 65}));
        assertEquals("A\uFFFDA",
                Dom.decodeUtf8Lossy(new byte[] {65, (byte) 0xF0, (byte) 0x90, 65}));
        assertEquals("\uFFFD\uFFFD\uFFFD",
                Dom.decodeUtf8Lossy(new byte[] {(byte) 0xED, (byte) 0xA0, (byte) 0x80}));
        assertEquals("caf\u00e9 \u4e00",
                Dom.decodeUtf8Lossy("caf\u00e9 \u4e00".getBytes(
                        java.nio.charset.StandardCharsets.UTF_8)));
    }

    @Test
    void carriageReturnsBecomeLineFeeds() {
        assertEquals("""
                #document
                 <html>
                  <head>
                  <body>
                   <pre>
                    "A\\nB\\nC"
                """, tree("<pre>A\r\nB\rC"));
    }
}
