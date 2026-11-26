// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.function.UnaryOperator;

import html2text.config.Config;
import html2text.render.Annotation;
import html2text.render.RichAnnotation;
import html2text.render.TaggedLine;
import html2text.render.TextDecorator;

/** Helpers shared by the rendering tests, as in the test module of the original. */
final class TestHelpers {

    private TestHelpers() {
    }

    /** Returns the UTF-8 bytes of a document, as the library reads documents as bytes. */
    static byte[] bytes(String html) {
        return html.getBytes(StandardCharsets.UTF_8);
    }

    static void testHtml(String input, String expected, long width) {
        assertEquals(expected, call(() -> Html2Text.fromRead(bytes(input), width)));
    }

    static void testHtmlConf(String input, String expected, long width,
            UnaryOperator<Config> configure) {
        assertEquals(expected, call(() ->
                configure.apply(Config.plain()).stringFromRead(bytes(input), width)));
    }

    static void testHtmlConfDec(TextDecorator decorator, String input, String expected,
            long width, UnaryOperator<Config> configure) {
        assertEquals(expected, call(() ->
                configure.apply(Config.withDecorator(decorator))
                        .stringFromRead(bytes(input), width)));
    }

    static void testHtmlMaxWrap(String input, String expected, long width, long wrapWidth) {
        testHtmlConf(input, expected, width, conf -> conf.maxWrapWidth(wrapWidth));
    }

    static void testHtmlDecorator(String input, String expected, long width,
            TextDecorator decorator) {
        assertEquals(expected, call(() ->
                Html2Text.fromReadWithDecorator(bytes(input), width, decorator)));
    }

    static void testHtmlCss(String input, String expected, long width) {
        assertEquals(expected, call(() ->
                Config.plain().useDocCss().stringFromRead(bytes(input), width)));
    }

    static void testHtmlStyle(String input, String style, String expected, long width) {
        assertEquals(expected, call(() ->
                Config.plain().addCss(style).stringFromRead(bytes(input), width)));
    }

    static void testHtmlColoured(String input, String expected, long width) {
        testHtmlColouredConf(input, expected, width, conf -> conf);
    }

    static void testHtmlColouredConf(String input, String expected, long width,
            UnaryOperator<Config> configure) {
        assertEquals(expected, call(() ->
                configure.apply(Config.rich().useDocCss())
                        .coloured(bytes(input), width, TestHelpers::testColourMap)));
    }

    static void testHtmlError(String input, Html2TextException.Kind expected, long width) {
        testHtmlErrorConf(input, expected, width, conf -> conf);
    }

    static void testHtmlErrorConf(String input, Html2TextException.Kind expected, long width,
            UnaryOperator<Config> configure) {
        Html2TextException thrown = assertThrows(Html2TextException.class, () ->
                configure.apply(Config.plain()).stringFromRead(bytes(input), width));
        assertEquals(expected, thrown.kind());
    }

    static List<TaggedLine<List<Annotation>>> lines(String input, long width) {
        return call(() -> Config.plain().linesFromRead(bytes(input), width));
    }

    static List<TaggedLine<List<Annotation>>> richLines(String input, long width) {
        return call(() -> Config.rich().linesFromRead(bytes(input), width));
    }

    /** The colour map of the tests: colours become tags around the text. */
    static String testColourMap(List<Annotation> annotations, String text) {
        String[] tags = {"", ""};
        String[] bgTags = {"", ""};
        for (Annotation annotation : annotations) {
            if (annotation instanceof RichAnnotation.Fg foreground) {
                Colour colour = foreground.colour();
                if (colour.equals(new Colour(0xFF, 0, 0))) {
                    tags = new String[] {"<R>", "</R>"};
                } else if (colour.equals(new Colour(0xFF, 0xFF, 0xFF))) {
                    tags = new String[] {"<W>", "</W>"};
                } else if (colour.equals(new Colour(0, 0xFF, 0))) {
                    tags = new String[] {"<G>", "</G>"};
                } else if (colour.equals(new Colour(0, 0, 0xFF))) {
                    tags = new String[] {"<B>", "</B>"};
                } else {
                    tags = new String[] {"<?>", "</?>"};
                }
            } else if (annotation instanceof RichAnnotation.Bg background) {
                Colour colour = background.colour();
                if (colour.equals(new Colour(0xFF, 0, 0))) {
                    bgTags = new String[] {"<r>", "</r>"};
                } else if (colour.equals(new Colour(0, 0xFF, 0))) {
                    bgTags = new String[] {"<g>", "</g>"};
                } else {
                    bgTags = new String[] {"<.>", "</.>"};
                }
            }
        }
        return bgTags[0] + tags[0] + text + tags[1] + bgTags[1];
    }

    /** Runs a call which can fail, turning a failure into a test error. */
    static <T> T call(Call<T> call) {
        try {
            return call.run();
        } catch (Html2TextException e) {
            throw new AssertionError("unexpected error: " + e.kind(), e);
        }
    }

    /** A call which can fail with the library's error. */
    @FunctionalInterface
    interface Call<T> {
        T run() throws Html2TextException;
    }
}
