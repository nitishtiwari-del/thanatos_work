// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.List;

import org.html2text.render.TextDecorator;

/** A node of the render tree, with its style and a size estimate. */
public final class RenderNode {
    /** The kinds of node. */
    public enum Kind {
        /** Some text. */
        TEXT,
        /** A group of nodes collected together. */
        CONTAINER,
        /** A link with contained nodes. */
        LINK,
        /** An emphasised region. */
        EM,
        /** A strong region. */
        STRONG,
        /** A struck-out region. */
        STRIKEOUT,
        /** A code region. */
        CODE,
        /** An image (src, title). */
        IMG,
        /** An inline SVG (title). */
        SVG,
        /** A block element with children. */
        BLOCK,
        /** A header (h1, h2, ...) with children. */
        HEADER,
        /** A div element with children. */
        DIV,
        /** A blockquote. */
        BLOCKQUOTE,
        /** An unordered list. */
        UL,
        /** An ordered list. */
        OL,
        /** A description list (containing Dt or Dd). */
        DL,
        /** A term (from a {@code <dt>}). */
        DT,
        /** A definition (from a {@code <dd>}). */
        DD,
        /** A line break. */
        BREAK,
        /** A table. */
        TABLE,
        /** A set of table rows (from a thead or tbody). */
        TABLE_BODY,
        /** A table row; if the flag is set, the cells are drawn vertically. */
        TABLE_ROW,
        /** A table cell. */
        TABLE_CELL,
        /** The start of a named HTML fragment. */
        FRAG_START,
        /** A list item. */
        LIST_ITEM,
        /** Superscript text. */
        SUP
    }

    /** Which kind of node this is. */
    public final Kind kind;
    /** The text, for TEXT; the title, for IMG and SVG; the name, for FRAG_START. */
    public final String text;
    /** The link target, for LINK; the image src, for IMG. */
    public final String target;
    /** The header level, for HEADER; the list start, for OL. */
    public final long number;
    /** Whether a table row's cells are drawn vertically. */
    public final boolean flag;
    /** The children, where the node has any. */
    public final List<RenderNode> children;
    /** The table, for TABLE. */
    public final RenderTable table;
    /** The row, for TABLE_ROW. */
    public final RenderTable.Row tableRow;
    /** The rows, for TABLE_BODY. */
    public final List<RenderTable.Row> tableRows;
    /** The cell, for TABLE_CELL. */
    public final RenderTable.Cell tableCell;
    /** The node's computed style. */
    public final ComputedStyle style;
    private SizeEstimate sizeEstimate;

    /** Create a node with the default style. */
    public RenderNode(Kind kind, String text, String target, long number, boolean flag,
            ComputedStyle style, List<RenderNode> children, RenderTable table,
            RenderTable.Row tableRow, List<RenderTable.Row> tableRows,
            RenderTable.Cell tableCell) {
        this.kind = kind;
        this.text = text;
        this.target = target;
        this.number = number;
        this.flag = flag;
        this.style = style == null ? new ComputedStyle() : style;
        this.children = children;
        this.table = table;
        this.tableRow = tableRow;
        this.tableRows = tableRows;
        this.tableCell = tableCell;
    }

    /** A node of the given kind with no payload and the default style. */
    public static RenderNode of(Kind kind) {
        return new RenderNode(kind, null, null, 0, false, null, null, null, null, null, null);
    }

    /** A node of the given kind and style with no other payload. */
    public static RenderNode of(Kind kind, ComputedStyle style) {
        return new RenderNode(kind, null, null, 0, false, style, null, null, null, null, null);
    }

    /** A text node. */
    public static RenderNode text(String text, ComputedStyle style) {
        return new RenderNode(Kind.TEXT, text, null, 0, false, style, null, null, null, null,
                null);
    }

    /** A node with children and the default style. */
    public static RenderNode withChildren(Kind kind, List<RenderNode> children) {
        return new RenderNode(kind, null, null, 0, false, null, children, null, null, null,
                null);
    }

    /** A node with children and a style. */
    public static RenderNode withChildren(Kind kind, List<RenderNode> children,
            ComputedStyle style) {
        return new RenderNode(kind, null, null, 0, false, style, children, null, null, null,
                null);
    }

    /** An image or svg node. */
    public static RenderNode image(Kind kind, String src, String title, ComputedStyle style) {
        return new RenderNode(kind, title, src, 0, false, style, null, null, null, null, null);
    }

    /** A link node. */
    public static RenderNode link(String href, List<RenderNode> children, ComputedStyle style) {
        return new RenderNode(Kind.LINK, null, href, 0, false, style, children, null, null,
                null, null);
    }

    /** A header node. */
    public static RenderNode header(long level, List<RenderNode> children,
            ComputedStyle style) {
        return new RenderNode(Kind.HEADER, null, null, level, false, style, children, null,
                null, null, null);
    }

    /** An ordered list node. */
    public static RenderNode orderedList(long start, List<RenderNode> children,
            ComputedStyle style) {
        return new RenderNode(Kind.OL, null, null, start, false, style, children, null, null,
                null, null);
    }

    /** A fragment start node. */
    public static RenderNode fragStart(String name, ComputedStyle style) {
        return new RenderNode(Kind.FRAG_START, name, null, 0, false, style, null, null, null,
                null, null);
    }

    /** A table node. */
    public static RenderNode table(RenderTable table, ComputedStyle style) {
        return new RenderNode(Kind.TABLE, null, null, 0, false, style, null, table, null, null,
                null);
    }

    /** A table body node. */
    public static RenderNode tableBody(List<RenderTable.Row> rows, ComputedStyle style) {
        return new RenderNode(Kind.TABLE_BODY, null, null, 0, false, style, null, null, null,
                rows, null);
    }

    /** A table row node. */
    public static RenderNode tableRow(RenderTable.Row row, boolean vert, ComputedStyle style) {
        return new RenderNode(Kind.TABLE_ROW, null, null, 0, vert, style, null, null, row, null,
                null);
    }

    /** A table cell node. */
    public static RenderNode tableCell(RenderTable.Cell cell, ComputedStyle style) {
        return new RenderNode(Kind.TABLE_CELL, null, null, 0, false, style, null, null, null,
                null, cell);
    }

    /** Get the size estimate, which must have been calculated. */
    public SizeEstimate getSizeEstimate() {
        if (sizeEstimate == null) {
            throw RustPanic.of("called `Option::unwrap()` on a `None` value");
        }
        return sizeEstimate;
    }

    /** Whether the size estimate has been calculated. */
    public boolean hasSizeEstimate() {
        return sizeEstimate != null;
    }

    /**
     * Return true if this node is definitely empty. This is used to quickly
     * remove e.g. links with no anchor text in most cases, but can't recurse
     * and look more deeply.
     */
    public boolean isShallowEmpty() {
        switch (kind) {
            case TEXT:
            case IMG:
            case SVG:
                return Chars.trim(text).isEmpty();
            case CONTAINER:
            case LINK:
            case EM:
            case STRONG:
            case STRIKEOUT:
            case CODE:
            case BLOCK:
            case LIST_ITEM:
            case DIV:
            case BLOCKQUOTE:
            case DL:
            case DT:
            case DD:
            case UL:
            case OL:
            case SUP:
            case HEADER:
                return children.isEmpty();
            case BREAK:
            case FRAG_START:
                return true;
            case TABLE:
            case TABLE_ROW:
            case TABLE_BODY:
            case TABLE_CELL:
            default:
                return false;
        }
    }

    /** Calculate the size of this node, using the decorator for prefixes. */
    public SizeEstimate calcSizeEstimate(HtmlContext context, TextDecorator<?> decorator) {
        // If it's already calculated, then just return the answer.
        if (sizeEstimate != null) {
            return sizeEstimate;
        }
        SizeEstimate estimate;
        switch (kind) {
            case TEXT:
            case SVG:
                estimate = calcTextEstimate(context, text);
                break;
            case IMG:
                estimate = calcTextEstimate(context, text);
                estimate.size += 2;
                estimate.minWidth = USize.min(estimate.size, context.minWrapWidth);
                break;
            case CONTAINER:
            case EM:
            case STRONG:
            case STRIKEOUT:
            case CODE:
            case BLOCK:
            case DIV:
            case DL:
            case DT:
            case LIST_ITEM:
            case SUP:
                estimate = foldChildren(context, decorator);
                break;
            case LINK: {
                SizeEstimate base = foldChildren(context, decorator);
                estimate = base.add(new SizeEstimate(5, 5, 0));
                break;
            }
            case DD:
            case BLOCKQUOTE:
            case UL: {
                String prefix;
                if (kind == Kind.DD) {
                    prefix = "  ";
                } else if (kind == Kind.BLOCKQUOTE) {
                    prefix = decorator.quotePrefix();
                } else {
                    prefix = decorator.unorderedItemPrefix();
                }
                long prefixWidth = UnicodeWidth.strWidth(prefix);
                SizeEstimate size = foldChildren(context, decorator)
                        .addHor(new SizeEstimate(prefixWidth, prefixWidth, 0));
                size.prefixSize = prefixWidth;
                estimate = size;
                break;
            }
            case OL: {
                long prefixSize = calcOlPrefixSize(number, children.size(), decorator);
                SizeEstimate result = foldChildren(context, decorator)
                        .addHor(new SizeEstimate(prefixSize, prefixSize, 0));
                result.prefixSize = prefixSize;
                estimate = result;
                break;
            }
            case HEADER: {
                long prefixSize = decorator.headerPrefix(number).length();
                SizeEstimate size = foldChildren(context, decorator)
                        .addHor(new SizeEstimate(prefixSize, prefixSize, 0));
                size.prefixSize = prefixSize;
                estimate = size;
                break;
            }
            case BREAK:
                estimate = new SizeEstimate(1, 1, 0);
                break;
            case TABLE:
                estimate = table.calcSizeEstimate(context);
                break;
            case FRAG_START:
                estimate = new SizeEstimate();
                break;
            case TABLE_ROW:
            case TABLE_BODY:
            case TABLE_CELL:
            default:
                throw RustPanic.of("not implemented");
        }
        sizeEstimate = estimate;
        return estimate;
    }

    private SizeEstimate foldChildren(HtmlContext context, TextDecorator<?> decorator) {
        SizeEstimate result = new SizeEstimate();
        for (RenderNode child : children) {
            result = result.add(child.calcSizeEstimate(context, decorator));
        }
        return result;
    }

    /** The estimate for a text, image or svg node. */
    private static SizeEstimate calcTextEstimate(HtmlContext context, String t) {
        String trimmed = Chars.trimCollapsibleWs(t);
        long len = 0;
        boolean inWhitespace = false;
        int i = 0;
        while (i < trimmed.length()) {
            int cp = trimmed.codePointAt(i);
            i += Character.charCount(cp);
            boolean isCollapsibleWs = !Chars.alwaysTakesSpace(cp);
            if (!isCollapsibleWs) {
                Integer width = UnicodeWidth.widthOf(cp);
                len += width == null ? 0 : width;
                // Count the preceding whitespace as one.
                if (inWhitespace) {
                    len += 1;
                }
            }
            inWhitespace = isCollapsibleWs;
        }
        // Add one for preceding whitespace, unless the node is otherwise empty.
        if (!t.isEmpty() && !Chars.alwaysTakesSpace(t.codePointAt(0)) && len > 0) {
            len += 1;
        }
        return new SizeEstimate(len, USize.min(len, context.minWrapWidth), 0);
    }

    /** The maximum width of the ordered list item prefixes. */
    public static long calcOlPrefixSize(long start, int numItems, TextDecorator<?> decorator) {
        // The prefix width could be at either end if the start is negative.
        long minNumber = start;
        // Assumption: num_items can't overflow isize.
        long maxNumber = start + numItems - 1;
        // This assumes that the decorator gives the same width as default.
        long prefixWidthMin = decorator.orderedItemPrefix(minNumber).length();
        long prefixWidthMax = decorator.orderedItemPrefix(maxNumber).length();
        return Long.max(prefixWidthMin, prefixWidthMax);
    }
}
