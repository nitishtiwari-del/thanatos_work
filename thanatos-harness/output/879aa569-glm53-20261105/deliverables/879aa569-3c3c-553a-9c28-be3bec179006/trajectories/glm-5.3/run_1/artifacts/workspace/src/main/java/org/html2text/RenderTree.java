package org.html2text;

import java.util.ArrayList;
import java.util.List;

import org.html2text.render.RenderOptions;
import org.html2text.render.SubRenderer;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;

/**
 * A parsed HTML document, ready to render.
 */
public final class RenderTree {
    private final RenderNode root;

    /** A render tree from its root node. */
    RenderTree(RenderNode root) {
        this.root = root;
    }

    /** Render this document using the given decorator and wrap it to the width. */
    <A> SubRenderer<A> renderWithContext(HtmlContext context, int width, TextDecorator<A> decorator)
            throws HtmlError {
        if (width == 0) {
            throw HtmlError.of(HtmlError.Kind.TOO_NARROW);
        }
        RenderOptions renderOptions = new RenderOptions();
        renderOptions.wrapWidth = context.maxWrapWidth;
        renderOptions.padBlockWidth = context.padBlockWidth;
        renderOptions.allowWidthOverflow = context.allowWidthOverflow;
        renderOptions.raw = context.raw;
        renderOptions.drawBorders = context.drawBorders;
        renderOptions.fenceTables = context.fenceTables;
        renderOptions.wrapLinks = context.wrapLinks;
        renderOptions.includeLinkFootnotes = context.includeLinkFootnotes;
        renderOptions.useUnicodeStrikeout = context.useUnicodeStrikeout;
        renderOptions.imgMode = context.imageMode;

        TextDecorator<A> testDecorator = decorator.makeSubblockDecorator();
        SubRenderer<A> builder = new SubRenderer<>(width, renderOptions, decorator);
        return TreeRenderer.renderTreeToString(context, builder, testDecorator, root);
    }

    /** Render to a plain string. */
    public <A> String renderToString(HtmlContext context, int width, TextDecorator<A> decorator)
            throws HtmlError {
        return renderWithContext(context, width, decorator).intoString();
    }

    /** Render to a list of annotated lines. */
    public <A> List<TaggedLine<List<A>>> renderToLines(HtmlContext context, int width,
            TextDecorator<A> decorator) throws HtmlError {
        List<TaggedLine<List<A>>> out = new ArrayList<>();
        for (var line : renderWithContext(context, width, decorator).intoLines()) {
            out.add(line.intoTaggedLine());
        }
        return out;
    }
}
