// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.io.IOException;

import org.html2text.config.Config;
import org.html2text.render.SubRenderer;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;

/**
 * The structure of an HTML document that can be rendered using a
 * {@link TextDecorator}.
 */
public final class RenderTree {
    private final RenderNode root;

    /** A render tree with the given root. */
    public RenderTree(RenderNode root) {
        this.root = root;
    }

    /** Render this document using the given decorator, wrapped to width. */
    public <A> RenderedText<A> renderWithContext(HtmlContext context, long width,
            TextDecorator<A> decorator) throws Html2TextError {
        if (width == 0) {
            throw Html2TextError.tooNarrow();
        }
        org.html2text.config.RenderOptions renderOptions = new org.html2text.config.RenderOptions();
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
        SubRenderer<A> rendered = RenderTreeRenderer.renderTreeToString(context, builder,
                testDecorator, root);
        return new RenderedText<>(rendered);
    }

    /** A rendered HTML document. */
    public static final class RenderedText<A> {
        private final SubRenderer<A> renderer;

        RenderedText(SubRenderer<A> renderer) {
            this.renderer = renderer;
        }

        /** Convert the rendered document to a string. */
        public String intoString() throws Html2TextError {
            return renderer.intoString();
        }

        /** The rendered lines with their annotations. */
        public java.util.List<TaggedLine<java.util.List<A>>> intoLines()
                throws Html2TextError {
            java.util.List<TaggedLine<java.util.List<A>>> result = new java.util.ArrayList<>();
            for (org.html2text.render.RenderLine<java.util.List<A>> line :
                    renderer.intoLines()) {
                result.add(line.intoTaggedLine());
            }
            return result;
        }
    }
}
