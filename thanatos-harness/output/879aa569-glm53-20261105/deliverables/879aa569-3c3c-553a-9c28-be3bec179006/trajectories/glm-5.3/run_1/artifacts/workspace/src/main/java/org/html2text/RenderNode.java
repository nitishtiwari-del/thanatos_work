package org.html2text;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;

import org.html2text.render.TextDecorator;
import org.html2text.util.Text;
import org.html2text.util.UnicodeWidth;

/**
 * A node of the render tree, distilled from the DOM: text, containers of
 * other nodes, and block elements with their own layout.
 */
final class RenderNode {
    /** The kinds of node the render tree is made of. */
    sealed interface Info {
        /** Some text. */
        record Text(String text) implements Info {
        }

        /** A group of nodes collected together. */
        record Container(List<RenderNode> children) implements Info {
        }

        /** A link with contained nodes. */
        record Link(String href, List<RenderNode> children) implements Info {
        }

        /** An emphasised region. */
        record Em(List<RenderNode> children) implements Info {
        }

        /** A strong region. */
        record Strong(List<RenderNode> children) implements Info {
        }

        /** A struck out region. */
        record Strikeout(List<RenderNode> children) implements Info {
        }

        /** A code region. */
        record Code(List<RenderNode> children) implements Info {
        }

        /** An image: its source and title. */
        record Img(String src, String title) implements Info {
        }

        /** An inline SVG: its title. */
        record Svg(String title) implements Info {
        }

        /** A block element with children. */
        record Block(List<RenderNode> children) implements Info {
        }

        /** A header (h1, h2, ...) with children. */
        record Header(int level, List<RenderNode> children) implements Info {
        }

        /** A div element with children. */
        record Div(List<RenderNode> children) implements Info {
        }

        /** A blockquote. */
        record BlockQuote(List<RenderNode> children) implements Info {
        }

        /** An unordered list. */
        record Ul(List<RenderNode> children) implements Info {
        }

        /** An ordered list with its starting number. */
        record Ol(long start, List<RenderNode> children) implements Info {
        }

        /** A description list, containing terms or definitions. */
        record Dl(List<RenderNode> children) implements Info {
        }

        /** A term, from a {@code <dt>}. */
        record Dt(List<RenderNode> children) implements Info {
        }

        /** A definition, from a {@code <dd>}. */
        record Dd(List<RenderNode> children) implements Info {
        }

        /** A line break. */
        record Break() implements Info {
        }

        /** A table. */
        record Table(RenderTable table) implements Info {
        }

        /** A set of table rows, from a {@code <thead>} or {@code <tbody>}. */
        record TableBody(List<RenderTableRow> rows) implements Info {
        }

        /** A table row; the boolean says whether the cells are drawn vertically. */
        record TableRow(RenderTableRow row, boolean vert) implements Info {
        }

        /** A table cell. */
        record TableCell(RenderTableCell cell) implements Info {
        }

        /** The start of a named HTML fragment. */
        record FragStart(String fragname) implements Info {
        }

        /** A list item. */
        record ListItem(List<RenderNode> children) implements Info {
        }

        /** Superscript text. */
        record Sup(List<RenderNode> children) implements Info {
        }
    }

    /** The size estimate, or null if not yet calculated. */
    SizeEstimate sizeEstimate;
    /** What kind of node this is. */
    Info info;
    /** The style computed for the node. */
    ComputedStyle style;

    /** Create a node from the given info, with the default style. */
    static RenderNode of(Info info) {
        RenderNode out = new RenderNode();
        out.info = info;
        out.style = new ComputedStyle();
        return out;
    }

    /** Create a node from the given info and style. */
    static RenderNode styled(Info info, ComputedStyle style) {
        RenderNode out = new RenderNode();
        out.info = info;
        out.style = style;
        return out;
    }

    private RenderNode() {
    }

    /** Get the size estimate, which must have been calculated. */
    SizeEstimate getOrCalcSizeEstimate() {
        return sizeEstimate;
    }

    /** The size estimate of this node. */
    SizeEstimate sizeEstimate() {
        return sizeEstimate == null ? new SizeEstimate(0, 0, 0) : sizeEstimate;
    }

    /** The children of this node, or an empty list if it has none. */
    List<RenderNode> children() {
        if (info instanceof Info.Container c) {
            return c.children();
        }
        if (info instanceof Info.Link l) {
            return l.children();
        }
        if (info instanceof Info.Em c) {
            return c.children();
        }
        if (info instanceof Info.Strong c) {
            return c.children();
        }
        if (info instanceof Info.Strikeout c) {
            return c.children();
        }
        if (info instanceof Info.Code c) {
            return c.children();
        }
        if (info instanceof Info.Block c) {
            return c.children();
        }
        if (info instanceof Info.Header h) {
            return h.children();
        }
        if (info instanceof Info.Div c) {
            return c.children();
        }
        if (info instanceof Info.BlockQuote c) {
            return c.children();
        }
        if (info instanceof Info.Ul c) {
            return c.children();
        }
        if (info instanceof Info.Ol c) {
            return c.children();
        }
        if (info instanceof Info.Dl c) {
            return c.children();
        }
        if (info instanceof Info.Dt c) {
            return c.children();
        }
        if (info instanceof Info.Dd c) {
            return c.children();
        }
        if (info instanceof Info.ListItem c) {
            return c.children();
        }
        if (info instanceof Info.Sup c) {
            return c.children();
        }
        return new ArrayList<>();
    }

    /** Calculate the size of this node, recursing into its children. */
    SizeEstimate calcSizeEstimate(HtmlContext context, TextDecorator<?> decorator) {
        if (sizeEstimate != null) {
            return sizeEstimate;
        }
        SizeEstimate estimate;
        if (info instanceof Info.Text t) {
            estimate = textEstimate(t.text(), context, 0);
        } else if (info instanceof Info.Img img) {
            // The original adds the brackets of an image to the length before
            // capping the minimum width.
            estimate = textEstimate(img.title(), context, 2);
        } else if (info instanceof Info.Svg svg) {
            estimate = textEstimate(svg.title(), context, 0);
        } else if (info instanceof Info.Container
                || info instanceof Info.Em
                || info instanceof Info.Strong
                || info instanceof Info.Strikeout
                || info instanceof Info.Code
                || info instanceof Info.Block
                || info instanceof Info.Div
                || info instanceof Info.Dl
                || info instanceof Info.Dt
                || info instanceof Info.ListItem
                || info instanceof Info.Sup) {
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            for (RenderNode node : children()) {
                result = result.add(node.calcSizeEstimate(context, decorator));
            }
            estimate = result;
        } else if (info instanceof Info.Link link) {
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            for (RenderNode node : link.children()) {
                result = result.add(node.calcSizeEstimate(context, decorator));
            }
            estimate = result.add(new SizeEstimate(5, 5, 0));
        } else if (info instanceof Info.Dd || info instanceof Info.BlockQuote
                || info instanceof Info.Ul) {
            String prefix;
            if (info instanceof Info.Dd) {
                prefix = "  ";
            } else if (info instanceof Info.BlockQuote) {
                prefix = decorator.quotePrefix();
            } else {
                prefix = decorator.unorderedItemPrefix();
            }
            int prefixWidth = prefix.length();
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            for (RenderNode node : children()) {
                result = result.add(node.calcSizeEstimate(context, decorator));
            }
            result = result.addHor(new SizeEstimate(prefixWidth, prefixWidth, 0));
            estimate = new SizeEstimate(result.size(), result.minWidth(), prefixWidth);
        } else if (info instanceof Info.Ol ol) {
            int prefixSize = calcOlPrefixSize(ol.start(), ol.children().size(), decorator);
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            for (RenderNode node : ol.children()) {
                result = result.add(node.calcSizeEstimate(context, decorator));
            }
            result = result.addHor(new SizeEstimate(prefixSize, prefixSize, 0));
            estimate = new SizeEstimate(result.size(), result.minWidth(), prefixSize);
        } else if (info instanceof Info.Header header) {
            int prefixSize = decorator.headerPrefix(header.level()).length();
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            for (RenderNode node : header.children()) {
                result = result.add(node.calcSizeEstimate(context, decorator));
            }
            result = result.addHor(new SizeEstimate(prefixSize, prefixSize, 0));
            estimate = new SizeEstimate(result.size(), result.minWidth(), prefixSize);
        } else if (info instanceof Info.Break) {
            estimate = new SizeEstimate(1, 1, 0);
        } else if (info instanceof Info.Table table) {
            estimate = table.table().calcSizeEstimate(context);
        } else if (info instanceof Info.FragStart) {
            estimate = new SizeEstimate(0, 0, 0);
        } else {
            // TableRow, TableBody and TableCell only appear while rendering.
            throw new RustPanic("not yet implemented");
        }
        sizeEstimate = estimate;
        return estimate;
    }

    /** The size estimate of some text: whitespace counts as one column. */
    private static SizeEstimate textEstimate(String t, HtmlContext context, int extra) {
        int len = 0;
        boolean inWhitespace = false;
        String trimmed = trimCollapsibleWs(t);
        for (int i = 0; i < trimmed.length(); ) {
            int c = trimmed.codePointAt(i);
            i += Character.charCount(c);
            boolean isCollapsibleWs = !alwaysTakesSpace(c);
            if (!isCollapsibleWs) {
                len += Math.max(UnicodeWidth.charWidth(c), 0);
                if (inWhitespace) {
                    len += 1;
                }
            }
            inWhitespace = isCollapsibleWs;
        }
        // Add one for preceding whitespace, unless the node is otherwise empty.
        int first = t.isEmpty() ? -1 : t.codePointAt(0);
        if (first >= 0 && !alwaysTakesSpace(first)) {
            if (len > 0) {
                len += 1;
            }
        }
        len += extra;
        return new SizeEstimate(len, Math.min(len, context.minWrapWidth), 0);
    }

    /** Whether this character always takes space: non-whitespace and hard spaces. */
    static boolean alwaysTakesSpace(int c) {
        if (c == '\u00A0') {
            return true;
        }
        return !Text.isWhitespace(c);
    }

    /** Whether a word before this character is allowed to be broken. */
    static boolean isWordbreakPoint(int c) {
        if (c == '\u00A0') {
            return false;
        }
        if (c == '\u200B') {
            return true;
        }
        return Text.isWhitespace(c);
    }

    /** Trim leading and trailing whitespace except hard spaces. */
    static String trimCollapsibleWs(String s) {
        int start = 0;
        int end = s.length();
        while (start < end) {
            int c = s.codePointAt(start);
            if (!alwaysTakesSpace(c)) {
                start += Character.charCount(c);
            } else {
                break;
            }
        }
        while (end > start) {
            int c = s.codePointBefore(end);
            if (!alwaysTakesSpace(c)) {
                end -= Character.charCount(c);
            } else {
                break;
            }
        }
        return s.substring(start, end);
    }

    /**
     * Return true if this node is definitely empty.  This is used to quickly
     * remove links with no anchor text in most cases, but can't recurse.
     */
    boolean isShallowEmpty() {
        if (info instanceof Info.Text t) {
            return Text.trim(t.text()).isEmpty();
        }
        if (info instanceof Info.Img img) {
            return Text.trim(img.title()).isEmpty();
        }
        if (info instanceof Info.Svg svg) {
            return Text.trim(svg.title()).isEmpty();
        }
        if (info instanceof Info.Break) {
            return true;
        }
        if (info instanceof Info.Table) {
            return false;
        }
        if (info instanceof Info.TableBody || info instanceof Info.TableRow
                || info instanceof Info.TableCell) {
            return false;
        }
        if (info instanceof Info.FragStart) {
            return true;
        }
        return children().isEmpty();
    }

    /** The width of the widest ordered list item prefix for the given range. */
    static int calcOlPrefixSize(long start, int numItems, TextDecorator<?> decorator) {
        long minNumber = start;
        long maxNumber = start + numItems - 1;
        int prefixWidthMin = decorator.orderedItemPrefix(minNumber).length();
        int prefixWidthMax = decorator.orderedItemPrefix(maxNumber).length();
        return Math.max(prefixWidthMin, prefixWidthMax);
    }

    /** A rough size estimate for a node: its size, its minimum width and a prefix size. */
    record SizeEstimate(int size, int minWidth, int prefixSize) {
        /** Combine two estimates into one: add the sizes, take the larger min width. */
        SizeEstimate add(SizeEstimate other) {
            return new SizeEstimate(size + other.size, Math.max(minWidth, other.minWidth), 0);
        }

        /** Combine two estimates which need to be side by side. */
        SizeEstimate addHor(SizeEstimate other) {
            return new SizeEstimate(size + other.size, minWidth + other.minWidth, 0);
        }

        /** Combine two estimates, taking the maximum of each field. */
        SizeEstimate max(SizeEstimate other) {
            return new SizeEstimate(Math.max(size, other.size),
                    Math.max(minWidth, other.minWidth), 0);
        }
    }

    /** A cell of the render tree table. */
    static final class RenderTableCell {
        int colspan;
        int rowspan;
        final List<RenderNode> content;
        private SizeEstimate sizeEstimate;
        /** The actual width to use. */
        Integer colWidth;
        /** The x location. */
        Integer xPos;
        ComputedStyle style;
        boolean isDummy;

        RenderTableCell(int colspan, int rowspan, List<RenderNode> content,
                ComputedStyle style, boolean isDummy) {
            this.colspan = colspan;
            this.rowspan = rowspan;
            this.content = content;
            this.style = style;
            this.isDummy = isDummy;
        }

        /** Calculate or return the estimated size of the cell. */
        SizeEstimate getSizeEstimate() {
            if (sizeEstimate == null) {
                SizeEstimate result = new SizeEstimate(0, 0, 0);
                for (RenderNode node : content) {
                    result = result.add(node.sizeEstimate());
                }
                sizeEstimate = result;
            }
            return sizeEstimate;
        }

        /** A placeholder cell to cover a cell above with a larger rowspan. */
        static RenderTableCell dummy(int colspan) {
            RenderTableCell out = new RenderTableCell(colspan, 1, new ArrayList<>(),
                    new ComputedStyle(), true);
            out.sizeEstimate = new SizeEstimate(0, 0, 0);
            return out;
        }
    }

    /** A row of the render tree table. */
    static final class RenderTableRow {
        List<RenderTableCell> cells;
        List<Integer> colSizes;
        final ComputedStyle style;

        RenderTableRow(List<RenderTableCell> cells, List<Integer> colSizes,
                ComputedStyle style) {
            this.cells = cells;
            this.colSizes = colSizes;
            this.style = style;
        }

        /** Count the number of cells in the row, taking colspan into account. */
        int numCells() {
            int tot = 0;
            for (RenderTableCell cell : cells) {
                tot += Math.max(cell.colspan, 1);
            }
            return tot;
        }

        /**
         * Return the contained cells as render nodes, annotated with their
         * widths if available.  Skips cells with no width allocated.
         */
        List<RenderNode> intoCells(boolean vertical) {
            List<RenderNode> result = new ArrayList<>();
            int colno = 0;
            int xPos = 0;
            for (RenderTableCell cell : cells) {
                int colspan = cell.colspan;
                int colWidth;
                if (vertical) {
                    colWidth = colSizes.get(colno);
                } else {
                    int tot = 0;
                    for (int i = colno; i < colno + cell.colspan; i++) {
                        tot += colSizes.get(i);
                    }
                    colWidth = tot;
                }
                // Skip any zero-width columns
                if (colWidth > 0) {
                    int thisColWidth = colWidth + cell.colspan - 1;
                    cell.colWidth = thisColWidth;
                    cell.xPos = xPos;
                    xPos += thisColWidth + 1;
                    result.add(RenderNode.styled(new Info.TableCell(cell), cell.style));
                }
                colno += colspan;
            }
            return result;
        }
    }

    /** A representation of a table render tree with metadata. */
    static final class RenderTable {
        List<RenderTableRow> rows;
        final int numColumns;
        private SizeEstimate sizeEstimate;

        /**
         * Create a new table with the given rows, remapping the column ids to
         * the smallest values possible, so that a huge colspan does not lead
         * to a huge allocation.
         */
        RenderTable(List<RenderTableRow> rows) {
            // This will include 0 and the index after the last colspan.
            Set<Integer> colPositions = new TreeSet<>();
            // Cells with a rowspan > 1 from previous rows: (rows left, colpos, colspan).
            List<int[]> overhangCells = new ArrayList<>();
            List<int[]> nextOverhangCells = new ArrayList<>();
            colPositions.add(0);
            for (RenderTableRow row : rows) {
                int col = 0;
                List<RenderTableCell> newCells = new ArrayList<>();
                for (RenderTableCell cell : row.cells) {
                    while (!overhangCells.isEmpty()) {
                        int[] hanging = overhangCells.get(overhangCells.size() - 1);
                        if (hanging[1] <= col) {
                            newCells.add(RenderTableCell.dummy(hanging[2]));
                            col += hanging[2];
                            colPositions.add(col);
                            int[] used = overhangCells.remove(overhangCells.size() - 1);
                            if (used[0] > 1) {
                                used[0] -= 1;
                                nextOverhangCells.add(used);
                            }
                        } else {
                            break;
                        }
                    }
                    if (cell.rowspan > 1) {
                        nextOverhangCells.add(new int[] { cell.rowspan - 1, col, cell.colspan });
                    }
                    col += cell.colspan;
                    colPositions.add(col);
                    newCells.add(cell);
                }
                // Handle remaining overhanging cells
                while (!overhangCells.isEmpty()) {
                    int[] hanging = overhangCells.remove(overhangCells.size() - 1);
                    newCells.add(RenderTableCell.dummy(hanging[2]));
                    col += hanging[2];
                    colPositions.add(col);
                    if (hanging[0] > 1) {
                        hanging[0] -= 1;
                        nextOverhangCells.add(hanging);
                    }
                }
                row.cells = newCells;
                // The overhangs are kept in reverse order, so that they can
                // be popped off from the leftmost column.
                java.util.Collections.reverse(nextOverhangCells);
                overhangCells = nextOverhangCells;
                nextOverhangCells = new ArrayList<>();
            }
            // Add new rows for any overhanging cells below the bottom
            while (!overhangCells.isEmpty()) {
                List<RenderTableCell> newCells = new ArrayList<>();
                // Once we're past the end of the main rows, we can coalesce
                // overhang rows.
                int rowIncrement = Integer.MAX_VALUE;
                for (int[] cell : overhangCells) {
                    rowIncrement = Math.min(rowIncrement, cell[0]);
                }
                if (rowIncrement == Integer.MAX_VALUE) {
                    rowIncrement = 1;
                }
                List<int[]> remaining = new ArrayList<>();
                while (!overhangCells.isEmpty()) {
                    int[] hanging = overhangCells.remove(overhangCells.size() - 1);
                    newCells.add(RenderTableCell.dummy(hanging[2]));
                    if (hanging[0] > rowIncrement) {
                        hanging[0] -= rowIncrement;
                        remaining.add(hanging);
                    }
                }
                rows.add(new RenderTableRow(newCells, null, new ComputedStyle()));
                java.util.Collections.reverse(remaining);
                overhangCells = remaining;
            }

            Map<Integer, Integer> colmap = new HashMap<>();
            int idx = 0;
            for (int pos : colPositions) {
                colmap.put(pos, idx++);
            }

            for (RenderTableRow row : rows) {
                int pos = 0;
                int mappedPos = 0;
                for (RenderTableCell cell : row.cells) {
                    int nextpos = pos + Math.max(cell.colspan, 1);
                    Integer nextMappedPos = colmap.get(nextpos);
                    if (nextMappedPos == null) {
                        throw new RustPanic("called `Option::unwrap()` on a `None` value");
                    }
                    cell.colspan = nextMappedPos - mappedPos;
                    pos = nextpos;
                    mappedPos = nextMappedPos;
                }
            }

            int numColumns = 0;
            for (RenderTableRow row : rows) {
                numColumns = Math.max(numColumns, row.numCells());
            }
            this.rows = rows;
            this.numColumns = numColumns;
        }

        /** Consume this and return the children as render nodes. */
        List<RenderNode> intoRows(List<Integer> colSizes, boolean vert) {
            List<RenderNode> out = new ArrayList<>();
            for (RenderTableRow row : rows) {
                row.colSizes = new ArrayList<>(colSizes);
                out.add(RenderNode.styled(new Info.TableRow(row, vert), row.style));
            }
            return out;
        }

        /** The size estimate of the table. */
        SizeEstimate calcSizeEstimate(HtmlContext context) {
            if (numColumns == 0) {
                SizeEstimate result = new SizeEstimate(0, 0, 0);
                sizeEstimate = result;
                return result;
            }
            List<SizeEstimate> sizes = new ArrayList<>();
            for (int i = 0; i < numColumns; i++) {
                sizes.add(new SizeEstimate(0, 0, 0));
            }
            // For now, a simple estimate based on adding up sub-parts.
            for (RenderTableRow row : rows) {
                int colno = 0;
                for (RenderTableCell cell : row.cells) {
                    SizeEstimate cellsize = cell.getSizeEstimate();
                    int div = Math.max(cell.colspan, 1);
                    for (int colnum = 0; colnum < cell.colspan; colnum++) {
                        SizeEstimate s = sizes.get(colno + colnum);
                        int size = s.size() + cellsize.size() / div;
                        int minWidth = Math.max(s.minWidth(), cellsize.minWidth() / div);
                        sizes.set(colno + colnum, new SizeEstimate(size, minWidth, 0));
                    }
                    colno += cell.colspan;
                }
            }
            int size = 0;
            int minWidth = 0;
            for (SizeEstimate s : sizes) {
                size += s.size();
                minWidth += s.minWidth();
            }
            size += Math.max(numColumns - 1, 0);
            minWidth += numColumns - 1;
            SizeEstimate result = new SizeEstimate(size, minWidth, 0);
            sizeEstimate = result;
            return result;
        }
    }
}
