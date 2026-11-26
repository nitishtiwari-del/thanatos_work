// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.config;

import java.util.ArrayList;
import java.util.List;

import html2text.Html2TextException;
import html2text.RenderTree;
import html2text.css.Importance;
import html2text.css.PseudoContent;
import html2text.css.PseudoElement;
import html2text.css.Ruleset;
import html2text.css.Selector;
import html2text.css.SelectorComponent;
import html2text.css.Style;
import html2text.css.StyleData;
import html2text.css.StyleDecl;
import html2text.dom.Dom;
import html2text.dom.DomNode;
import html2text.render.Annotation;
import html2text.render.ColourMap;
import html2text.render.PlainDecorator;
import html2text.render.RenderLine;
import html2text.render.RenderOptions;
import html2text.render.RichDecorator;
import html2text.render.SubRenderer;
import html2text.render.TaggedLine;
import html2text.render.TaggedString;
import html2text.render.TextDecorator;
import html2text.render.TrivialDecorator;
import html2text.tree.HtmlContext;
import html2text.tree.RenderNode;
import html2text.tree.TreeBuilder;
import html2text.tree.TreeRenderer;

/**
 * Configures the HTML to text translation.
 *
 * <p>A configuration is made with one of the static factory methods and then adjusted with the
 * builder methods, each of which returns the configuration so that calls can be chained.
 */
public final class Config {

    /** The minimum width a block of text is wrapped to. */
    private static final long MIN_WIDTH = 3;

    private final TextDecorator decorator;
    private StyleData style = new StyleData();
    private boolean useDocCss;
    private Long maxWrapWidth;
    private boolean padBlockWidth;
    private boolean allowWidthOverflow;
    private long minWrapWidth = MIN_WIDTH;
    private boolean raw;
    private boolean drawBorders = true;
    private boolean fenceTables;
    private boolean wrapLinks = true;
    private boolean includeLinkFootnotes;
    private boolean useUnicodeStrikeout = true;
    private ImageRenderMode imageMode = ImageRenderMode.ignoreEmpty();

    private Config(TextDecorator decorator) {
        this.decorator = decorator;
    }

    /**
     * Returns a configuration with a rich decorator.
     *
     * @return the configuration
     */
    public static Config rich() {
        return withDecorator(new RichDecorator());
    }

    /**
     * Returns a configuration with a plain decorator, markdown-like decorations and link
     * footnotes.
     *
     * @return the configuration
     */
    public static Config plain() {
        return withDecorator(new PlainDecorator()).doDecorate().linkFootnotes(true);
    }

    /**
     * Returns a configuration with a plain decorator and no decorations.
     *
     * @return the configuration
     */
    public static Config plainNoDecorate() {
        return withDecorator(new PlainDecorator());
    }

    /**
     * Returns a configuration with a custom decorator.
     *
     * @param decorator the decorator to use
     * @return the configuration
     */
    public static Config withDecorator(TextDecorator decorator) {
        return new Config(decorator);
    }

    /**
     * Returns the decorator this configuration renders with.
     *
     * @return the decorator
     */
    public TextDecorator decorator() {
        return decorator;
    }

    private HtmlContext makeContext() {
        return new HtmlContext(style.copy(), useDocCss, maxWrapWidth, padBlockWidth,
                allowWidthOverflow, minWrapWidth, raw, drawBorders, fenceTables, wrapLinks,
                includeLinkFootnotes, useUnicodeStrikeout, imageMode);
    }

    private RenderOptions makeOptions(HtmlContext context) {
        RenderOptions options = new RenderOptions();
        options.wrapWidth = context.maxWrapWidth();
        options.padBlockWidth = context.padBlockWidth();
        options.allowWidthOverflow = context.allowWidthOverflow();
        options.raw = context.raw();
        options.drawBorders = context.drawBorders();
        options.fenceTables = context.fenceTables();
        options.wrapLinks = context.wrapLinks();
        options.includeLinkFootnotes = context.includeLinkFootnotes();
        options.useUnicodeStrikeout = context.useUnicodeStrikeout();
        options.imageMode = context.imageMode();
        return options;
    }

    /**
     * Parses HTML into a document tree.
     *
     * @param input the document
     * @return the parsed document
     */
    public DomNode parseHtml(byte[] input) {
        return Dom.parse(input);
    }

    /**
     * Converts a parsed document into a render tree.
     *
     * @param document the parsed document
     * @return the render tree
     * @throws Html2TextException if the document cannot be processed
     */
    public RenderTree domToRenderTree(DomNode document) throws Html2TextException {
        RenderNode root = TreeBuilder.domToRenderTree(document, makeContext());
        if (root == null) {
            throw Html2TextException.fail();
        }
        return new RenderTree(root);
    }

    private RenderTree doParse(HtmlContext context, byte[] input) throws Html2TextException {
        DomNode document = parseHtml(input);
        RenderNode root = TreeBuilder.domToRenderTree(document, context);
        if (root == null) {
            throw Html2TextException.fail();
        }
        return new RenderTree(root);
    }

    private SubRenderer render(HtmlContext context, RenderTree tree, long width,
            TextDecorator renderDecorator) throws Html2TextException {
        if (width == 0) {
            throw Html2TextException.tooNarrow();
        }
        TextDecorator measureDecorator = renderDecorator.makeSubblockDecorator();
        SubRenderer renderer = new SubRenderer(width, makeOptions(context), renderDecorator);
        return TreeRenderer.renderTreeToString(context, renderer, measureDecorator, tree.root());
    }

    /**
     * Renders an existing render tree into a string.
     *
     * @param tree the tree to render
     * @param width the width to render to
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public String renderToString(RenderTree tree, long width) throws Html2TextException {
        HtmlContext context = makeContext();
        return render(context, tree, width, decorator.makeSubblockDecorator()).intoString();
    }

    /**
     * Renders an existing render tree into lines of annotated text.
     *
     * <p>The outer annotation comes first in the list of annotations of each span.
     *
     * @param tree the tree to render
     * @param width the width to render to
     * @return the rendered lines
     * @throws Html2TextException if the document cannot be rendered
     */
    public List<TaggedLine<List<Annotation>>> renderToLines(RenderTree tree, long width)
            throws Html2TextException {
        HtmlContext context = makeContext();
        return intoLines(render(context, tree, width, decorator.makeSubblockDecorator()));
    }

    /**
     * Reads HTML and returns the text wrapped to the given width.
     *
     * @param input the document
     * @param width the width to render to
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public String stringFromRead(byte[] input, long width) throws Html2TextException {
        HtmlContext context = makeContext();
        RenderTree tree = doParse(context, input);
        return render(context, tree, width, decorator).intoString();
    }

    /**
     * Reads HTML and returns lines of annotated text wrapped to the given width.
     *
     * @param input the document
     * @param width the width to render to
     * @return the rendered lines
     * @throws Html2TextException if the document cannot be rendered
     */
    public List<TaggedLine<List<Annotation>>> linesFromRead(byte[] input, long width)
            throws Html2TextException {
        HtmlContext context = makeContext();
        RenderTree tree = doParse(context, input);
        return intoLines(render(context, tree, width, decorator));
    }

    private static List<TaggedLine<List<Annotation>>> intoLines(SubRenderer renderer)
            throws Html2TextException {
        List<TaggedLine<List<Annotation>>> result = new ArrayList<>();
        for (RenderLine<List<Annotation>> line : renderer.intoLines()) {
            result.add(line.intoTaggedLine());
        }
        return result;
    }

    /**
     * Reads HTML and returns coloured text.
     *
     * @param input the document
     * @param width the width to render to
     * @param colourMap how to turn annotations into escape sequences
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public String coloured(byte[] input, long width, ColourMap colourMap)
            throws Html2TextException {
        RenderTree tree = doParse(makeContext(), input);
        return renderColoured(tree, width, colourMap);
    }

    /**
     * Renders an existing render tree into coloured text.
     *
     * @param tree the tree to render
     * @param width the width to render to
     * @param colourMap how to turn annotations into escape sequences
     * @return the rendered text
     * @throws Html2TextException if the document cannot be rendered
     */
    public String renderColoured(RenderTree tree, long width, ColourMap colourMap)
            throws Html2TextException {
        return colourise(renderToLines(tree, width), colourMap);
    }

    private static String colourise(List<TaggedLine<List<Annotation>>> lines,
            ColourMap colourMap) {
        StringBuilder result = new StringBuilder();
        for (TaggedLine<List<Annotation>> line : lines) {
            for (TaggedString<List<Annotation>> taggedString : line.taggedStrings()) {
                result.append(colourMap.apply(taggedString.tag(), taggedString.text()));
            }
            result.append('\n');
        }
        return result.toString();
    }

    /**
     * Adds some CSS rules which will be used with any HTML processed.
     *
     * @param css the CSS source
     * @return this configuration
     * @throws Html2TextException if the CSS cannot be parsed
     */
    public Config addCss(String css) throws Html2TextException {
        style.addUserCss(css);
        return this;
    }

    /**
     * Adds some user agent CSS rules which will be used with any HTML processed.
     *
     * @param css the CSS source
     * @return this configuration
     * @throws Html2TextException if the CSS cannot be parsed
     */
    public Config addAgentCss(String css) throws Html2TextException {
        style.addAgentCss(css);
        return this;
    }

    /**
     * Parses CSS from any {@code <style>} elements and uses the supported rules.
     *
     * @return this configuration
     */
    public Config useDocCss() {
        useDocCss = true;
        return this;
    }

    /**
     * Pads lines out to the full render width.
     *
     * @return this configuration
     */
    public Config padBlockWidth() {
        padBlockWidth = true;
        return this;
    }

    /**
     * Sets the maximum text wrap width.
     *
     * <p>When set, paragraphs are wrapped to that width even if there is more total width
     * available for rendering.
     *
     * @param wrapWidth the maximum wrap width
     * @return this configuration
     */
    public Config maxWrapWidth(long wrapWidth) {
        maxWrapWidth = wrapWidth;
        return this;
    }

    /**
     * Allows the output to be wider than the maximum width.
     *
     * <p>When enabled, output wider than the specified width is returned instead of failing with
     * a too narrow error.
     *
     * @return this configuration
     */
    public Config allowWidthOverflow() {
        allowWidthOverflow = true;
        return this;
    }

    /**
     * Sets the minimum width for text wrapping; the default is three.
     *
     * <p>Blocks of text are forced to have at least this width unless the text inside is less
     * than that.  Increasing this can increase the chance that the width will overflow.
     *
     * @param width the minimum wrap width
     * @return this configuration
     */
    public Config minWrapWidth(long width) {
        minWrapWidth = width;
        return this;
    }

    /**
     * Selects raw extraction, which ensures text in table cells ends up rendered together.
     *
     * <p>This traverses tables as if they had a single column and every cell were its own row,
     * and implies {@link #noTableBorders()}.
     *
     * @param rawMode whether to use raw extraction
     * @return this configuration
     */
    public Config rawMode(boolean rawMode) {
        raw = rawMode;
        drawBorders = false;
        return this;
    }

    /**
     * Does not render table borders.
     *
     * @return this configuration
     */
    public Config noTableBorders() {
        drawBorders = false;
        return this;
    }

    /**
     * Wraps tables in code fences (triple backticks).
     *
     * @return this configuration
     */
    public Config fenceTables() {
        fenceTables = true;
        return this;
    }

    /**
     * Does not wrap links.
     *
     * @return this configuration
     */
    public Config noLinkWrapping() {
        wrapLinks = false;
        return this;
    }

    /**
     * Selects whether to use Unicode combining characters to strike out text.
     *
     * @param useUnicode whether to use combining characters
     * @return this configuration
     */
    public Config unicodeStrikeout(boolean useUnicode) {
        useUnicodeStrikeout = useUnicode;
        return this;
    }

    /** Makes a simple "contains" type rule for an element. */
    private static Ruleset makeSurroundRule(String element, boolean after, String content) {
        Selector selector = new Selector(
                List.of(new SelectorComponent.ElementName(element)),
                after ? PseudoElement.AFTER : PseudoElement.BEFORE);
        List<StyleDecl> styles = List.of(new StyleDecl(
                new Style.Content(new PseudoContent(content)), Importance.DEFAULT));
        return new Ruleset(selector, styles);
    }

    /**
     * Decorates emphasis and similar elements similarly to markdown.
     *
     * @return this configuration
     */
    public Config doDecorate() {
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

    /**
     * Adds footnotes for hyperlinks.
     *
     * @param includeFootnotes whether to add footnotes
     * @return this configuration
     */
    public Config linkFootnotes(boolean includeFootnotes) {
        includeLinkFootnotes = includeFootnotes;
        return this;
    }

    /**
     * Configures how images with no alt text are handled.
     *
     * @param mode the image mode
     * @return this configuration
     */
    public Config emptyImgMode(ImageRenderMode mode) {
        imageMode = mode;
        return this;
    }

    /**
     * Returns a render tree built from the document with the default configuration.
     *
     * @param input the document
     * @return the render tree
     * @throws Html2TextException if the document cannot be processed
     */
    public RenderTree parse(byte[] input) throws Html2TextException {
        return doParse(makeContext(), input);
    }

    /**
     * Returns the stylesheet data of this configuration.
     *
     * @return the style data
     */
    public StyleData style() {
        return style;
    }
}
