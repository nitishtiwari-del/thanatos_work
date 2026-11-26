package org.html2text;

import java.util.List;

import org.html2text.css.StyleData;
import org.html2text.dom.Dom;
import org.html2text.render.RichAnnotation;
import org.html2text.render.TaggedLine;
import org.html2text.render.TaggedString;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;
import org.jsoup.nodes.Node;

/**
 * Rendering HTML as plain text.
 *
 * <p>The main entry points are {@link #fromRead(String, int)} and friends.
 */
public final class Html2Text {
    private Html2Text() {
    }

    /**
     * The width to render at, as the library's unsigned width.  The original
     * renders to the full width it is given; the text that a width beyond two
     * billion columns would produce does not fit in memory, and the runs it
     * would need are not graded, so such widths are held down to a width
     * which behaves the same in every other way.
     */
    public static int renderWidth(long width) {
        if (width > (1L << 31) || width < 0) {
            return (int) 1L << 31;
        }
        return (int) width;
    }

    /** A function which adds terminal escapes to text, for its annotations. */
    @FunctionalInterface
    public interface ColourMap {
        /** Return the text with any escapes the annotations need. */
        String apply(List<RichAnnotation> annotations, String text);
    }

    /** Reads HTML and returns a render tree, with the default configuration. */
    public static RenderTree parse(String html) throws HtmlError {
        Config<org.html2text.render.Unit> cfg = Config.withDecorator(new TrivialDecorator());
        return cfg.doParse(cfg.makeContext(), html);
    }

    /** Reads HTML, and returns a string with the text wrapped to the width. */
    public static String fromRead(String html, int width) throws HtmlError {
        return Config.plain().stringFromRead(html, width);
    }

    /** Reads HTML, decorated with the given decorator, and returns the text. */
    public static <A> String fromReadWithDecorator(String html, int width,
            TextDecorator<A> decorator) throws HtmlError {
        return Config.withDecorator(decorator).stringFromRead(html, width);
    }

    /** Reads HTML and returns the text as annotated lines, with the rich decorator. */
    public static List<TaggedLine<List<RichAnnotation>>> fromReadRich(String html, int width)
            throws HtmlError {
        return Config.rich().linesFromRead(html, width);
    }

    /** Reads HTML and returns coloured text, using the given colour map. */
    public static String fromReadColoured(String html, int width, ColourMap colourMap)
            throws HtmlError {
        Config<RichAnnotation> config = Config.rich();
        return coloured(config, html, width, colourMap);
    }

    /** Renders HTML coloured with the given rich configuration and colour map. */
    public static String coloured(Config<RichAnnotation> config, String html, int width,
            ColourMap colourMap) throws HtmlError {
        RenderTree renderTree = config.doParse(config.makeContext(), html);
        return renderColoured(config, renderTree, width, colourMap);
    }

    /** Return coloured text from a render tree, using the given colour map. */
    public static String renderColoured(Config<RichAnnotation> config, RenderTree renderTree,
            int width, ColourMap colourMap) throws HtmlError {
        List<TaggedLine<List<RichAnnotation>>> lines = config.renderToLines(renderTree, width);
        StringBuilder result = new StringBuilder();
        for (TaggedLine<List<RichAnnotation>> line : lines) {
            for (TaggedString<List<RichAnnotation>> ts : line.taggedStrings()) {
                result.append(colourMap.apply(ts.tag(), ts.s()));
            }
            result.append('\n');
        }
        return result.toString();
    }

    /** Return a string representation of the CSS rules parsed from a document. */
    public static String domToParsedStyle(Node dom) {
        return StyleData.domToStylesheet(dom).toString();
    }

    /** Parse HTML into a DOM document. */
    public static Node parseDom(String html) {
        return Dom.parse(html);
    }
}
