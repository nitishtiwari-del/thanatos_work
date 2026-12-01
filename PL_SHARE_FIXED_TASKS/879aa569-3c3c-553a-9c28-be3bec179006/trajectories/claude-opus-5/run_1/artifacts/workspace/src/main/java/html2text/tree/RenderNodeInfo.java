// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.List;

/** The node specific information distilled from the DOM. */
public sealed interface RenderNodeInfo {

    /**
     * Some text.
     *
     * @param text the text
     */
    record Text(String text) implements RenderNodeInfo {
    }

    /**
     * A group of nodes collected together.
     *
     * @param children the nodes
     */
    record Container(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A link with contained nodes.
     *
     * @param target the target of the link
     * @param children the contents of the link
     */
    record Link(String target, List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * An emphasised region.
     *
     * @param children the contents
     */
    record Em(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A strong region.
     *
     * @param children the contents
     */
    record Strong(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A struck out region.
     *
     * @param children the contents
     */
    record Strikeout(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A code region.
     *
     * @param children the contents
     */
    record Code(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * An image.
     *
     * @param src the source of the image
     * @param title the title of the image
     */
    record Img(String src, String title) implements RenderNodeInfo {
    }

    /**
     * An inline SVG.
     *
     * @param title the title of the image
     */
    record Svg(String title) implements RenderNodeInfo {
    }

    /**
     * A block element with children.
     *
     * @param children the contents
     */
    record Block(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A header.
     *
     * @param level the header level
     * @param children the contents
     */
    record Header(long level, List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A div element with children.
     *
     * @param children the contents
     */
    record Div(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A block quote.
     *
     * @param children the contents
     */
    record BlockQuote(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * An unordered list.
     *
     * @param children the items
     */
    record Ul(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * An ordered list.
     *
     * @param start the number of the first item
     * @param children the items
     */
    record Ol(long start, List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A description list.
     *
     * @param children the terms and definitions
     */
    record Dl(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A term of a description list.
     *
     * @param children the contents
     */
    record Dt(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * A definition of a description list.
     *
     * @param children the contents
     */
    record Dd(List<RenderNode> children) implements RenderNodeInfo {
    }

    /** A line break. */
    record Break() implements RenderNodeInfo {
        /** The single line break value. */
        public static final Break INSTANCE = new Break();
    }

    /**
     * A table.
     *
     * @param table the table
     */
    record Table(RenderTable table) implements RenderNodeInfo {
    }

    /**
     * A set of table rows, from a {@code thead} or {@code tbody}.
     *
     * @param rows the rows
     */
    record TableBody(List<RenderTableRow> rows) implements RenderNodeInfo {
    }

    /**
     * A table row, which must only appear within a table body.
     *
     * @param row the row
     * @param vertical if true the cells are drawn vertically instead of horizontally, because
     *     there is not enough space
     */
    record TableRow(RenderTableRow row, boolean vertical) implements RenderNodeInfo {
    }

    /**
     * A table cell, which must only appear within a table row.
     *
     * @param cell the cell
     */
    record TableCell(RenderTableCell cell) implements RenderNodeInfo {
    }

    /**
     * The start of a named HTML fragment.
     *
     * @param name the fragment name
     */
    record FragStart(String name) implements RenderNodeInfo {
    }

    /**
     * A list item.
     *
     * @param children the contents
     */
    record ListItem(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * Superscript text.
     *
     * @param children the contents
     */
    record Sup(List<RenderNode> children) implements RenderNodeInfo {
    }

    /**
     * Returns the child nodes of this node, or null if it has none of its own.
     *
     * @return the children, or null
     */
    default List<RenderNode> children() {
        return switch (this) {
            case Container container -> container.children();
            case Link link -> link.children();
            case Em em -> em.children();
            case Strong strong -> strong.children();
            case Strikeout strikeout -> strikeout.children();
            case Code code -> code.children();
            case Block block -> block.children();
            case Header header -> header.children();
            case Div div -> div.children();
            case BlockQuote quote -> quote.children();
            case Ul ul -> ul.children();
            case Ol ol -> ol.children();
            case Dl dl -> dl.children();
            case Dt dt -> dt.children();
            case Dd dd -> dd.children();
            case ListItem item -> item.children();
            case Sup sup -> sup.children();
            default -> null;
        };
    }
}
