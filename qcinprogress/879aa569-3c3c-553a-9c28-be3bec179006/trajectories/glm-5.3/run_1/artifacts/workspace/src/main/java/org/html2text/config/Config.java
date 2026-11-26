// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.config;

import org.html2text.Html2TextError;
import org.html2text.HtmlContext;
import org.html2text.RenderNode;
import org.html2text.RenderTree;
import org.html2text.RenderTreeBuilder;
import org.html2text.css.Importance;
import org.html2text.css.PseudoContent;
import org.html2text.css.PseudoElement;
import org.html2text.css.Ruleset;
import org.html2text.css.Selector;
import org.html2text.css.SelectorComponent;
import org.html2text.css.StyleData;
import org.html2text.css.StyleDecl;
import org.html2text.dom.DomNode;
import org.html2text.dom.DomParser;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichDecorator;
import org.html2text.render.SubRenderer;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;

import java.util.List;

/** Configure the HTML to text translation. */
public final class Config<A> {
    private final TextDecorator<A> decorator;
    private Long maxWrapWidth;
    private final StyleData style = new StyleData();
    private boolean useDocCss;
    private boolean padBlockWidth;
    private boolean allowWidthOverflow;
    private long minWrapWidth;
    private boolean raw;
    private boolean drawBorders;
    private boolean fenceTables;
    private boolean wrapLinks;
    private boolean includeLinkFootnotes;
    private boolean useUnicodeStrikeout;
    private ImageRenderMode imageMode;

    private Config(TextDecorator<A> decorator) {
        this.decorator = decorator;
        minWrapWidth = org.html2text.HtmlContext.MIN_WIDTH;
        drawBorders = true;
        wrapLinks = true;
        useUnicodeStrikeout = true;
        imageMode = ImageRenderMode.IGNORE_EMPTY;
    }

    /** A Config with a custom decorator. */
    public static <A> Config<A> withDecorator(TextDecorator<A> decorator) {
        return new Config<>(decorator);
    }

    /** A Config with a RichDecorator. */
    public static Config<org.html2text.render.RichAnnotation> rich() {
        return withDecorator(new RichDecorator());
    }

    /** A Config with a PlainDecorator, decorated and with link footnotes. */
    public static Config<Void> plain() {
        return withDecorator(new PlainDecorator()).doDecorate().linkFootnotes(true);
    }

    /** A Config with a PlainDecorator and no decoration. */
    public static Config<Void> plainNoDecorate() {
        return withDecorator(new PlainDecorator());
    }

    /** Make the HtmlContext from this config. */
    public HtmlContext makeContext() {
        HtmlContext context = new HtmlContext();
        context.styleData = style.copy();
        context.useDocCss = useDocCss;
        context.maxWrapWidth = maxWrapWidth;
        context.padBlockWidth = padBlockWidth;
        context.allowWidthOverflow = allowWidthOverflow;
        context.minWrapWidth = minWrapWidth;
        context.raw = raw;
        context.drawBorders = drawBorders;
        context.fenceTables = fenceTables;
        context.wrapLinks = wrapLinks;
        context.includeLinkFootnotes = includeLinkFootnotes;
        context.useUnicodeStrikeout = useUnicodeStrikeout;
        context.imageMode = imageMode;
        return context;
    }

    /** Parse a document into a DOM, as the original's {@code parse_html}. */
    public DomNode parseHtml(byte[] input) {
        return DomParser.parse(input);
    }

    /** Parse a document into a render tree. */
    public RenderTree doParse(HtmlContext context, byte[] input) throws Html2TextError {
        DomNode dom = DomParser.parse(input);
        RenderNode node = RenderTreeBuilder.domToRenderTree(dom, context);
        if (node == null) {
            throw Html2TextError.fail();
        }
        return new RenderTree(node);
    }

    /** Parse a DOM into a render tree. */
    public RenderTree domToRenderTree(DomNode document) throws Html2TextError {
        HtmlContext context = makeContext();
        RenderNode node = RenderTreeBuilder.domToRenderTree(document, context);
        if (node == null) {
            throw Html2TextError.fail();
        }
        return new RenderTree(node);
    }

    /** Render an existing render tree into a string. */
    public String renderToString(RenderTree renderTree, long width) throws Html2TextError {
        return renderTree.renderWithContext(makeContext(), width,
                decorator.makeSubblockDecorator()).intoString();
    }

    /** Render an existing render tree into lines with annotations. */
    public List<TaggedLine<List<A>>> renderToLines(RenderTree renderTree, long width)
            throws Html2TextError {
        return renderTree.renderWithContext(makeContext(), width,
                decorator.makeSubblockDecorator()).intoLines();
    }

    /** Read HTML and return a string with the text wrapped to width columns. */
    public String stringFromRead(byte[] input, long width) throws Html2TextError {
        HtmlContext context = makeContext();
        return doParse(context, input).renderWithContext(context, width, decorator)
                .intoString();
    }

    /** Read HTML and return the wrapped lines with annotations. */
    public List<TaggedLine<List<A>>> linesFromRead(byte[] input, long width)
            throws Html2TextError {
        HtmlContext context = makeContext();
        return doParse(context, input).renderWithContext(context, width, decorator)
                .intoLines();
    }

    /** A colour map: given a span's annotations and text, the text to show. */
    @FunctionalInterface
    public interface ColourMapFn<A> {
        /** Apply the colour map to one span. */
        String apply(List<A> annotations, String text);
    }

    /** Read HTML and return coloured text. */
    public String coloured(byte[] input, long width, ColourMapFn<A> colourMap)
            throws Html2TextError {
        HtmlContext context = makeContext();
        RenderTree renderTree = doParse(context, input);
        return renderColoured(renderTree, width, colourMap);
    }

    /** Return coloured text from a render tree. */
    public String renderColoured(RenderTree renderTree, long width, ColourMapFn<A> colourMap)
            throws Html2TextError {
        List<TaggedLine<List<A>>> lines = renderToLines(renderTree, width);
        StringBuilder result = new StringBuilder();
        for (TaggedLine<List<A>> line : lines) {
            for (TaggedLine.TaggedString<List<A>> ts : line.taggedStrings()) {
                result.append(colourMap.apply(ts.tag, ts.s));
            }
            result.append('\n');
        }
        return result.toString();
    }

    /** Add some CSS rules which will be used with any HTML processed. */
    public Config<A> addCss(String css) throws Html2TextError {
        style.addUserCss(css);
        return this;
    }

    /** Add some agent CSS rules which will be used with any HTML processed. */
    public Config<A> addAgentCss(String css) throws Html2TextError {
        style.addAgentCss(css);
        return this;
    }

    /** Parse CSS from any style elements and use supported rules. */
    public Config<A> useDocCss() {
        useDocCss = true;
        return this;
    }

    /** Pad lines out to the full render width. */
    public Config<A> padBlockWidth() {
        padBlockWidth = true;
        return this;
    }

    /** Set the maximum text wrap width. */
    public Config<A> maxWrapWidth(long wrapWidth) {
        maxWrapWidth = wrapWidth;
        return this;
    }

    /** Allow the output to be wider than the max width. */
    public Config<A> allowWidthOverflow() {
        allowWidthOverflow = true;
        return this;
    }

    /** Set the minimum width for text wrapping. */
    public Config<A> minWrapWidth(long minWrapWidth) {
        this.minWrapWidth = minWrapWidth;
        return this;
    }

    /**
     * Raw extraction: text in table cells ends up rendered together.
     * Implies no table borders.
     */
    public Config<A> rawMode(boolean raw) {
        this.raw = raw;
        drawBorders = false;
        return this;
    }

    /** Do not render table borders. */
    public Config<A> noTableBorders() {
        drawBorders = false;
        return this;
    }

    /** Wrap tables in code fences. */
    public Config<A> fenceTables() {
        fenceTables = true;
        return this;
    }

    /** Do not wrap links. */
    public Config<A> noLinkWrapping() {
        wrapLinks = false;
        return this;
    }

    /** Select whether to use Unicode combining characters to strike out text. */
    public Config<A> unicodeStrikeout(boolean useUnicode) {
        useUnicodeStrikeout = useUnicode;
        return this;
    }

    /** Add footnotes for hyperlinks. */
    public Config<A> linkFootnotes(boolean includeFootnotes) {
        includeLinkFootnotes = includeFootnotes;
        return this;
    }

    /** Configure how images with no alt text are handled. */
    public Config<A> emptyImgMode(ImageRenderMode imgMode) {
        imageMode = imgMode;
        return this;
    }

    /** Make a simple "contains" type rule for an element. */
    private static Ruleset makeSurroundRule(String element, boolean after, String content) {
        Selector selector = new Selector(
                List.of(SelectorComponent.ofElement(element)),
                after ? PseudoElement.AFTER : PseudoElement.BEFORE);
        return new Ruleset(selector,
                List.of(StyleDecl.content(new PseudoContent(content), Importance.DEFAULT)));
    }

    /** Decorate {@code <em>} etc. similarly to markdown. */
    public Config<A> doDecorate() {
        style.addAgentRules(List.of(
                makeSurroundRule("em", false, "*"),
                makeSurroundRule("em", true, "*"),
                makeSurroundRule("dt", false, "*"),
                makeSurroundRule("dt", true, "*"),
                makeSurroundRule("strong", false, "**"),
                makeSurroundRule("strong", true, "**"),
                makeSurroundRule("b", false, "**"),
                makeSurroundRule("b", true, "**"),
                makeSurroundRule("code", false, "`"),
                makeSurroundRule("code", true, "`")));
        return this;
    }
}
