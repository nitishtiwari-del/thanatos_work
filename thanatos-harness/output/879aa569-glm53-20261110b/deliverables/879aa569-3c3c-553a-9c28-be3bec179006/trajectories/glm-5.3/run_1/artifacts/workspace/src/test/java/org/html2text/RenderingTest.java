// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import org.html2text.config.ImageRenderMode;
import org.html2text.render.RichDecorator;
import org.html2text.render.TrivialDecorator;
import org.junit.jupiter.api.Test;

/**
 * Ports of the original crate's rendering tests ({@code src/tests.rs}): text
 * wrapping, lists, tables, links, preformatted text and annotations.
 */
class RenderingTest extends Html2TextTestBase {
    @Test
    void testTable() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┴─┴─\n", 12);
    }

    @Test
    void testTable2() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td>4</td>\n       <td>5</td>\n       <td>6</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┼─┼─\n4│5│6\n─┴─┴─\n", 12);
    }

    @Test
    void testThead() throws Exception {
        testHtml(bytes("\n   <table>\n     <thead>\n       <tr>\n         <th>Col1</th>\n         <th>Col2</th>\n         <th>Col3</th>\n       </tr>\n     </thead>\n     <tbody>\n       <tr>\n         <td>1</td>\n         <td>2</td>\n         <td>3</td>\n       </tr>\n     </tbody>\n   </table>\n"), "────┬────┬────\nCol1│Col2│Col3\n────┼────┼────\n1   │2   │3   \n────┴────┴────\n", 15);
    }

    @Test
    void testColspan() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td colspan=\"2\">12</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td>1</td>\n       <td colspan=\"2\">23</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┴─┼─\n12 │3\n─┬─┴─\n1│23 \n─┴───\n", 12);
    }

    @Test
    void testColspanZero() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td colspan=\"2\">12</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td>1</td>\n       <td colspan=\"0\">23</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┴─┼─\n12 │3\n─┬─┴─\n1│23 \n─┴───\n", 12);
    }

    @Test
    void testColspanLarge() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td colspan=\"2\">12</td>\n       <td>3</td>\n     </tr>\n     <tr>\n       <td>1</td>\n       <td colspan=\"99\">23</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┴─┼─\n12 │3\n─┬─┴──\n1│23  \n─┴────\n", 12);
    }

    @Test
    void testColspanLarger() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td colspan=\"50\">1</td>\n       <td colspan=\"50\">2</td>\n       <td colspan=\"50\">3</td>\n     </tr>\n     <tr>\n       <td colspan=\"100\">12</td>\n       <td colspan=\"50\">3</td>\n     </tr>\n     <tr>\n       <td colspan=\"50\">1</td>\n       <td colspan=\"100\">23</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┴─┼─\n12 │3\n─┬─┴─\n1│23 \n─┴───\n", 12);
    }

    @Test
    void testPara() throws Exception {
        testHtml(bytes("<p>Hello</p>"), "Hello\n", 10);
    }

    @Test
    void testPara2() throws Exception {
        testHtml(bytes("<p>Hello, world!</p>"), "Hello, world!\n", 20);
    }

    @Test
    void testBlockquote() throws Exception {
        testHtml(bytes("<p>Hello</p>\n    <blockquote>One, two, three</blockquote>\n    <p>foo</p>\n"), "Hello\n\n> One, two,\n> three\n\nfoo\n", 12);
    }

    @Test
    void testUl() throws Exception {
        testHtml(bytes("\n        <ul>\n          <li>Item one</li>\n          <li>Item two</li>\n          <li>Item three</li>\n        </ul>\n     "), "* Item one\n* Item two\n* Item\n  three\n", 10);
    }

    @Test
    void testOl1() throws Exception {
        testHtml(bytes("\n        <ol>\n          <li>Item one</li>\n          <li>Item two</li>\n          <li>Item three</li>\n        </ol>\n     "), "1. Item one\n2. Item two\n3. Item\n   three\n", 11);
    }

    @Test
    void testOl2() throws Exception {
        testHtml(bytes("\n        <ol>\n          <li>Item one</li>\n          <li>Item two</li>\n          <li>Item three</li>\n          <li>Item four</li>\n          <li>Item five</li>\n          <li>Item six</li>\n          <li>Item seven</li>\n          <li>Item eight</li>\n          <li>Item nine</li>\n          <li>Item ten</li>\n        </ol>\n     "), "1.  Item one\n2.  Item two\n3.  Item three\n4.  Item four\n5.  Item five\n6.  Item six\n7.  Item seven\n8.  Item eight\n9.  Item nine\n10. Item ten\n", 20);
    }

    @Test
    void testOlStart() throws Exception {
        testHtml(bytes("\n        <ol start=\"3\">\n          <li>Item three</li>\n          <li>Item four</li>\n        </ol>\n     "), "3. Item three\n4. Item four\n", 20);
    }

    @Test
    void testOlStart9() throws Exception {
        testHtml(bytes("\n        <ol start=\"9\">\n          <li>Item nine</li>\n          <li>Item ten</li>\n        </ol>\n     "), "9.  Item nine\n10. Item ten\n", 20);
    }

    @Test
    void testOlStartNeg() throws Exception {
        testHtml(bytes("\n        <ol start=\"-1\">\n          <li>Item minus one</li>\n          <li>Item zero</li>\n          <li>Item one</li>\n        </ol>\n     "), "-1. Item minus one\n0.  Item zero\n1.  Item one\n", 20);
    }

    @Test
    void testStripNl() throws Exception {
        testHtml(bytes("\n        <p>\n           One\n           Two\n           Three\n        </p>\n     "), "One Two Three\n", 40);
    }

    @Test
    void testStripNl2() throws Exception {
        testHtml(bytes("\n        <p>\n           One\n           <span>\n               Two\n           </span>\n           Three\n        </p>\n     "), "One Two Three\n", 40);
    }

    @Test
    void testStripNlTbl() throws Exception {
        testHtml(bytes("\n       <table>\n         <tr>\n            <td>\n               One\n               <span>\n                   Two\n               </span>\n               Three\n            </td>\n          </tr>\n        </table>\n     "), "──────────────\nOne Two Three \n──────────────\n", 20);
    }

    @Test
    void testUnknownElement() throws Exception {
        testHtml(bytes("\n       <foo>\n       <table>\n         <tr>\n            <td>\n               One\n               <span><yyy>\n                   Two\n               </yyy></span>\n               Three\n            </td>\n          </tr>\n        </table>\n        </foo>\n     "), "──────────────\nOne Two Three \n──────────────\n", 20);
    }

    @Test
    void testStripNlTblP() throws Exception {
        testHtml(bytes("\n       <table>\n         <tr>\n            <td><p>\n               One\n               <span>\n                   Two\n               </span>\n               Three\n            </p></td>\n          </tr>\n        </table>\n     "), "──────────────\nOne Two Three \n──────────────\n", 20);
    }

    @Test
    void testPre() throws Exception {
        testHtml(bytes("\n       <pre>foo\nbar\nwib   asdf;\n</pre>\n<p>Hello</p>\n     "), "foo\nbar\nwib   asdf;\n\nHello\n", 20);
    }

    @Test
    void testLink() throws Exception {
        testHtml(bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, [world][1]\n\n[1]: http://www.example.com/\n", 80);
    }

    @Test
    void testLink2() throws Exception {
        testHtml(bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a>!</p>"), "Hello, [world][1]!\n\n[1]: http://www.example.com/\n", 80);
    }

    @Test
    void testLink3() throws Exception {
        testHtml(bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">w</a>orld</p>"), "Hello, [w][1]orld\n\n[1]: http://www.example.com/\n", 80);
    }

    @Test
    void testLinkWrap() throws Exception {
        testHtml(bytes("\n       <a href=\"http://www.example.com/\">Hello</a>"), "[Hello][1]\n\n[1]: http:\n//www.exam\nple.com/\n", 10);
    }

    @Test
    void testLinksFootnotes() throws Exception {
        testHtml(bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, [world][1]\n\n[1]: http://www.example.com/\n", 80);
        testHtmlConf(bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, [world]\n", 80, conf -> conf.linkFootnotes(false));
    }

    @Test
    void testLinksFootnotesTrivial() throws Exception {
        testHtmlConfDec(new TrivialDecorator(), bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, world[1]\n\n[1]: http://www.example.com/\n", 80, conf -> conf.linkFootnotes(true));
        testHtmlConfDec(new TrivialDecorator(), bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, world\n", 80, conf -> conf);
    }

    @Test
    void testLinksFootnotesRich() throws Exception {
        testHtmlConfDec(new RichDecorator(), bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, world[1]\n\n[1]: http://www.example.com/\n", 80, conf -> conf.linkFootnotes(true));
        testHtmlConfDec(new RichDecorator(), bytes("\n       <p>Hello, <a href=\"http://www.example.com/\">world</a></p>"), "Hello, world\n", 80, conf -> conf);
    }

    @Test
    void testWrap() throws Exception {
        testHtml(bytes("<p>Hello, world.  Superlongwordreally</p>"), "Hello,\nworld.\nSuperlon\ngwordrea\nlly\n", 8);
    }

    @Test
    void testWrap2() throws Exception {
        testHtml(bytes("<p>Hello, world.  This is a long sentence with a\nfew words, which we want to be wrapped correctly.</p>"), "Hello, world. This\nis a long sentence\nwith a few words,\nwhich we want to be\nwrapped correctly.\n", 20);
    }

    @Test
    void testWrap3() throws Exception {
        testHtml(bytes("<p><a href=\"dest\">http://example.org/blah/</a> one two three"), "[http://example.org/blah/\n][1] one two three\n\n[1]: dest\n", 25);
    }

    @Test
    void testWrap4() throws Exception {
        testHtml(bytes("<table><tr><td colspan=\"2\"><p>Hello, this should be wrapped.</p></table>"), "──────────\nHello,    \nthis      \nshould be \nwrapped.  \n──────────\n", 10);
    }

    @Test
    void testWrapMax() throws Exception {
        testHtmlMaxwrap(bytes("\n        <p>This is a bit of text to wrap<p>\n        <ul>\n          <li>This is a bit of text to wrap too</li>\n          </li>\n        </ul>"), "This is a\nbit of\ntext to\nwrap\n\n* This is a\n  bit of\n  text to\n  wrap too\n", 20, 10);
    }

    @Test
    void testWrapMax2() throws Exception {
        testHtmlMaxwrap(bytes("\n        <p>plain para at the full screen width</p>\n        <ul>\n          <li>bullet point uses same width so its margin is 2 chars further right\n\n          <ul><li>nested bullets in turn move 2 chars right each time\n             <ul><li>result: you never get text squashed too narrow</li></ul>\n          </li></ul>\n        </li></ul>"), "plain para at the\nfull screen width\n* bullet point uses\n  same width so its\n  margin is 2 chars\n  further right\n  * nested bullets in\n    turn move 2 chars\n    right each time\n    * result: you never\n      get text squashed\n      too narrow\n", 80, 17);
    }

    @Test
    void testWrapNbspUnicode() throws Exception {
        testHtml(bytes("<p>Don't break a line between the words Foo and Bar</p>"), "Don't break a line between the words\nFoo and Bar\n", 40);
    }

    @Test
    void testWrapNbspEnt() throws Exception {
        testHtml(bytes("<p>Don't break a line between the words Foo&nbsp;and&nbsp;Bar</p>"), "Don't break a line between the words\nFoo and Bar\n", 40);
    }

    @Test
    void testDowrapUnicode() throws Exception {
        testHtml(bytes("<p>Do break a line somewhere in foo​bar​foo​bar​foo​bar​foo​bar​foo​bar​foo​bar</p>"), "Do break a line somewhere in foobarfoo\nbarfoobarfoobarfoobarfoobar\n", 40);
    }

    @Test
    void testDowrapWbr() throws Exception {
        testHtml(bytes("<p>Do break a line somewhere in foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar<wbr>foo<wbr>bar</p>"), "Do break a line somewhere in foobarfoo\nbarfoobarfoobarfoobarfoobar\n", 40);
    }

    @Test
    void testNestedUl() throws Exception {
        testHtml(bytes("\n    <ul>\n      <li>Item 1</li>\n      <li>Item 2\n      <ul>\n        <li>SubItem 2.1</li>\n        <li>SubItem 2.2\n          <ul>\n            <li>Sub Item 2.2.1</li>\n          </ul>\n        </li>\n      </ul>\n    </ul>"), "* Item 1\n* Item 2\n  * SubItem 2.1\n  * SubItem 2.2\n    * Sub Item 2.2.1\n", 80);
    }

    @Test
    void testNestedOl() throws Exception {
        testHtml(bytes("\n    <ol>\n      <li>Item 1</li>\n      <li>Item 2\n      <ol>\n        <li>SubItem 2.1</li>\n        <li>SubItem 2.2\n          <ol>\n            <li>Sub Item 2.2.1</li>\n          </ol>\n        </li>\n      </ol>\n    </ol>"), "1. Item 1\n2. Item 2\n   1. SubItem 2.1\n   2. SubItem 2.2\n      1. Sub Item 2.2.1\n", 80);
    }

    @Test
    void testWrapWordBoundaries() throws Exception {
        testHtml(bytes("Hello there boo"), "Hello there boo\n", 20);
        testHtml(bytes("Hello there boo"), "Hello there boo\n", 15);
        testHtml(bytes("Hello there boo"), "Hello there\nboo\n", 14);
        testHtml(bytes("Hello there boo"), "Hello there\nboo\n", 13);
        testHtml(bytes("Hello there boo"), "Hello there\nboo\n", 12);
        testHtml(bytes("Hello there boo"), "Hello there\nboo\n", 11);
        testHtml(bytes("Hello there boo"), "Hello\nthere boo\n", 10);
        testHtml(bytes("Hello there boo"), "Hello\nthere\nboo\n", 6);
        testHtml(bytes("Hello there boo"), "Hello\nthere\nboo\n", 5);
        testHtml(bytes("Hello there boo"), "Hell\no\nther\ne\nboo\n", 4);
        testHtml(bytes("Hello there boo"), "H\ne\nl\nl\no\nt\nh\ne\nr\ne\nb\no\no\n", 1);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello *there* boo\n", 20);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello *there*\nboo\n", 15);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello *there*\nboo\n", 14);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello *there*\nboo\n", 13);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello\n*there* boo\n", 12);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello\n*there* boo\n", 11);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello\n*there*\nboo\n", 10);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello\n*there\n* boo\n", 6);
        testHtml(bytes("Hello <em>there</em> boo"), "Hello\n*ther\ne*\nboo\n", 5);
        testHtml(bytes("Hello <em>there</em> boo"), "Hell\no\n*the\nre*\nboo\n", 4);
        testHtml(bytes("Hello <em>there</em> boo"), "H\ne\nl\nl\no\n*\nt\nh\ne\nr\ne\n*\nb\no\no\n", 1);
    }

    @Test
    void testDiv() throws Exception {
        testHtml(bytes("<p>Hello</p><div>Div</div>"), "Hello\n\nDiv\n", 20);
        testHtml(bytes("<p>Hello</p><div>Div</div><div>Div2</div>"), "Hello\n\nDiv\nDiv2\n", 20);
    }

    @Test
    void testImgAlt() throws Exception {
        testHtml(bytes("<p>Hello <img src='foo.jpg' alt='world'></p>"), "Hello [world]\n", 80);
    }

    @Test
    void testImgNoalt() throws Exception {
        testHtml(bytes("<p>Hello x<img src='foo.jpg'>y</p>"), "Hello xy\n", 80);
        testHtml(bytes("<p>Hello x<img src='foo.jpg' alt=''>y</p>"), "Hello xy\n", 80);
        testHtmlConf(bytes("<p>Hello x<img src='foo.jpg' alt=''>y</p>"), "Hello x[foo.jpg]y\n", 80, conf -> conf.emptyImgMode(ImageRenderMode.FILENAME));
        testHtmlConf(bytes("<p>Hello x<img src='http://www.example.com/path/foo.jpg' alt=''>y</p>"), "Hello x[foo.jpg]y\n", 80, conf -> conf.emptyImgMode(ImageRenderMode.FILENAME));
        testHtmlConf(bytes("<p>Hello x<img src='foo.jpg'>y</p>"), "Hello x[]y\n", 80, conf -> conf.emptyImgMode(ImageRenderMode.SHOW_ALWAYS));
        testHtmlConf(bytes("<p>Hello x<img src='foo.jpg'>y</p>"), "Hello x[XYZ]y\n", 80, conf -> conf.emptyImgMode(ImageRenderMode.replace("XYZ")));
    }

    @Test
    void testImgNosrc() throws Exception {
        testHtml(bytes("<p>Hello x<img alt='myalt'>y</p>"), "Hello xy\n", 80);
    }

    @Test
    void testSvg() throws Exception {
        testHtml(bytes("<p>Hello <svg><title>world</title></svg></p>"), "Hello [world]\n", 80);
        testHtml(bytes("<p>Hello<svg><style>blah</style></svg></p>"), "Hello\n", 80);
        testHtml(bytes("<p>Hello<svg></svg></p>"), "Hello\n", 80);
    }

    @Test
    void testNoscript() throws Exception {
        testHtml(bytes("<p>Hello</p>\n        <noscript><p><strong>There</strong></p></noscript>"), "Hello\n\n**There**\n", 80);
    }

    @Test
    void testBr() throws Exception {
        testHtml(bytes("<p>Hello<br/>World</p>"), "Hello\nWorld\n", 20);
    }

    @Test
    void testBr2() throws Exception {
        testHtml(bytes("<p>Hello<br/><br/>World</p>"), "Hello\n\nWorld\n", 20);
    }

    @Test
    void testBr3() throws Exception {
        testHtml(bytes("<p>Hello<br/> <br/>World</p>"), "Hello\n\nWorld\n", 20);
    }

    @Test
    void testSubblock() throws Exception {
        testHtml(bytes("<div>\n     <div>Here's a <a href=\"https://example.com/\">link</a>.</div>\n     <div><ul>\n     <li>Bullet</li>\n     <li>Bullet</li>\n     <li>Bullet</li>\n     </ul></div>\n     </div>"), "Here's a [link][1].\n* Bullet\n* Bullet\n* Bullet\n\n[1]: https://example.com/\n", 80);
    }

    @Test
    void testControlchar() throws Exception {
        testHtml(bytes("FooBar"), "FooBar\n", 80);
        testHtml(bytes("FooBar"), "FooB\nar\n", 4);
        testHtml(bytes("FooBar"), "FooB\nar\n", 4);
    }

    @Test
    void testNestedTable1() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>\n          <table><tr><td>1</td><td>2</td><td>3</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>4</td><td>5</td><td>6</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>7</td><td>8</td><td>9</td></tr></table>\n       </td>\n     </tr>\n     <tr>\n       <td>\n          <table><tr><td>1</td><td>2</td><td>3</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>4</td><td>5</td><td>6</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>7</td><td>8</td><td>9</td></tr></table>\n       </td>\n     </tr>\n     <tr>\n       <td>\n          <table><tr><td>1</td><td>2</td><td>3</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>4</td><td>5</td><td>6</td></tr></table>\n       </td>\n       <td>\n          <table><tr><td>7</td><td>8</td><td>9</td></tr></table>\n       </td>\n     </tr>\n   </table>\n"), "─┬─┬─┬─┬─┬─┬─┬─┬─\n1│2│3│4│5│6│7│8│9\n─┼─┼─┼─┼─┼─┼─┼─┼─\n1│2│3│4│5│6│7│8│9\n─┼─┼─┼─┼─┼─┼─┼─┼─\n1│2│3│4│5│6│7│8│9\n─┴─┴─┴─┴─┴─┴─┴─┴─\n", 21);
    }

    @Test
    void testNestedTable2() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>\n          <table>\n             <tr><td>1</td><td>a</td></tr>\n             <tr><td>2</td><td>b</td></tr>\n          </table>\n       </td>\n       <td><pre>one\ntwo\nthree\nfour\nfive\n</pre>\n       </td>\n     </tr>\n   </table>\n"), "─┬─┬───────\n1│a│one    \n─┼─│two    \n2│b│three  \n │ │four   \n │ │five   \n─┴─┴───────\n", 11);
    }

    @Test
    void testH1() throws Exception {
        testHtml(bytes("\n   <h1>Hi</h1>\n   <p>foo</p>\n"), "# Hi\n\nfoo\n", 21);
    }

    @Test
    void testH3() throws Exception {
        testHtml(bytes("\n   <h3>Hi</h3>\n   <p>foo</p>\n"), "### Hi\n\nfoo\n", 21);
    }

    @Test
    void testPre2() throws Exception {
        testHtml(bytes("<pre>Hello  sp\nworld</pre>"), "Hello  sp\nworld\n", 21);
    }

    @Test
    void testMultiPre() throws Exception {
        testHtml(bytes("<head><style><!--\npre\n\t{\n\tmargin:0cm;\n\tmargin-bottom:.0001pt;\n\t}\n--></style></head>\n<body>\n    <pre>&nbsp;</pre>\n    <pre>Senior Security Engineer</pre>\n    <pre>&nbsp;</pre>\n    <pre>Singapore Washington DC</pre>\n    <pre>&nbsp;</pre>\n    <pre>email: x.y@z.com</pre>\n    <pre>&nbsp;</pre>\n    <pre>mobile:33 999999</pre>\n    <pre>phone: 33 999999</pre>\n</body>\n"), " \n\nSenior Security Engineer\n\n \n\nSingapore Washington DC\n\n \n\nemail: x.y@z.com\n\n \n\nmobile:33 999999\n\nphone: 33 999999\n", 80);
    }

    @Test
    void testPreSpan() throws Exception {
        testHtml(bytes("\n<pre>Hello <span>$</span>sp\n<span>Hi</span> <span>$</span><span>foo</span>\n<span>Hi</span> <span>foo</span><span>, </span><span>bar</span>\n</pre>"), "Hello $sp\nHi $foo\nHi foo, bar\n", 21);
    }

    @Test
    void testPreTab() throws Exception {
        testHtml(bytes("<pre>\tworld</pre>"), "        world\n", 40);
        testHtml(bytes("<pre>H\tworld</pre>"), "H       world\n", 40);
        testHtml(bytes("<pre>He\tworld</pre>"), "He      world\n", 40);
        testHtml(bytes("<pre>Hel\tworld</pre>"), "Hel     world\n", 40);
        testHtml(bytes("<pre>Hell\tworld</pre>"), "Hell    world\n", 40);
        testHtml(bytes("<pre>Hello\tworld</pre>"), "Hello   world\n", 40);
        testHtml(bytes("<pre>Helloo\tworld</pre>"), "Helloo  world\n", 40);
        testHtml(bytes("<pre>Hellooo\tworld</pre>"), "Hellooo world\n", 40);
        testHtml(bytes("<pre>Helloooo\tworld</pre>"), "Helloooo        world\n", 40);
    }

    @Test
    void testPreTab2() throws Exception {
        testHtml(bytes("<pre>\tt0\nx\tt1\nxx\tt2\nxxx\tt3\nxxxx\tt4\nxxxxx\tt5\nxxxxxx\tt6\nxxxxxxx\tt7\nxxxxxxxx\tt8\nxxxxxxxxx\tt9</pre>"), "        t0\nx       t1\nxx      t2\nxxx     t3\nxxxx    t4\nxxxxx   t5\nxxxxxx  t6\nxxxxxxx t7\nxxxxxxxx        t8\nxxxxxxxxx       t9\n", 40);
    }

    @Test
    void testPreTab3() throws Exception {
        testHtml(bytes("<pre>\tt\nx\tt\nxx\tt\nxxx\tt\nxxxx\tt\nxxxxx\tt\nxxxxxx\tt\nxxxxxxx\tt\nxxxxxxxx\tt\nxxxxxxxxx\tt</pre>"), "        t\nx       t\nxx      t\nxxx     t\nxxxx    t\nxxxxx   t\nxxxxxx  t\nxxxxxxx t\nxxxxxxxx  \nt\nxxxxxxxxx \nt\n", 10);
        testHtml(bytes("<pre>\tt\nx\tt\nxx\tt\nxxx\tt\nxxxx\tt\nxxxxx\tt\nxxxxxx\tt\nxxxxxxx\tt\nxxxxxxxx\tt\nxxxxxxxxx\tt</pre>"), "        t\nx       t\nxx      t\nxxx     t\nxxxx    t\nxxxxx   t\nxxxxxx  t\nxxxxxxx t\nxxxxxxxx \nt\nxxxxxxxxx\n        t\n", 9);
        testHtml(bytes("<pre>\tt\nx\tt\nxx\tt\nxxx\tt\nxxxx\tt\nxxxxx\tt\nxxxxxx\tt\nxxxxxxx\tt\nxxxxxxxx\tt\nxxxxxxxxx\tt</pre>"), "        \nt\nx       \nt\nxx      \nt\nxxx     \nt\nxxxx    \nt\nxxxxx   \nt\nxxxxxx  \nt\nxxxxxxx \nt\nxxxxxxxx\n        \nt\nxxxxxxxx\nx       \nt\n", 8);
        testHtml(bytes("<pre>\tt\nx\tt\nxx\tt\nxxx\tt\nxxxx\tt\nxxxxx\tt\nxxxxxx\tt\nxxxxxxx\tt\nxxxxxxxx\tt\nxxxxxxxxx\tt</pre>"), "       \nt\nx      \nt\nxx     \nt\nxxx    \nt\nxxxx   \nt\nxxxxx  \nt\nxxxxxx \nt\nxxxxxxx\n       \nt\nxxxxxxx\nx      \nt\nxxxxxxx\nxx     \nt\n", 7);
    }

    @Test
    void testEmStrong() throws Exception {
        testHtml(bytes("\n   <p>Hi <em>em</em> <strong>strong</strong></p>\n"), "Hi *em* **strong**\n", 21);
    }

    @Test
    void testBTag() throws Exception {
        testHtml(bytes("\n   <p>Hi <b>bold</b></p>\n"), "Hi **bold**\n", 21);
    }

    @Test
    void testNbspIndent() throws Exception {
        testHtml(bytes("\n   <div>Top</div>\n   <div>&nbsp;Indented</div>\n   <div>&nbsp;&nbsp;Indented again</div>\n"), "Top\n Indented\n  Indented again\n", 21);
    }

    @Test
    void testTableNoId() throws Exception {
        String html = "<html><body><table>\n        <tr>\n            <td>hi, world</td>\n        </tr>\n    </table></body></html>";
        testHtml(bytes(html), "─────────\nhi, world\n─────────\n", 10);
    }

    @Test
    void testTableCellId() throws Exception {
        String html = "<html><body><table>\n        <tr>\n            <td id=\"bodyCell\">hi, world</td>\n        </tr>\n    </table></body></html>";
        testHtml(bytes(html), "─────────\nhi, world\n─────────\n", 10);
    }

    @Test
    void testTableRowId() throws Exception {
        String html = "<html><body><table>\n        <tr id=\"bodyrow\">\n            <td>hi, world</td>\n        </tr>\n    </table></body></html>";
        testHtml(bytes(html), "─────────\nhi, world\n─────────\n", 10);
    }

    @Test
    void testTableTableId() throws Exception {
        String html = "<html><body><table id=\"bodytable\">\n        <tr>\n            <td>hi, world</td>\n        </tr>\n    </table></body></html>";
        testHtml(bytes(html), "─────────\nhi, world\n─────────\n", 10);
    }

    @Test
    void testTableTbodyId() throws Exception {
        String html = "<html><body><table>\n      <tbody id=\"tb\">\n        <tr>\n            <td>hi, world</td>\n        </tr>\n      </tbody>\n    </table></body></html>";
        testHtml(bytes(html), "─────────\nhi, world\n─────────\n", 10);
    }

    @Test
    void testHeaderWidth() throws Exception {
        testHtmlErr(bytes("\n        <h2>\n            <table>\n                        <h3>Anything</h3>\n            </table>\n        </h2>\n"), Html2TextError.Kind.TOO_NARROW, 7);
        testHtmlErr(bytes("\n        <h2>\n            <table>\n                <h3>Anything</h3>\n            </table>\n        </h2>\n"), Html2TextError.Kind.TOO_NARROW, 5);
    }

    @Test
    void testTrivialDecorator() throws Exception {
        testHtmlDecorator(bytes("<div>\n     <div>Here's a <a href=\"https://example.com/\">link</a>.</div>\n     <div><ul>\n     <li>Bullet</li>\n     <li>Bullet</li>\n     <li>Bullet</li>\n     </ul></div>\n     </div>"), "Here's a link.\nBullet\nBullet\nBullet\n", 80, new TrivialDecorator());
    }

    @Test
    void testIssue16() throws Exception {
        testHtml(bytes("<ul><li><!----></li></ul>"), "", 10);
    }

    @Test
    void testPreBr() throws Exception {
        testHtml(bytes("<pre>Foo<br>Bar</pre>"), "Foo\nBar\n", 10);
    }

    @Test
    void testPreEmptyline() throws Exception {
        testHtml(bytes("<pre>X<span id=\"i\"> </span></pre>"), "X \n", 10);
    }

    @Test
    void testLinkIdLongline() throws Exception {
        testHtml(bytes("<a href=\"foo\" id=\"i\">quitelongline</a>"), "[quitelong\nline][1]\n\n[1]: foo\n", 10);
    }

    @Test
    void testDl() throws Exception {
        testHtml(bytes("<dl><dt>Foo</dt><dd>Definition of foo</dd></dl>"), "*Foo*\n  Definition of foo\n", 40);
    }

    @Test
    void testS() throws Exception {
        testHtml(bytes("Hi <s>you</s>thee!"), "Hi y̶o̶u̶thee!\n", 40);
    }

    @Test
    void testEmptyRows() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td>1</td>\n       <td>2</td>\n       <td>3</td>\n     </tr>\n     <tr><td></td><td></td><td></td></tr>\n     <tr>\n       <td>4</td>\n       <td>5</td>\n       <td>6</td>\n     </tr>\n   </table>\n"), "─┬─┬─\n1│2│3\n─┼─┼─\n4│5│6\n─┴─┴─\n", 12);
    }

    @Test
    void testEmptyCols() throws Exception {
        testHtml(bytes("\n   <table>\n     <tr>\n       <td></td>\n       <td>1</td>\n       <td></td>\n       <td>2</td>\n       <td></td>\n     </tr>\n     <tr>\n       <td></td>\n       <td>3</td>\n       <td></td>\n       <td>4</td>\n       <td></td>\n     </tr>\n     <tr>\n       <td></td>\n       <td>5</td>\n       <td></td>\n       <td>6</td>\n       <td></td>\n     </tr>\n   </table>\n"), "─┬─\n1│2\n─┼─\n3│4\n─┼─\n5│6\n─┴─\n", 12);
    }

    @Test
    void testEmptyTable() throws Exception {
        testHtml(bytes("\n   <table></table>\n"), "", 12);
    }

    @Test
    void testTableEmptySingleRow() throws Exception {
        testHtml(bytes("\n   <table><tr></tr></table>\n"), "", 12);
    }

    @Test
    void testTableEmptySingleRowEmptyCell() throws Exception {
        testHtml(bytes("\n   <table><tr><td></td></tr></table>\n"), "", 12);
    }

    @Test
    void testTableEmptySingleRowWsCell() throws Exception {
        testHtml(bytes("\n   <table><tr><td> </td></tr></table>\n"), "", 12);
        testHtml(bytes("\n   <table><tr><td>\n</td></tr></table>\n"), "", 12);
    }

    @Test
    void testRendererZeroWidth() throws Exception {
        testHtmlErr(bytes("<ul><li><table><tr><td>x</td></tr></table></li></ul>\n"), Html2TextError.Kind.TOO_NARROW, 2);
    }

    @Test
    void testUlTinyTable() throws Exception {
        testHtml(bytes("<ul><li><table><tr><td>x</td></tr></table></li></ul>\n"), "* ─\n  x\n  ─\n", 12);
    }

    @Test
    void testIssue54Oob() throws Exception {
        testHtml(bytes("\n<html>\n<body>\n    <table>\n        <tr>\n            <td>\n                <table>\n                    <tr>\n                        <td>&nbsp;</td>\n                        <td>\n                            <table>\n                                <tr>\n                                    <td>Blah blah blah\n                                    </td>\n                                </tr>\n                            </table>\n                        </td>\n                        <td>&nbsp;</td>\n                    </tr>\n                </table>\n            </td>\n        </tr>\n    </table>\n</body>\n"), "─┬──────┬─\n │Blah  │ \n │blah  │ \n │blah  │ \n─┴──────┴─\n", 10);
    }

    @Test
    void testTableVerticalRows() throws Exception {
        testHtml(bytes("\n<table>\n    <tr>\n        <td>wid</td>\n        <td>kin</td>\n        <td>der</td>\n    </tr>\n</table>\n"), "─────\nwid\n/////\nkin\n/////\nder\n─────\n", 5);
    }

    @Test
    void testTableWithoutBorders() throws Exception {
        String expected = "Aliquam erat volutpat. Nunc eleifend leo     Lorem ipsum dolor sit amet,       \nvitae magna. In id erat non orci commodo     consectetuer adipiscing elit.     \nlobortis.                                    Donec hendrerit tempor tellus.    \nAliquam erat volutpat.                                                         \n";
        testHtmlConfDec(new TrivialDecorator(), MULTILINE_CELLS, expected, 80, c -> c.noTableBorders());
    }

    @Test
    void testTableRawMode() throws Exception {
        String expected = "Aliquam erat volutpat. Nunc eleifend leo vitae magna. In id erat non orci\ncommodo lobortis.\nAliquam erat volutpat.\nLorem ipsum dolor sit amet, consectetuer adipiscing elit. Donec hendrerit tempor\ntellus.\n";
        testHtmlConfDec(new TrivialDecorator(), MULTILINE_CELLS, expected, 80, c -> c.rawMode(true));
    }

    @Test
    void testUnicode() throws Exception {
        testHtml(bytes("<table>\n      <td>နတမစ</td>\n      <td>နတမစ</td>\n      <td>aaa</td>\n</table>"), "────┬────┬───\nနတမစ│နတမစ│aaa\n────┴────┴───\n", 15);
    }

    @Test
    void testListInTable() throws Exception {
        testHtml(bytes("<table>\n<td><ol>\n<li>0</li>\n<li>1</li>\n<li>2</li>\n<li>3</li>\n<li>4</li>\n<li>5</li>\n<li>6</li>\n<li>7</li>\n<li>8</li>\n<li>9</li>\n<li>10</li>\n</ol></td>\n</table>"), "──────\n1.  0 \n2.  1 \n3.  2 \n4.  3 \n5.  4 \n6.  5 \n7.  6 \n8.  7 \n9.  8 \n10. 9 \n11. 10\n──────\n", 6);
    }

    @Test
    void testSuperscript() throws Exception {
        testHtml(bytes("Exponential x<sup>y</sup>"), "Exponential x^{y}\n", 80);
        testHtml(bytes("Exponential 2<sup>32</sup>"), "Exponential 2³²\n", 80);
    }

    @Test
    void testHeaderOverflow() throws Exception {
        String htmlHdr = "<blockquote><h3>Foo</h3></blockquote>";
        testHtml(bytes(htmlHdr), "> ### Foo\n", 20);
        testHtmlConf(bytes(htmlHdr), "> ### F\n> ### o\n> ### o\n", 7, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 6, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 7, c -> c.minWrapWidth(3));
        testHtmlConf(bytes(htmlHdr), "> ### F\n> ### o\n> ### o\n", 6, c -> c.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(bytes(htmlHdr), "> ### Foo\n", 7, c -> c.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void testBlockquoteOverflow() throws Exception {
        String htmlHdr = "<blockquote><blockquote>Foo</blockquote></blockquote>";
        testHtml(bytes(htmlHdr), "> > Foo\n", 20);
        testHtmlConf(bytes(htmlHdr), "> > F\n> > o\n> > o\n", 5, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 3, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 4, c -> c.minWrapWidth(3));
        testHtmlConf(bytes(htmlHdr), "> > F\n> > o\n> > o\n", 3, c -> c.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(bytes(htmlHdr), "> > Foo\n", 4, c -> c.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void testUlOverflow() throws Exception {
        String htmlHdr = "<ul><li><ul><li>Foo</li></ul></li></ul>";
        testHtml(bytes(htmlHdr), "* * Foo\n", 20);
        testHtmlConf(bytes(htmlHdr), "* * F\n    o\n    o\n", 5, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 3, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 4, c -> c.minWrapWidth(3));
        testHtmlConf(bytes(htmlHdr), "* * F\n    o\n    o\n", 3, c -> c.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(bytes(htmlHdr), "* * Foo\n", 4, c -> c.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void testOlOverflow() throws Exception {
        String htmlHdr = "<ol><li><ol><li>Foo</li></ol></li></ol>";
        testHtml(bytes(htmlHdr), "1. 1. Foo\n", 20);
        testHtmlConf(bytes(htmlHdr), "1. 1. F\n      o\n      o\n", 7, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 5, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 6, c -> c.minWrapWidth(3));
        testHtmlConf(bytes(htmlHdr), "1. 1. F\n      o\n      o\n", 5, c -> c.minWrapWidth(1).allowWidthOverflow());
        testHtmlConf(bytes(htmlHdr), "1. 1. Foo\n", 6, c -> c.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void testDdOverflow() throws Exception {
        String htmlHdr = "<blockquote><dl><dt>Foo</dt><dd>Hello</dd></dl></blockquote>";
        testHtml(bytes(htmlHdr), "> *Foo*\n>   Hello\n", 20);
        testHtmlConf(bytes(htmlHdr), "> *Fo\n> o*\n>   H\n>   e\n>   l\n>   l\n>   o\n", 5, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 3, c -> c.minWrapWidth(1));
        testHtmlErrConf(bytes(htmlHdr), Html2TextError.Kind.TOO_NARROW, 4, c -> c.minWrapWidth(3));
        testHtmlConf(bytes(htmlHdr), "> *Foo*\n>   Hel\n>   lo\n", 4, c -> c.minWrapWidth(3).allowWidthOverflow());
    }

    @Test
    void testOverflowWideChar() throws Exception {
        String html = "\ud83d\ude03";
        testHtmlErrConf(bytes(html), Html2TextError.Kind.TOO_NARROW, 1, c -> c.minWrapWidth(1));
        testHtmlConf(bytes(html), "\ud83d\ude03\n", 1, c -> c.minWrapWidth(1).allowWidthOverflow());
    }

    @Test
    void testEmptyTableInList() throws Exception {
        testHtml(bytes("\n<ul>\n  <table>\n    <tr></tr>\n  </table>\n</ul>"), "", 80);
    }

    @Test
    void testSillyColspan() throws Exception {
        testHtml(bytes("\n  <table>\n    <tr>\n      <td colspan=\"9007199254740991\">foo</td.\n    </tr>\n  </table>\n"), "───\nfoo\n───\n", 80);
    }

    @Test
    void testFenceTables() throws Exception {
        testHtmlConf(bytes("\n   <p>text</p>\n   <table>\n     <tr><th>1</th><th>2</th></tr>\n     <tr><td>3</td><td>4</td></tr>\n     <tr><td>5</td><td>6</td></tr>\n   </table>\n   <p>text</p>\n"), "text\n\n```\n─┬─\n1│2\n─┼─\n3│4\n─┼─\n5│6\n─┴─\n```\n\ntext\n", 12, c -> c.fenceTables());
    }

    @Test
    void testFenceTablesNested() throws Exception {
        testHtmlConf(bytes("\n   <p>text</p>\n   <table>\n     <tr><th>1</th><th>2</th></tr>\n     <tr>\n       <td>3</td>\n       <td>\n         <table>\n           <tr><td>4</td><td>5</td></tr>\n           <tr><td>6</td><td>7</td></tr>\n         </table>\n       </td>\n     </tr>\n   </table>\n   <p>text</p>\n"), "text\n\n```\n─┬─────\n1│2    \n─┼─┬───\n3│4│5  \n │─┼───\n │6│7  \n─┴─┴───\n```\n\ntext\n", 12, c -> c.fenceTables());
    }

    @Test
    void testRowspan1() throws Exception {
        testHtml(bytes("<table>\n    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>\n    <tr><td>X</td><td rowspan=2>Boo\n            Foo</td><td colspan=3>oh no</td></tr>\n    <tr><td>X123213</td><td rowspan=1 colspan=2>O</td><td rowspan=2>one two</td></tr>\n    <tr><td>Y</td><td colspan=3>Hmm oh</td></tr>\n</table>"), "────┬────┬──┬──┬────\nH0  │H1  │H2│H3│H4  \n────┼────┼──┴──┴────\nX   │Boo │oh no     \n────┤Foo ├─────┬────\nX123│    │O    │one \n213 │    │     │two \n────┼────┴─────┤    \nY   │Hmm oh    │    \n────┴──────────┴────\n", 20);
    }

    @Test
    void testRowspan2Emptyrow() throws Exception {
        testHtml(bytes("<table>\n    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>\n    <tr><td>X</td><td rowspan=3>Boo\n            Foo</td><td colspan=3>oh no</td></tr>\n    <tr><td>X123213</td><td rowspan=2 colspan=2>O</td><td rowspan=3>one two</td></tr>\n    <tr></tr>\n    <tr><td>Y</td><td colspan=3>Hmm oh</td></tr>\n</table>"), "────┬────┬──┬──┬────\nH0  │H1  │H2│H3│H4  \n────┼────┼──┴──┴────\nX   │Boo │oh no     \n────┤Foo ├─────┬────\nX123│    │O    │one \n213 │    │     │two \n────┤    │     │    \n────┼────┴─────┤    \nY   │Hmm oh    │    \n────┴──────────┴────\n", 20);
    }

    @Test
    void testRowspan3Shortrow() throws Exception {
        testHtml(bytes("<table>\n    <tr><th>H0</th><th>H1</th><th>H2</th><th>H3</th><th>H4</th></tr>\n    <tr><td>foo</td></tr>\n    <tr><td>X</td><td rowspan=2>B\n            F b b o t the</td><td colspan=3>oh no</td></tr>\n    <tr><td>Y</td><td rowspan=1 colspan=2>O</td><td rowspan=2>one two thr fou fiv</td></tr>\n    <tr><td>W</td><td colspan=2>Hmm oh</td></tr>\n</table>"), "───┬────┬──┬──┬─────\nH0 │H1  │H2│H3│H4   \n───┴────┴──┴──┴─────\nfoo\n───┬────┬───────────\nX  │B F │oh no      \n   │b b │           \n───┤o t ├─────┬─────\nY  │the │O    │one  \n   │    │     │two  \n───┼────┴──┬──┤thr  \nW  │Hmm oh │  │fou  \n   │       │  │fiv  \n───┴───────┴──┴─────\n", 20);
    }

    @Test
    void testRowspanUnderflow() throws Exception {
        testHtml(bytes("<table>\n  <tr>\n    <td></td>\n    <td rowspan=\"2\"></td>\n  </tr>\n  <tr>\n    <td></td>\n  </tr>\n</table>\n        "), "\n", 20);
    }

    @Test
    void testRowspanZero() throws Exception {
        testHtml(bytes("<table><tr><td rowspan=\"0\">x</td></tr></table>"), "─\nx\n─\n", 80);
    }

    @Test
    void testDispNone() throws Exception {
        testHtmlCss(bytes("\n          <style>\n              .hide { display: none; }\n          </style>\n        <p>Hello</p>\n        <p class=\"hide\">Ignore</p>\n        <p>There</p>"), "Hello\n\nThere\n", 20);
        testHtmlStyle(bytes("\n        <p>Hello</p>\n        <p class=\"hide\">Ignore</p>\n        <p>There</p>"), " .hide { display: none; }", "Hello\n\nThere\n", 20);
    }

    @Test
    void testSelectorElementname() throws Exception {
        testHtmlCss(bytes("\n          <style>\n              div { display: none; }\n          </style>\n        <p>Hello</p>\n        <div>Ignore</div>\n        <p>There</p>"), "Hello\n\nThere\n", 20);
    }

    @Test
    void testSelectorAoc() throws Exception {
        testHtmlCss(bytes("\n          <style>\n              .someclass > * > span > span {\n                  display: none;\n              }\n          </style>\n        <p>Hello</p>\n        <div class=\"someclass\">Ok\n        <p>\n         <span>Span1<span>Span2</span></span>\n        </p>\n        <div>\n         <span>Span1<span>Span2</span></span>\n        </div>\n        </div>\n        <p>There</p>"), "Hello\n\nOk\n\nSpan1\n\nSpan1\n\nThere\n", 20);
    }

    @Test
    void testColouredA() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n              }\n          </style>\n        <p>Test <a class=\"red\" href=\"foo\">red</a></p>\n        "), "Test <R>red</R>\n", 20);
    }

    @Test
    void testBgcoloured() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n                  background-color:#00FF00;\n              }\n          </style>\n        <p>Test <span class=\"red\">red</span></p>\n        "), "Test <g><R>red</R></g>\n", 20);
    }

    @Test
    void testBgcoloured2() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n                  background-color:#00FF00;\n              }\n          </style>\n        <p>Test <span class=\"red\">red</span> and <span style=\"color: #00ff00\">green</span></p>\n        "), "Test <g><R>red</R></g> and <G>green</G>\n", 20);
    }

    @Test
    void testBgcoloured3() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .but {\n                  background-color:#00FF00;\n              }\n          </style>\n        <p>Test <span class=\"but\">Two words</span> bg</p>\n        "), "Test <g>Two words</g> bg\n", 20);
    }

    @Test
    void testColouredElement() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n              }\n          </style>\n        <p>Test <blah class=\"red\" href=\"foo\">red</blah></p>\n        "), "Test <R>red</R>\n", 20);
    }

    @Test
    void testColorAttr() throws Exception {
        testHtmlColoured(bytes("\n        <p>Test <font color=\"red\">red</font></p>\n        "), "Test <R>red</R>\n", 20);
    }

    @Test
    void testCssLists() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n              }\n          </style>\n        <ul>\n          <li class=\"red\">Line one</li>\n          <li>Line <span class=\"red\">two</span></li>\n        </ul>\n        "), "* <R>Line one</R>\n* Line <R>two</R>\n", 20);
        testHtmlColoured(bytes("\n          <style>\n              .red {\n                  color:#FF0000;\n              }\n          </style>\n        <ol>\n          <li class=\"red\">Line one</li>\n          <li>Line <span class=\"red\">two</span></li>\n        </ul>\n        "), "1. <R>Line one</R>\n2. Line <R>two</R>\n", 20);
    }

    @Test
    void testWrapWordBoundaries1() throws Exception {
        String html = "<head><style>em { color: white; }</style></head>\n            <body>\n                Hello *<em>there</em>* boo";
        testHtmlColoured(bytes(html), "Hello *<W>there</W>* boo\n", 20);
        testHtmlColoured(bytes(html), "Hello *<W>there</W>*\nboo\n", 15);
        testHtmlColoured(bytes(html), "Hello *<W>there</W>*\nboo\n", 14);
        testHtmlColoured(bytes(html), "Hello *<W>there</W>*\nboo\n", 13);
        testHtmlColoured(bytes(html), "Hello\n*<W>there</W>* boo\n", 12);
        testHtmlColoured(bytes(html), "Hello\n*<W>there</W>* boo\n", 11);
        testHtmlColoured(bytes(html), "Hello\n*<W>there</W>*\nboo\n", 10);
        testHtmlColoured(bytes(html), "Hello\n*<W>there</W>*\nboo\n", 7);
        testHtmlColoured(bytes(html), "Hello\n*<W>there</W>\n* boo\n", 6);
        testHtmlColoured(bytes(html), "Hello\n*<W>ther</W>\n<W>e</W>*\nboo\n", 5);
        testHtmlColoured(bytes(html), "Hell\no\n*<W>the</W>\n<W>re</W>*\nboo\n", 4);
        testHtmlColoured(bytes(html), "H\ne\nl\nl\no\n*\n<W>t</W>\n<W>h</W>\n<W>e</W>\n<W>r</W>\n<W>e</W>\n*\nb\no\no\n", 1);
    }

    @Test
    void testMaxHeight0() throws Exception {
        testHtmlCss(bytes("\n        <div style=\"max-height: 0; overflow-y: hidden\">This should be hidden</div>\n        <p>Hello</p>"), "Hello\n", 20);
    }

    @Test
    void testHeight0() throws Exception {
        testHtmlCss(bytes("\n        <div style=\"height: 0; overflow: hidden\">This should be hidden</div>\n        <p>Hello</p>"), "Hello\n", 20);
    }

    @Test
    void testSelectorHash() throws Exception {
        testHtmlColoured(bytes("<head><style>\n        #foo {\n            color: #f00;\n        }\n        p#bar {\n            color: #0f0;\n        }\n        div#baz {\n            color: #00f;\n        }\n        *#qux {\n            color: #fff;\n        }\n        </style></head><body>\n\n        <p id=\"foo\">Foo</p>\n        <p id=\"bar\">Bar</p>\n        <p id=\"baz\">Baz</p>\n        <p id=\"qux\">Qux</p>\n        "), "<R>Foo</R>\n\n<G>Bar</G>\n\nBaz\n\n<W>Qux</W>\n", 20);
    }

    @Test
    void testSelectorChildDesc() throws Exception {
        testHtmlColoured(bytes("<head><style>\n        p.d span { /* descendent */\n            color: #f00;\n        }\n        p.c > span { /* child */\n            color: #0f0;\n        }\n        </style></head><body>\n\n        <p class=\"d\">X<span>C</span><dummy><span>D</span></dummy>Y</p>\n        <p class=\"c\"><span>C</span><dummy><span>D</span></dummy></p>\n        "), "X<R>CD</R>Y\n\n<G>C</G>D\n", 20);
    }

    @Test
    void testColourRow() throws Exception {
        testHtmlColoured(bytes("<head><style>\n        tr.r {\n            color: #f00;\n        }\n        </style></head><body>\n        <table>\n         <tr>\n           <td>Row</td><td>One</td>\n         </tr>\n         <tr class=\"r\">\n           <td>Row</td><td>Two</td>\n         </tr>\n         <tr>\n           <td>Row</td><td>Three</td>\n         </tr>\n        </table>\n        "), "───┬─────\nRow│One  \n───┼─────\n<R>Row│Two  </R>\n<R>───┼─────</R>\nRow│Three\n───┴─────\n", 20);
    }

    @Test
    void testCssLevels() throws Exception {
        testHtmlColouredConf(bytes("\n        <head><style>\n            .doc_red { color: #f00; }\n            .doc_red_imp { color: #f00 !important; }\n        </style></head>\n        <body>\n            <p class=\"doc_red\">Doc red</p>\n            <p class=\"agent_green\">Agent green</p>\n            <p class=\"user_blue\">User blue</p>\n            <p class=\"doc_red agent_green\">Doc vs agent</p>\n            <p class=\"agent_green user_blue\">Agent vs user</p>\n            <p class=\"user_blue doc_red\">User vs doc</p>\n            <p class=\"doc_red agent_green_imp\">Doc vs agent!</p>\n            <p class=\"agent_green_imp user_blue\">Agent! vs user</p>\n            <p class=\"user_blue_imp doc_red\">User! vs doc</p>\n            <p class=\"doc_red_imp agent_green_imp\">Doc! vs agent!</p>\n            <p class=\"agent_green_imp user_blue_imp\">Agent! vs user!</p>\n            <p class=\"user_blue_imp doc_red_imp\">User! vs doc!</p>\n        </body>"), "<R>Doc red</R>\n\n<G>Agent green</G>\n\n<B>User blue</B>\n\n<R>Doc vs agent</R>\n\n<B>Agent vs user</B>\n\n<R>User vs doc</R>\n\n<G>Doc vs agent!</G>\n\n<G>Agent! vs user</G>\n\n<B>User! vs doc</B>\n\n<G>Doc! vs agent!</G>\n\n<G>Agent! vs user!</G>\n\n<B>User! vs doc!</B>\n", 80, conf -> conf.addAgentCss("\n                .agent_green { color: #0f0; }\n                .agent_green_imp { color: #0f0 !important; }\n                ").addCss("\n                .user_blue { color: #00f; }\n                .user_blue_imp { color: #00f !important; }\n                "));
    }

    @Test
    void testPreWrap() throws Exception {
        testHtmlConf(bytes("<p class=\"prewrap\">Hi\n a\n  b\n   x  longword\nc  d  e\n</p>"), "Hi\n a\n  b\n   x\nlongword\nc  d  e\n", 10, conf -> conf.addCss(".prewrap { white-space: pre-wrap; }"));
        testHtmlConf(bytes("<p class=\"prewrap\">Test wrapping of some normal text in pre-wrap mode</p>"), "Test wrapping of\nsome normal text\nin pre-wrap mode\n", 17, conf -> conf.addCss(".prewrap { white-space: pre-wrap; }"));
        testHtmlConf(bytes("<p class=\"prewrap\">This  para  has  double  spacing  which  should  survive  except  at  line  breaks</p>"), "This  para  has  double  spacing\nwhich  should  survive  except\nat  line  breaks\n", 33, conf -> conf.addCss(".prewrap { white-space: pre-wrap; }"));
        testHtmlConf(bytes("<p class=\"prewrap\">The last line shouldn't have a space at the start</p>"), "The last line shouldn't\nhave a space at the\nstart\n", 23, conf -> conf.addCss(".prewrap { white-space: pre-wrap; }"));
    }

    @Test
    void testNthChild() throws Exception {
        testHtmlColoured(bytes("\n          <style>\n              li:nth-child(even) {\n                  color: #f00;\n              }\n          </style>\n          <body><ul>\n              <li>One</li>\n              <li>Two</li>\n              <li>Three</li>\n              <li>Four</li>\n              <li>Five</li>\n          </ul>"), "* One\n* <R>Two</R>\n* Three\n* <R>Four</R>\n* Five\n", 20);
        testHtmlColoured(bytes("\n          <style>\n              li:nth-child(odd) {\n                  color: #f00;\n              }\n          </style>\n          <body><ul>\n              <li>One</li>\n              <li>Two</li>\n              <li>Three</li>\n              <li>Four</li>\n              <li>Five</li>\n          </ul>"), "* <R>One</R>\n* Two\n* <R>Three</R>\n* Four\n* <R>Five</R>\n", 20);
        testHtmlColoured(bytes("\n          <style>\n              li:nth-child(-n+3) {\n                  color: #f00;\n              }\n          </style>\n          <body><ul>\n              <li>One</li>\n              <li>Two</li>\n              <li>Three</li>\n              <li>Four</li>\n              <li>Five</li>\n          </ul>"), "* <R>One</R>\n* <R>Two</R>\n* <R>Three</R>\n* Four\n* Five\n", 20);
        testHtmlColoured(bytes("\n          <style>\n              li:nth-child(2) {\n                  color: #f00;\n              }\n          </style>\n          <body><ul>\n              <li>One</li>\n              <li>Two</li>\n              <li>Three</li>\n              <li>Four</li>\n              <li>Five</li>\n          </ul>"), "* One\n* <R>Two</R>\n* Three\n* Four\n* Five\n", 20);
        testHtmlColoured(bytes("\n          <style>\n              li:nth-child(n+3):nth-child(-n+5) {\n                  color: #f00;\n              }\n          </style>\n          <body><ul>\n              <li>One</li>\n              <li>Two</li>\n              <li>Three</li>\n              <li>Four</li>\n              <li>Five</li>\n              <li>Six</li>\n              <li>Seven</li>\n              <li>Eight</li>\n              <li>Nine</li>\n              <li>Ten</li>\n          </ul>"), "* One\n* Two\n* <R>Three</R>\n* <R>Four</R>\n* <R>Five</R>\n* Six\n* Seven\n* Eight\n* Nine\n* Ten\n", 20);
    }

    @Test
    void testBeforeAfter() throws Exception {
        testHtmlColoured(bytes("\n        <style>\n          span.bracketed::before {\n              content: \"[\";\n          }\n          span.bracketed::after {\n              content: \"]\";\n          }\n        </style>\n        <body>\n        <p>Hello <span class=\"bracketed\">world</span>!</p>\n        </body>"), "Hello [world]!\n", 80);
    }

    @Test
    void testWrapNbspStyle() throws Exception {
        testHtmlCss(bytes("<p>Don't break a line between the words <span style=\"white-space: pre\">Foo and Bar</span></p>"), "Don't break a line between the words\nFoo and Bar\n", 40);
    }

    @Test
    void testIssue297() throws Exception {
        String html = "<html><head><style>@media all{p{color: #}}</style></head><body><p>x</p></body></html>";
        testHtmlCss(bytes(html), "x\n", 80);
    }

    @Test
    void testIssue252() throws Exception {
        testHtml(bytes("<table><td rowspan=8><tr><tr>"), "\n\n\n", 10);
    }

}
