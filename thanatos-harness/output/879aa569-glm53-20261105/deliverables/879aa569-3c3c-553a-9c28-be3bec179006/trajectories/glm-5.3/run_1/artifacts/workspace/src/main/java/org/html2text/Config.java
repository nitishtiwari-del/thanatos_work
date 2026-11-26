package org.html2text;

import java.util.ArrayList;
import java.util.List;

import org.html2text.css.Css;
import org.html2text.css.StyleData;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichDecorator;
import org.html2text.render.SubRenderer;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;
import org.html2text.dom.Dom;

import org.jsoup.nodes.Node;

/**
 * Configuration of the HTML to text translation, built up with the setter
 * methods.
 *
 * @param <A> the annotation type of the decorator
 */
public final class Config<A> {
    private final TextDecorator<A> decorator;
    private Integer maxWrapWidth;
    private final StyleData style = new StyleData();
    private boolean useDocCss;
    private boolean padBlockWidth;
    private boolean allowWidthOverflow;
    private int minWrapWidth = HtmlContext.MIN_WIDTH;
    private boolean raw;
    private boolean drawBorders = true;
    private boolean fenceTables;
    private boolean wrapLinks = true;
    private boolean includeLinkFootnotes;
    private boolean useUnicodeStrikeout = true;
    private ImageRenderMode imageMode = new ImageRenderMode.IgnoreEmpty();

    private Config(TextDecorator<A> decorator) {
        this.decorator = decorator;
    }

    /** A configuration using the given decorator. */
    public static <A> Config<A> withDecorator(TextDecorator<A> decorator) {
        return new Config<>(decorator);
    }

    /** A configuration using a {@link RichDecorator}. */
    public static Config<org.html2text.render.RichAnnotation> rich() {
        return withDecorator(new RichDecorator());
    }

    /** A configuration using a {@link PlainDecorator}, with markdown-like decoration and footnotes. */
    public static Config<org.html2text.render.Unit> plain() {
        return withDecorator(new PlainDecorator()).doDecorate().linkFootnotes(true);
    }

    /** A configuration using a {@link PlainDecorator}, without decoration. */
    public static Config<org.html2text.render.Unit> plainNoDecorate() {
        return withDecorator(new PlainDecorator());
    }

    /** Make the context from this configuration. */
    HtmlContext makeContext() {
        HtmlContext out = new HtmlContext();
        out.styleData = style;
        out.useDocCss = useDocCss;
        out.maxWrapWidth = maxWrapWidth;
        out.padBlockWidth = padBlockWidth;
        out.allowWidthOverflow = allowWidthOverflow;
        out.minWrapWidth = minWrapWidth;
        out.raw = raw;
        out.drawBorders = drawBorders;
        out.fenceTables = fenceTables;
        out.wrapLinks = wrapLinks;
        out.includeLinkFootnotes = includeLinkFootnotes;
        out.useUnicodeStrikeout = useUnicodeStrikeout;
        out.imageMode = imageMode;
        return out;
    }

    /** Parse the HTML into a DOM structure. */
    public Node parseHtml(String html) {
        return Dom.parse(html);
    }

    /** Parse the HTML and turn it into a render tree. */
    public RenderTree doParse(HtmlContext context, String html) throws HtmlError {
        Node dom = parseHtml(html);
        return DomToRenderTree.domToRenderTreeWithContext(dom, context);
    }

    /** Convert an HTML DOM into a render tree. */
    public RenderTree domToRenderTree(Node dom) throws HtmlError {
        return DomToRenderTree.domToRenderTreeWithContext(dom, makeContext());
    }

    /** Render an existing render tree into a string. */
    public String renderToString(RenderTree renderTree, int width) throws HtmlError {
        return renderTree.renderToString(makeContext(), width,
                decorator.makeSubblockDecorator());
    }

    /** Render an existing render tree into annotated lines. */
    public List<TaggedLine<List<A>>> renderToLines(RenderTree renderTree, int width)
            throws HtmlError {
        return renderTree.renderToLines(makeContext(), width,
                decorator.makeSubblockDecorator());
    }

    /** Read HTML and return a string with the text wrapped to the width. */
    public String stringFromRead(String html, int width) throws HtmlError {
        HtmlContext context = makeContext();
        RenderTree tree = doParse(context, html);
        return tree.renderToString(context, width, decorator);
    }

    /** Read HTML and return the text wrapped to the width, as annotated lines. */
    public List<TaggedLine<List<A>>> linesFromRead(String html, int width) throws HtmlError {
        HtmlContext context = makeContext();
        RenderTree tree = doParse(context, html);
        return tree.renderToLines(context, width, decorator);
    }

    /** Add some CSS rules which will be used with any HTML processed. */
    public Config<A> addCss(String css) {
        style.addUserCss(css);
        return this;
    }

    /** Add some agent CSS rules which will be used with any HTML processed. */
    public Config<A> addAgentCss(String css) {
        style.addAgentCss(css);
        return this;
    }

    /** Parse CSS from any {@code <style>} elements and use supported rules. */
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
    public Config<A> maxWrapWidth(int wrapWidth) {
        maxWrapWidth = wrapWidth;
        return this;
    }

    /** Allow the output to be wider than the max width. */
    public Config<A> allowWidthOverflow() {
        allowWidthOverflow = true;
        return this;
    }

    /** Set the minimum width for text wrapping.  The default is 3. */
    public Config<A> minWrapWidth(int width) {
        minWrapWidth = width;
        return this;
    }

    /**
     * Raw extraction: text in table cells ends up rendered together.
     * Implies {@link #noTableBorders()}.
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

    /** Wrap tables in code fences (triple backticks). */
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

    /** Make a simple "contains" type rule for an element. */
    private static Css.Ruleset makeSurroundRule(String element, boolean after, String content) {
        List<Css.SelectorComponent> components = new ArrayList<>();
        components.add(new Css.SelectorComponent.Element(element));
        return new Css.Ruleset(
                new Css.Selector(components, after ? Css.PseudoElement.AFTER
                        : Css.PseudoElement.BEFORE),
                List.of(new Css.StyleDecl(
                        new Css.Style.ContentStyle(new ComputedStyle.PseudoContent(content)),
                        false)));
    }

    /** Add footnotes for hyperlinks. */
    public Config<A> linkFootnotes(boolean includeFootnotes) {
        includeLinkFootnotes = includeFootnotes;
        return this;
    }

    /** Configure how images with no alt text are handled. */
    public Config<A> emptyImgMode(ImageRenderMode mode) {
        imageMode = mode;
        return this;
    }
}
