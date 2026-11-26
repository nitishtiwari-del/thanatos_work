// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.charset.StandardCharsets;
import java.util.List;

import org.html2text.config.Config;
import org.html2text.config.ImageRenderMode;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichAnnotation;
import org.html2text.render.RichDecorator;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;

/**
 * Shared helpers for the ports of the original crate's tests, following the
 * {@code test_html*} functions of {@code src/tests.rs}.
 */
public abstract class Html2TextTestBase {
    /** A configuration step, as the Rust tests' {@code Fn(Config) -> Config}. */
    @FunctionalInterface
    protected interface ConfFn<A> {
        Config<A> apply(Config<A> conf) throws Exception;
    }

    /** The input rendered by the table tests with several lines per cell. */
    static final byte[] MULTILINE_CELLS = bytes("""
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
            </table>""");

    /**
     * Run code which recurses deeply, as the original's tests of deeply
     * nested documents do: on a thread with a large stack, like the reference
     * command.
     */
    static void deeply(Runnable action) {
        Throwable[] failure = new Throwable[1];
        Thread worker = new Thread(null, () -> {
            try {
                action.run();
            } catch (Throwable t) {
                failure[0] = t;
            }
        }, "html2text-test", 512L << 20);
        worker.start();
        try {
            worker.join();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        if (failure[0] instanceof RuntimeException e) {
            throw e;
        }
        if (failure[0] instanceof Error e) {
            throw e;
        }
    }

    /** A byte array from unsigned values, as the Rust tests' arrays. */
    static byte[] bytesOf(int... values) {
        byte[] data = new byte[values.length];
        for (int i = 0; i < values.length; i++) {
            data[i] = (byte) values[i];
        }
        return data;
    }

    /** The UTF-8 bytes of the given HTML. */
    static byte[] bytes(String html) {
        return html.getBytes(StandardCharsets.UTF_8);
    }

    /** {@code from_read}: render and compare with the expected text. */
    static void testHtml(byte[] input, String expected, long width) throws Exception {
        assertEquals(expected, Html2Text.fromRead(input, width));
    }

    /** {@code test_html_conf}: render with a plain decorator configuration. */
    static void testHtmlConf(byte[] input, String expected, long width,
            ConfFn<Void> conf) throws Exception {
        assertEquals(expected, conf.apply(Config.plain()).stringFromRead(input, width));
    }

    /** {@code test_html_conf_dec}: render with the given decorator and configuration. */
    static <A> void testHtmlConfDec(TextDecorator<A> decorator, byte[] input, String expected,
            long width, ConfFn<A> conf) throws Exception {
        assertEquals(expected, conf.apply(Config.withDecorator(decorator))
                .stringFromRead(input, width));
    }

    /** {@code test_html_maxwrap}: render with a maximum wrap width. */
    static void testHtmlMaxwrap(byte[] input, String expected, long width,
            long wrapWidth) throws Exception {
        testHtmlConf(input, expected, width, conf -> conf.maxWrapWidth(wrapWidth));
    }

    /** {@code test_html_css}: render the document's own style sheet. */
    static void testHtmlCss(byte[] input, String expected, long width) throws Exception {
        assertEquals(expected, Config.plain().useDocCss().stringFromRead(input, width));
    }

    /** {@code test_html_style}: render with an extra style sheet. */
    static void testHtmlStyle(byte[] input, String style, String expected, long width)
            throws Exception {
        assertEquals(expected, Config.plain().addCss(style).stringFromRead(input, width));
    }

    /** {@code test_html_coloured}: render with colour annotations. */
    static void testHtmlColoured(byte[] input, String expected, long width) throws Exception {
        testHtmlColouredConf(input, expected, width, conf -> conf);
    }

    /** {@code test_html_coloured_conf}: coloured output with a configuration. */
    static void testHtmlColouredConf(byte[] input, String expected, long width,
            ConfFn<RichAnnotation> conf) throws Exception {
        assertEquals(expected, conf.apply(Config.rich()).useDocCss()
                .coloured(input, width, Html2TextTestBase::testColourMap));
    }

    /** {@code test_html_err}: the rendering fails with the given error. */
    static void testHtmlErr(byte[] input, Html2TextError.Kind expected, long width)
            throws Exception {
        testHtmlErrConf(input, expected, width, conf -> conf);
    }

    /** {@code test_html_err_conf}: the configured rendering fails. */
    static void testHtmlErrConf(byte[] input, Html2TextError.Kind expected, long width,
            ConfFn<Void> conf) {
        Html2TextError error = assertThrows(Html2TextError.class,
                () -> conf.apply(Config.plain()).stringFromRead(input, width));
        assertEquals(expected, error.kind);
    }

    /** {@code test_html_decorator}: render with the given decorator. */
    static <A> void testHtmlDecorator(byte[] input, String expected, long width,
            TextDecorator<A> decorator) throws Exception {
        assertEquals(expected, Html2Text.fromReadWithDecorator(input, width, decorator));
    }

    /** {@code test_colour_map}: tag a string with the colours of its annotations. */
    static String testColourMap(List<RichAnnotation> annotations, String s) {
        String open = "";
        String close = "";
        String bgOpen = "";
        String bgClose = "";
        for (RichAnnotation ann : annotations) {
            Colour colour = ann.colour();
            Colour bg = ann.bgColour();
            if (colour != null) {
                if (colour.r == 0xff && colour.g == 0 && colour.b == 0) {
                    open = "<R>";
                    close = "</R>";
                } else if (colour.r == 0xff && colour.g == 0xff && colour.b == 0xff) {
                    open = "<W>";
                    close = "</W>";
                } else if (colour.r == 0 && colour.g == 0xff && colour.b == 0) {
                    open = "<G>";
                    close = "</G>";
                } else if (colour.r == 0 && colour.g == 0 && colour.b == 0xff) {
                    open = "<B>";
                    close = "</B>";
                } else {
                    open = "<?>";
                    close = "</?>";
                }
            } else if (bg != null) {
                if (bg.r == 0xff && bg.g == 0 && bg.b == 0) {
                    bgOpen = "<r>";
                    bgClose = "</r>";
                } else if (bg.r == 0 && bg.g == 0xff && bg.b == 0) {
                    bgOpen = "<g>";
                    bgClose = "</g>";
                } else {
                    bgOpen = "<.>";
                    bgClose = "</.>";
                }
            }
        }
        return bgOpen + open + s + close + bgClose;
    }

    /** The plain decorator, matching the Rust tests' {@code PlainDecorator::new()}. */
    static PlainDecorator plainDecorator() {
        return new PlainDecorator();
    }

    /** The trivial decorator, matching {@code TrivialDecorator::new()}. */
    static TrivialDecorator trivialDecorator() {
        return new TrivialDecorator();
    }

    /** The rich decorator, matching {@code RichDecorator::new()}. */
    static RichDecorator richDecorator() {
        return new RichDecorator();
    }

    /** A line with the given text and annotation, as {@code TaggedLine::from_string}. */
    static <T> TaggedLine<T> taggedLine(String s, T tag) {
        return TaggedLine.fromString(s, tag);
    }

    /** An empty line, as {@code TaggedLine::new()}. */
    static <T> TaggedLine<T> emptyTaggedLine() {
        return new TaggedLine<>();
    }

    /** Assert that the rendering fails as too narrow. */
    static void assertTooNarrow(byte[] html, long width) {
        Html2TextError error = assertThrows(Html2TextError.class,
                () -> Config.plain().stringFromRead(html, width));
        assertEquals(Html2TextError.Kind.TOO_NARROW, error.kind);
    }

    /** Render and ignore the result, as the Rust tests' {@code let _ = ...}. */
    static void swallow(byte[] html, long width) {
        try {
            Config.plain().stringFromRead(html, width);
        } catch (Html2TextError expected) {
            // The Rust test drops the Result, so errors are fine here.
        }
    }

    /** Check that the given image render mode is one of the known ones. */
    static void assertImageRenderMode(ImageRenderMode mode) {
        assertTrue(mode != null);
    }
}
