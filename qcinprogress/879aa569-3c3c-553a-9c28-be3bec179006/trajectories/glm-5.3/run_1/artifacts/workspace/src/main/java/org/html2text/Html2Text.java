// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.List;
import java.util.function.BiFunction;

import org.html2text.config.Config;
import org.html2text.css.StyleData;
import org.html2text.dom.DomNode;
import org.html2text.dom.DomParser;
import org.html2text.render.RichAnnotation;
import org.html2text.render.RichDecorator;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;

/** The top level HTML to text API, matching the original crate's functions. */
public final class Html2Text {
    private Html2Text() {
    }

    /** Read and parse HTML and prepare a render tree. */
    public static RenderTree parse(byte[] input) throws Html2TextError {
        Config<Void> cfg = Config.withDecorator(new TrivialDecorator());
        return cfg.doParse(cfg.makeContext(), input);
    }

    /** Read HTML, decorate it using the decorator, and return the wrapped text. */
    public static <A> String fromReadWithDecorator(byte[] input, long width,
            TextDecorator<A> decorator) throws Html2TextError {
        return Config.withDecorator(decorator).stringFromRead(input, width);
    }

    /** Read HTML and return the text wrapped to width columns. */
    public static String fromRead(byte[] input, long width) throws Html2TextError {
        return Config.plain().stringFromRead(input, width);
    }

    /** Read HTML and return the wrapped lines with their annotations. */
    public static List<TaggedLine<List<RichAnnotation>>> fromReadRich(byte[] input, long width)
            throws Html2TextError {
        return Config.rich().linesFromRead(input, width);
    }

    /** Read HTML and return coloured text, using the given colour map. */
    public static String fromReadColoured(byte[] input, long width,
            BiFunction<List<RichAnnotation>, String, String> colourMap)
            throws Html2TextError {
        Config<RichAnnotation> config = Config.rich();
        HtmlContext context = config.makeContext();
        RenderTree tree = config.doParse(context, input);
        return renderColoured(tree, width, context, colourMap);
    }

    /** Render a tree as coloured text with a rich decorator's context. */
    public static String renderColoured(RenderTree renderTree, long width,
            HtmlContext context,
            BiFunction<List<RichAnnotation>, String, String> colourMap)
            throws Html2TextError {
        List<TaggedLine<List<RichAnnotation>>> lines = renderTree
                .renderWithContext(context, width, new RichDecorator())
                .intoLines();
        StringBuilder result = new StringBuilder();
        for (TaggedLine<List<RichAnnotation>> line : lines) {
            for (TaggedLine.TaggedString<List<RichAnnotation>> ts : line.taggedStrings()) {
                result.append(colourMap.apply(ts.tag, ts.s));
            }
            result.append('\n');
        }
        return result.toString();
    }

    /** The CSS rules parsed from a document, as the original returns. */
    public static String domToParsedStyle(DomNode document) {
        return StyleData.domToStylesheet(document).toString();
    }

    /** Parse a document; the entry point matching the original's parse_html. */
    public static DomNode parseHtml(byte[] input) {
        return DomParser.parse(input);
    }
}
