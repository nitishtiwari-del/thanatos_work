// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.List;

import html2text.Chars;
import html2text.Panic;
import html2text.UnicodeWidth;
import html2text.Usize;
import html2text.css.ComputedStyle;
import html2text.render.TextDecorator;

/** A node of the render tree: what to render, its style, and an estimate of its size. */
public final class RenderNode {

    private final RenderNodeInfo info;
    private final ComputedStyle style;
    private SizeEstimate sizeEstimate;

    private RenderNode(RenderNodeInfo info, ComputedStyle style) {
        this.info = info;
        this.style = style;
    }

    /**
     * Creates a node with the default style.
     *
     * @param info what to render
     * @return the new node
     */
    public static RenderNode of(RenderNodeInfo info) {
        return new RenderNode(info, new ComputedStyle());
    }

    /**
     * Creates a node with a style.
     *
     * @param info what to render
     * @param style the style of the node
     * @return the new node
     */
    public static RenderNode styled(RenderNodeInfo info, ComputedStyle style) {
        return new RenderNode(info, style);
    }

    /**
     * Returns what to render.
     *
     * @return the node information
     */
    public RenderNodeInfo info() {
        return info;
    }

    /**
     * Returns the style of this node.
     *
     * @return the style
     */
    public ComputedStyle style() {
        return style;
    }

    /**
     * Returns the size estimate of this node, which must have been calculated.
     *
     * @return the size estimate
     */
    public SizeEstimate sizeEstimate() {
        if (sizeEstimate == null) {
            throw Panic.unwrapNone();
        }
        return sizeEstimate;
    }

    /**
     * Returns the size estimate of this node, or zero if it has not been calculated.
     *
     * @return the size estimate
     */
    public SizeEstimate sizeEstimateOrZero() {
        return sizeEstimate == null ? SizeEstimate.ZERO : sizeEstimate;
    }

    /**
     * Returns whether the size estimate of this node has been calculated.
     *
     * @return true if the estimate is known
     */
    public boolean hasSizeEstimate() {
        return sizeEstimate != null;
    }

    /**
     * Calculates the size of this node, assuming the sizes of its children are known.
     *
     * @param context the context the document is rendered in
     * @param decorator the decorator whose prefixes are measured
     * @return the size estimate
     */
    public SizeEstimate calcSizeEstimate(HtmlContext context, TextDecorator decorator) {
        if (sizeEstimate != null) {
            return sizeEstimate;
        }
        SizeEstimate estimate = switch (info) {
            case RenderNodeInfo.Text text -> textEstimate(text.text(), false, context);
            case RenderNodeInfo.Img img -> textEstimate(img.title(), true, context);
            case RenderNodeInfo.Svg svg -> textEstimate(svg.title(), false, context);
            case RenderNodeInfo.Link link -> addChildren(link.children(), context, decorator)
                    .add(new SizeEstimate(5, 5, 0));
            case RenderNodeInfo.Dd dd -> prefixed(dd.children(), "  ", context, decorator);
            case RenderNodeInfo.BlockQuote quote ->
                    prefixed(quote.children(), decorator.quotePrefix(), context, decorator);
            case RenderNodeInfo.Ul ul ->
                    prefixed(ul.children(), decorator.unorderedItemPrefix(), context, decorator);
            case RenderNodeInfo.Ol ol -> {
                long prefixSize = olPrefixSize(ol.start(), ol.children().size(), decorator);
                yield prefixedBySize(ol.children(), prefixSize, context, decorator);
            }
            case RenderNodeInfo.Header header -> {
                long prefixSize = decorator.headerPrefix(header.level()).length();
                yield prefixedBySize(header.children(), prefixSize, context, decorator);
            }
            case RenderNodeInfo.Break unused -> new SizeEstimate(1, 1, 0);
            case RenderNodeInfo.Table table -> table.table().calcSizeEstimate(context);
            case RenderNodeInfo.TableRow unused -> throw new Panic("not implemented");
            case RenderNodeInfo.TableBody unused -> throw new Panic("not implemented");
            case RenderNodeInfo.TableCell unused -> throw new Panic("not implemented");
            case RenderNodeInfo.FragStart unused -> SizeEstimate.ZERO;
            default -> addChildren(info.children(), context, decorator);
        };
        sizeEstimate = estimate;
        return estimate;
    }

    private static SizeEstimate addChildren(List<RenderNode> children, HtmlContext context,
            TextDecorator decorator) {
        SizeEstimate result = SizeEstimate.ZERO;
        for (RenderNode child : children) {
            result = result.add(child.calcSizeEstimate(context, decorator));
        }
        return result;
    }

    private static SizeEstimate prefixed(List<RenderNode> children, String prefix,
            HtmlContext context, TextDecorator decorator) {
        return prefixedBySize(children, UnicodeWidth.strWidth(prefix), context, decorator);
    }

    private static SizeEstimate prefixedBySize(List<RenderNode> children, long prefixWidth,
            HtmlContext context, TextDecorator decorator) {
        SizeEstimate size = addChildren(children, context, decorator)
                .addHorizontal(new SizeEstimate(prefixWidth, prefixWidth, 0));
        return size.withPrefixSize(prefixWidth);
    }

    private static SizeEstimate textEstimate(String text, boolean image, HtmlContext context) {
        long length = 0;
        boolean inWhitespace = false;
        String trimmed = Chars.trimCollapsibleWs(text);
        int index = 0;
        while (index < trimmed.length()) {
            int codePoint = trimmed.codePointAt(index);
            index += Character.charCount(codePoint);
            boolean collapsibleWs = !Chars.alwaysTakesSpace(codePoint);
            if (!collapsibleWs) {
                length += UnicodeWidth.charWidthOrZero(codePoint);
                // Count the preceding whitespace as one.
                if (inWhitespace) {
                    length += 1;
                }
            }
            inWhitespace = collapsibleWs;
        }
        // Add one for preceding whitespace, unless the node is otherwise empty.
        if (!text.isEmpty() && !Chars.alwaysTakesSpace(text.codePointAt(0)) && Usize.gt(length, 0)) {
            length += 1;
        }
        if (image) {
            length += 2;
        }
        return new SizeEstimate(length, Usize.min(length, context.minWrapWidth()), 0);
    }

    /**
     * Returns the width of the prefix of an ordered list.
     *
     * @param start the number of the first item
     * @param numItems how many items there are
     * @param decorator the decorator whose prefixes are measured
     * @return the width of the widest prefix
     */
    public static long olPrefixSize(long start, long numItems, TextDecorator decorator) {
        // The prefix width could be at either end if the start is negative.
        long minNumber = start;
        long maxNumber = start + numItems - 1;
        long prefixWidthMin = decorator.orderedItemPrefix(minNumber).length();
        long prefixWidthMax = decorator.orderedItemPrefix(maxNumber).length();
        return Usize.max(prefixWidthMin, prefixWidthMax);
    }

    /**
     * Returns whether this node is definitely empty.
     *
     * <p>This is used to quickly remove, for example, links with no anchor text in most cases,
     * but it cannot recurse and look more deeply.
     *
     * @return true if the node is empty
     */
    public boolean isShallowEmpty() {
        return switch (info) {
            case RenderNodeInfo.Text text -> Chars.trim(text.text()).isEmpty();
            case RenderNodeInfo.Img img -> Chars.trim(img.title()).isEmpty();
            case RenderNodeInfo.Svg svg -> Chars.trim(svg.title()).isEmpty();
            case RenderNodeInfo.Break unused -> true;
            case RenderNodeInfo.FragStart unused -> true;
            case RenderNodeInfo.Table unused -> false;
            case RenderNodeInfo.TableRow unused -> false;
            case RenderNodeInfo.TableBody unused -> false;
            case RenderNodeInfo.TableCell unused -> false;
            default -> info.children().isEmpty();
        };
    }
}
