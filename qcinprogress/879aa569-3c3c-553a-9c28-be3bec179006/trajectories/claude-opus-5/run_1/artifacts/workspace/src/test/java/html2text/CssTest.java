// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import static html2text.TestHelpers.bytes;
import static html2text.TestHelpers.call;
import static html2text.TestHelpers.testHtmlColoured;
import static html2text.TestHelpers.testHtmlColouredConf;
import static html2text.TestHelpers.testHtmlConf;
import static html2text.TestHelpers.testHtmlCss;
import static html2text.TestHelpers.testHtmlStyle;
import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

import html2text.config.Config;
import html2text.dom.DomNode;

/** The CSS tests of the original library. */
class CssTest {

    @Test
    void displayNone() {
        testHtmlCss("""
                  <style>
                      .hide { display: none; }
                  </style>
                <p>Hello</p>
                <p class="hide">Ignore</p>
                <p>There</p>""",
                "Hello\n\nThere\n", 20);
        testHtmlStyle("<p>Hello</p><p class=\"hide\">Ignore</p><p>There</p>",
                " .hide { display: none; }", "Hello\n\nThere\n", 20);
    }

    @Test
    void selectorElementName() {
        testHtmlCss("""
                  <style>
                      div { display: none; }
                  </style>
                <p>Hello</p>
                <div>Ignore</div>
                <p>There</p>""",
                "Hello\n\nThere\n", 20);
    }

    @Test
    void selectorChildAndDescendant() {
        testHtmlCss("""
                  <style>
                      .someclass > * > span > span {
                          display: none;
                      }
                  </style>
                <p>Hello</p>
                <div class="someclass">Ok
                <p>
                 <span>Span1<span>Span2</span></span>
                </p>
                <div>
                 <span>Span1<span>Span2</span></span>
                </div>
                </div>
                <p>There</p>""",
                "Hello\n\nOk\n\nSpan1\n\nSpan1\n\nThere\n", 20);
    }

    @Test
    void colouredLink() {
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <p>Test <a class="red" href="foo">red</a></p>
                """, "Test <R>red</R>\n", 20);
    }

    @Test
    void backgroundColour() {
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                          background-color:#00FF00;
                      }
                  </style>
                <p>Test <span class="red">red</span></p>
                """, "Test <g><R>red</R></g>\n", 20);
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                          background-color:#00FF00;
                      }
                  </style>
                <p>Test <span class="red">red</span> and <span style="color: #00ff00">green</span></p>
                """, "Test <g><R>red</R></g> and <G>green</G>\n", 40);
        testHtmlColoured("""
                  <style>
                      .but {
                          background-color:#00FF00;
                      }
                  </style>
                <p>Test <span class="but">Two words</span> bg</p>
                """, "Test <g>Two words</g> bg\n", 30);
    }

    @Test
    void colouredUnknownElement() {
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <p>Test <blah class="red" href="foo">red</blah></p>
                """, "Test <R>red</R>\n", 20);
    }

    @Test
    void colourAttribute() {
        testHtmlColoured("<p>Test <font color=\"red\">red</font></p>\n", "Test <R>red</R>\n", 20);
    }

    @Test
    void colouredLists() {
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <ul>
                  <li class="red">Line one</li>
                  <li>Line <span class="red">two</span></li>
                </ul>
                """, "* <R>Line one</R>\n* Line <R>two</R>\n", 20);
        testHtmlColoured("""
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <ol>
                  <li class="red">Line one</li>
                  <li>Line <span class="red">two</span></li>
                </ul>
                """, "1. <R>Line one</R>\n2. Line <R>two</R>\n", 20);
    }

    @Test
    void colouredAtSeveralWidths() {
        String html = """
                  <style>
                      .red {
                          color:#FF0000;
                      }
                  </style>
                <p>Test paragraph with <span class="red">red</span> text</p>
                """;
        Config config = Config.rich().useDocCss();
        DomNode document = config.parseHtml(bytes(html));
        RenderTree tree = call(() -> config.domToRenderTree(document));
        assertEquals("Test\nparagraph\nwith <R>red</R>\ntext\n",
                call(() -> config.renderColoured(tree, 10, TestHelpers::testColourMap)));
        assertEquals("Test paragraph with <R>red</R> text\n",
                call(() -> config.renderColoured(tree, 100, TestHelpers::testColourMap)));
    }

    @Test
    void importantColour() {
        String html = """
                  <style>
                      .red {
                          color:#FF0000 !important;
                      }
                  </style>
                <p>Test paragraph with <span class="red">red</span> text</p>
                """;
        Config config = Config.rich().useDocCss();
        DomNode document = config.parseHtml(bytes(html));
        RenderTree tree = call(() -> config.domToRenderTree(document));
        assertEquals("Test paragraph with <R>red</R> text\n",
                call(() -> config.renderColoured(tree, 100, TestHelpers::testColourMap)));
    }

    @Test
    void colouredWordBoundaries() {
        String html = """
                <head><style>em { color: white; }</style></head>
                            <body>
                                Hello *<em>there</em>* boo""";
        testHtmlColoured(html, "Hello *<W>there</W>* boo\n", 20);
        testHtmlColoured(html, "Hello *<W>there</W>*\nboo\n", 13);
        testHtmlColoured(html, "Hello\n*<W>there</W>* boo\n", 12);
        testHtmlColoured(html, "Hello\n*<W>there</W>*\nboo\n", 10);
        testHtmlColoured(html, "Hello\n*<W>there</W>\n* boo\n", 6);
        testHtmlColoured(html, "Hello\n*<W>ther</W>\n<W>e</W>*\nboo\n", 5);
        testHtmlColoured(html, "Hell\no\n*<W>the</W>\n<W>re</W>*\nboo\n", 4);
    }

    @Test
    void maxHeightZero() {
        testHtmlCss("""
                <div style="max-height: 0; overflow-y: hidden">This should be hidden</div>
                <p>Hello</p>""", "Hello\n", 20);
    }

    @Test
    void heightZero() {
        testHtmlCss("""
                <div style="height: 0; overflow: hidden">This should be hidden</div>
                <p>Hello</p>""", "Hello\n", 20);
    }

    @Test
    void selectorHash() {
        testHtmlColoured("""
                <head><style>
                #foo {
                    color: #f00;
                }
                p#bar {
                    color: #0f0;
                }
                div#baz {
                    color: #00f;
                }
                *#qux {
                    color: #fff;
                }
                </style></head><body>

                <p id="foo">Foo</p>
                <p id="bar">Bar</p>
                <p id="baz">Baz</p>
                <p id="qux">Qux</p>
                """, "<R>Foo</R>\n\n<G>Bar</G>\n\nBaz\n\n<W>Qux</W>\n", 20);
    }

    @Test
    void selectorChildAndDescendantColours() {
        testHtmlColoured("""
                <head><style>
                p.d span { /* descendent */
                    color: #f00;
                }
                p.c > span { /* child */
                    color: #0f0;
                }
                </style></head><body>

                <p class="d">X<span>C</span><dummy><span>D</span></dummy>Y</p>
                <p class="c"><span>C</span><dummy><span>D</span></dummy></p>
                """, "X<R>CD</R>Y\n\n<G>C</G>D\n", 20);
    }

    @Test
    void colouredTableRow() {
        testHtmlColoured("""
                <head><style>
                tr.r {
                    color: #f00;
                }
                </style></head><body>
                <table>
                 <tr>
                   <td>Row</td><td>One</td>
                 </tr>
                 <tr class="r">
                   <td>Row</td><td>Two</td>
                 </tr>
                 <tr>
                   <td>Row</td><td>Three</td>
                 </tr>
                </table>
                """,
                "───┬─────\nRow│One  \n───┼─────\n<R>Row│Two  </R>\n<R>───┼─────</R>\n"
                + "Row│Three\n───┴─────\n", 20);
    }

    @Test
    void cssLevels() {
        testHtmlColouredConf("""
                <head><style>
                    .doc_red { color: #f00; }
                    .doc_red_imp { color: #f00 !important; }
                </style></head>
                <body>
                    <p class="doc_red">Doc red</p>
                    <p class="agent_green">Agent green</p>
                    <p class="user_blue">User blue</p>
                    <p class="doc_red agent_green">Doc vs agent</p>
                    <p class="agent_green user_blue">Agent vs user</p>
                    <p class="user_blue doc_red">User vs doc</p>
                    <p class="doc_red agent_green_imp">Doc vs agent!</p>
                    <p class="agent_green_imp user_blue">Agent! vs user</p>
                    <p class="user_blue_imp doc_red">User! vs doc</p>
                    <p class="doc_red_imp agent_green_imp">Doc! vs agent!</p>
                    <p class="agent_green_imp user_blue_imp">Agent! vs user!</p>
                    <p class="user_blue_imp doc_red_imp">User! vs doc!</p>
                </body>""",
                """
                <R>Doc red</R>

                <G>Agent green</G>

                <B>User blue</B>

                <R>Doc vs agent</R>

                <B>Agent vs user</B>

                <R>User vs doc</R>

                <G>Doc vs agent!</G>

                <G>Agent! vs user</G>

                <B>User! vs doc</B>

                <G>Doc! vs agent!</G>

                <G>Agent! vs user!</G>

                <B>User! vs doc!</B>
                """, 80, conf -> call(() -> conf.addAgentCss("""
                                .agent_green { color: #0f0; }
                                .agent_green_imp { color: #0f0 !important; }
                                """)
                        .addCss("""
                                .user_blue { color: #00f; }
                                .user_blue_imp { color: #00f !important; }
                                """)));
    }

    @Test
    void preWrap() {
        testHtmlConf("""
                <p class="prewrap">Hi
                 a
                  b
                   x  longword
                c  d  e
                </p>""",
                """
                Hi
                 a
                  b
                   x
                longword
                c  d  e
                """, 10,
                conf -> call(() -> conf.addCss(".prewrap { white-space: pre-wrap; }")));
        testHtmlConf("<p class=\"prewrap\">Test wrapping of some normal text in pre-wrap mode</p>",
                "Test wrapping of\nsome normal text\nin pre-wrap mode\n", 17,
                conf -> call(() -> conf.addCss(".prewrap { white-space: pre-wrap; }")));
        testHtmlConf("<p class=\"prewrap\">This  para  has  double  spacing  which  should  "
                        + "survive  except  at  line  breaks</p>",
                "This  para  has  double  spacing\nwhich  should  survive  except\n"
                        + "at  line  breaks\n", 33,
                conf -> call(() -> conf.addCss(".prewrap { white-space: pre-wrap; }")));
        testHtmlConf("<p class=\"prewrap\">The last line shouldn't have a space at the start</p>",
                "The last line shouldn't\nhave a space at the\nstart\n", 23,
                conf -> call(() -> conf.addCss(".prewrap { white-space: pre-wrap; }")));
    }

    @Test
    void nthChild() {
        String items = """
                  <body><ul>
                      <li>One</li>
                      <li>Two</li>
                      <li>Three</li>
                      <li>Four</li>
                      <li>Five</li>
                  </ul>""";
        testHtmlColoured("<style>li:nth-child(even) { color: #f00; }</style>" + items,
                "* One\n* <R>Two</R>\n* Three\n* <R>Four</R>\n* Five\n", 20);
        testHtmlColoured("<style>li:nth-child(odd) { color: #f00; }</style>" + items,
                "* <R>One</R>\n* Two\n* <R>Three</R>\n* Four\n* <R>Five</R>\n", 20);
        testHtmlColoured("<style>li:nth-child(-n+3) { color: #f00; }</style>" + items,
                "* <R>One</R>\n* <R>Two</R>\n* <R>Three</R>\n* Four\n* Five\n", 20);
        testHtmlColoured("<style>li:nth-child(2) { color: #f00; }</style>" + items,
                "* One\n* <R>Two</R>\n* Three\n* Four\n* Five\n", 20);
        testHtmlColoured("""
                  <style>
                      li:nth-child(n+3):nth-child(-n+5) {
                          color: #f00;
                      }
                  </style>
                  <body><ul>
                      <li>One</li>
                      <li>Two</li>
                      <li>Three</li>
                      <li>Four</li>
                      <li>Five</li>
                      <li>Six</li>
                      <li>Seven</li>
                      <li>Eight</li>
                      <li>Nine</li>
                      <li>Ten</li>
                  </ul>""",
                "* One\n* Two\n* <R>Three</R>\n* <R>Four</R>\n* <R>Five</R>\n* Six\n* Seven\n"
                + "* Eight\n* Nine\n* Ten\n", 20);
    }

    @Test
    void beforeAndAfter() {
        testHtmlColoured("""
                <style>
                  span.bracketed::before {
                      content: "[";
                  }
                  span.bracketed::after {
                      content: "]";
                  }
                </style>
                <body>
                <p>Hello <span class="bracketed">world</span>!</p>
                </body>""", "Hello [world]!\n", 80);
    }

    @Test
    void nonBreakingSpaceFromStyle() {
        testHtmlCss("<p>Don't break a line between the words "
                        + "<span style=\"white-space: pre\">Foo and Bar</span></p>",
                "Don't break a line between the words\nFoo and Bar\n", 40);
    }

    @Test
    void issue297() {
        testHtmlCss("<html><head><style>@media all{p{color: #}}</style></head><body><p>x</p>"
                + "</body></html>", "x\n", 80);
    }

    @Test
    void parsedStyle() {
        String html = "<style>p { color: #fff; display: none }</style>";
        assertEquals("Author rules:\n  p {\n    color: #ffffff\n    display: none\n  }\n",
                call(() -> Html2Text.domToParsedStyle(Config.plain().parseHtml(bytes(html)))));
    }
}
