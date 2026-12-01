// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import java.util.List;

import html2text.config.Config;
import html2text.css.DomExtract;
import html2text.dom.DomNode;
import html2text.render.Annotation;
import html2text.render.ColourMap;
import html2text.render.TaggedLine;
import html2text.render.TextDecorator;
import html2text.render.TrivialDecorator;

/**
 * Convert HTML to text formats.
 *
 * <p>This library renders HTML into a text format, wrapped to a specified width.  This can
 * either be plain text or text with extra annotations to show, for example, in a terminal which
 * supports colours.
 *
 * <p>For example:
 *
 * <pre>{@code
 * String html = """
 *        <ul>
 *          <li>Item one</li>
 *          <li>Item two</li>
 *          <li>Item three</li>
 *        </ul>""";
 * String text = Html2Text.fromRead(html.getBytes(StandardCharsets.UTF_8), 20);
 * // * Item one
 * // * Item two
 * // * Item three
 * }</pre>
 *
 * <p>For more control over the rendering, use {@link Config}.
 */
public final class Html2Text {

    private Html2Text() {
    }

    /**
     * Reads HTML and returns the text wrapped to the given width.
     *
     * @param input the document
     * @param width the width to render to
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public static String fromRead(byte[] input, long width) throws Html2TextException {
        return Config.plain().stringFromRead(input, width);
    }

    /**
     * Reads HTML, decorates it with the given decorator and returns the text wrapped to the
     * given width.
     *
     * @param input the document
     * @param width the width to render to
     * @param decorator the decorator to use
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public static String fromReadWithDecorator(byte[] input, long width, TextDecorator decorator)
            throws Html2TextException {
        return Config.withDecorator(decorator).stringFromRead(input, width);
    }

    /**
     * Reads HTML and returns lines of annotated text wrapped to the given width.
     *
     * <p>The outer annotation comes first in the list of annotations of each span.
     *
     * @param input the document
     * @param width the width to render to
     * @return the rendered lines
     * @throws Html2TextException if the document cannot be rendered
     */
    public static List<TaggedLine<List<Annotation>>> fromReadRich(byte[] input, long width)
            throws Html2TextException {
        return Config.rich().linesFromRead(input, width);
    }

    /**
     * Reads HTML and returns coloured text.
     *
     * <p>The colour map is given the annotations of each span of text and returns the text with
     * whatever terminal escapes indicate those annotations.
     *
     * @param input the document
     * @param width the width to render to
     * @param colourMap how to turn annotations into escape sequences
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public static String fromReadColoured(byte[] input, long width, ColourMap colourMap)
            throws Html2TextException {
        return Config.rich().coloured(input, width, colourMap);
    }

    /**
     * Reads and parses HTML and prepares a render tree.
     *
     * @param input the document
     * @return the render tree
     * @throws Html2TextException if the document cannot be processed
     */
    public static RenderTree parse(byte[] input) throws Html2TextException {
        return Config.withDecorator(new TrivialDecorator()).parse(input);
    }

    /**
     * Returns a string representation of the CSS rules parsed from a document.
     *
     * @param document the parsed document
     * @return the parsed style data
     * @throws Html2TextException if the style data cannot be built
     */
    public static String domToParsedStyle(DomNode document) throws Html2TextException {
        return DomExtract.domToStylesheet(document).toString();
    }
}
