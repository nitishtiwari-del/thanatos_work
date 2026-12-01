// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

import org.html2text.render.SubRenderer;
import org.html2text.render.TextDecorator;
import org.html2text.render.TextRenderer;

/**
 * The render tree to text renderer: the size estimating pass and the
 * recursive rendering pass of the original.
 */
public final class RenderTreeRenderer {
    private RenderTreeRenderer() {
    }

    /**
     * The result of rendering one node, as the original's
     * {@code Option<SubRenderer>}: a node with a subrenderer (a table cell),
     * or a node without one.
     */
    private record RenderResult<A>(SubRenderer<A> sub) {
        /** A node which rendered without a subrenderer. */
        static <A> RenderResult<A> none() {
            return new RenderResult<>(null);
        }

        /** A node which rendered a subrenderer. */
        static <A> RenderResult<A> of(SubRenderer<A> sub) {
            return new RenderResult<>(sub);
        }
    }

    /** Keep track of what style state has been applied to a renderer, so we can undo it. */
    private static final class PushedStyleInfo {
        private boolean colour;
        private boolean bgcolour;
        private boolean whiteSpace;
        private boolean preformat;

        private static <A> PushedStyleInfo apply(TextRenderer<A> render, ComputedStyle style) {
            PushedStyleInfo result = new PushedStyleInfo();
            Colour col = style.colour.val();
            if (col != null) {
                render.top().pushColour(col);
                result.colour = true;
            }
            Colour bgcol = style.bgColour.val();
            if (bgcol != null) {
                render.top().pushBgcolour(bgcol);
                result.bgcolour = true;
            }
            WhiteSpace ws = style.whiteSpace.val();
            if (ws == WhiteSpace.PRE || ws == WhiteSpace.PRE_WRAP) {
                render.top().pushWs(ws);
                result.whiteSpace = true;
            }
            if (style.internalPre) {
                render.top().pushPreformat();
                result.preformat = true;
            }
            return result;
        }

        private <A> void unwind(TextRenderer<A> renderer) {
            if (bgcolour) {
                renderer.top().popBgcolour();
            }
            if (colour) {
                renderer.top().popColour();
            }
            if (whiteSpace) {
                renderer.top().popWs();
            }
            if (preformat) {
                renderer.top().popPreformat();
            }
        }
    }

    /** Render a tree to lines, using the given renderer and decorator. */
    public static <A> SubRenderer<A> renderTreeToString(HtmlContext context,
            SubRenderer<A> renderer, TextDecorator<A> decorator, RenderNode tree)
            throws Html2TextError {
        // Phase 1: get size estimates.
        TreeMapReduce.treeMapReduce(context, tree, (ctx, node) ->
                precalcSizeEstimate(node, ctx, decorator));
        // Phase 2: actually render.
        TextRenderer<A> textRenderer = new TextRenderer<>(renderer);
        TreeMapReduce.treeMapReduce(textRenderer, tree, (r, node) ->
                doRenderNode(r, node));
        SubRenderer<A> finalRenderer = textRenderer.intoInner();
        List<String> links = textRenderer.links;
        List<org.html2text.render.TaggedLine<A>> lines = finalRenderer.finalise(links);
        // And add the links.
        if (!lines.isEmpty()) {
            finalRenderer.startBlock();
            finalRenderer.fmtLinks(lines);
        }
        return finalRenderer;
    }

    /** Calculate the size estimates of a subtree, children first. */
    private static <A> TreeMapReduce.TreeMapResult<HtmlContext, RenderNode, SubRenderer<A>> precalcSizeEstimate(
            RenderNode node, HtmlContext context, TextDecorator<A> decorator)
            throws Html2TextError {
        if (node.hasSizeEstimate()) {
            return TreeMapReduce.TreeMapResult.nothing();
        }
        switch (node.kind) {
            case TEXT:
            case IMG:
            case SVG:
            case BREAK:
            case FRAG_START:
                node.calcSizeEstimate(context, decorator);
                return TreeMapReduce.TreeMapResult.nothing();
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
            case UL:
            case OL:
            case DL:
            case DT:
            case DD:
            case SUP:
            case HEADER:
                return TreeMapReduce.TreeMapResult.pending(node.children, (ctx, cs) -> {
                    node.calcSizeEstimate(ctx, decorator);
                    return null;
                });
            case TABLE: {
                List<RenderNode> children = new ArrayList<>();
                for (RenderTable.Row row : node.table.rows) {
                    for (RenderTable.Cell cell : row.cells) {
                        children.addAll(cell.content);
                    }
                }
                return TreeMapReduce.TreeMapResult.pending(children, (ctx, cs) -> {
                    node.calcSizeEstimate(ctx, decorator);
                    return null;
                });
            }
            case TABLE_ROW:
            case TABLE_BODY:
            case TABLE_CELL:
            default:
                throw RustPanic.of("not implemented");
        }
    }

    /** Render one node of the render tree. */
    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> doRenderNode(
            TextRenderer<A> renderer, RenderNode tree) throws Html2TextError {
        SizeEstimate sizeEstimate = tree.hasSizeEstimate() ? tree.getSizeEstimate()
                : new SizeEstimate();
        PushedStyleInfo pushedStyle = PushedStyleInfo.apply(renderer, tree.style);

        switch (tree.kind) {
            case TEXT:
                renderer.top().addInlineText(tree.text);
                pushedStyle.unwind(renderer);
                return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
            case CONTAINER:
                return pending2(tree.children, (r, cs) -> {
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case LINK:
                renderer.startLink(tree.target);
                return pending2(tree.children, (r, cs) -> {
                    r.endLink();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case EM:
                renderer.top().startEmphasis();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endEmphasis();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case STRONG:
                renderer.top().startStrong();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endStrong();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case STRIKEOUT:
                renderer.top().startStrikeout();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endStrikeout();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case CODE:
                renderer.top().startCode();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endCode();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case IMG:
                renderer.top().addImage(tree.target, tree.text);
                pushedStyle.unwind(renderer);
                return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
            case SVG:
                renderer.top().addImage("", tree.text);
                pushedStyle.unwind(renderer);
                return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
            case BLOCK:
            case LIST_ITEM:
                renderer.top().startBlock();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endBlock();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case HEADER: {
                final String prefix = renderer.top().headerPrefix(tree.number);
                final long prefixSize = sizeEstimate.prefixSize;
                final long minWidth = sizeEstimate.minWidth;
                final long innerWidth = USize.saturatingSub(minWidth, prefixSize);
                renderer.push(renderer.top().newSubRenderer(
                        renderer.top().widthMinus(prefixSize, innerWidth)));
                return pending2(tree.children, (r, cs) -> {
                    SubRenderer<A> subBuilder = r.pop();
                    r.top().startBlock();
                    r.top().appendSubrender(subBuilder, repeat(prefix));
                    r.top().endBlock();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            }
            case DIV:
                renderer.top().newLine();
                return pending2(tree.children, (r, cs) -> {
                    r.top().newLine();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case BLOCKQUOTE: {
                final String prefix = renderer.top().quotePrefix();
                final long innerWidth = sizeEstimate.minWidth - prefix.length();
                renderer.push(renderer.top().newSubRenderer(
                        renderer.top().widthMinus(prefix.length(), innerWidth)));
                return pending2(tree.children, (r, cs) -> {
                    SubRenderer<A> subBuilder = r.pop();
                    r.top().startBlock();
                    r.top().appendSubrender(subBuilder, repeat(prefix));
                    r.top().endBlock();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            }
            case UL: {
                final String prefix = renderer.top().unorderedItemPrefix();
                final long prefixLen = prefix.length();
                return TreeMapReduce.TreeMapResult.pending(tree.children, (r, cs) -> {
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                }, (r, node) -> {
                    long innerWidth = sizeEstimate.minWidth - prefixLen;
                    r.push(r.top().newSubRenderer(
                            r.top().widthMinus(prefixLen, innerWidth)));
                }, (r, result) -> {
                    SubRenderer<A> subBuilder = r.pop();
                    String indent = " ".repeat(prefix.length());
                    r.top().appendSubrender(subBuilder, chainOnce(prefix, repeat(indent)));
                });
            }
            case SUP: {
                String digitstr = supDigits(tree.children);
                if (digitstr != null) {
                    renderer.top().addInlineText(digitstr);
                    pushedStyle.unwind(renderer);
                    return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
                }
                renderer.top().startSuperscript();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endSuperscript();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            }
            case OL: {
                final long start = tree.number;
                int numItems = tree.children.size();
                long minNumber = start;
                long maxNumber = start + numItems - 1;
                long prefixWidthMin = renderer.top().orderedItemPrefix(minNumber).length();
                long prefixWidthMax = renderer.top().orderedItemPrefix(maxNumber).length();
                final long prefixWidth = USize.max(prefixWidthMin, prefixWidthMax);
                final String prefixn = " ".repeat((int) prefixWidth);
                final long[] i = new long[] {start};
                return TreeMapReduce.TreeMapResult.pending(tree.children, (r, cs) -> {
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                }, (r, node) -> {
                    long innerMin = sizeEstimate.minWidth - sizeEstimate.prefixSize;
                    r.push(r.top().newSubRenderer(
                            r.top().widthMinus(prefixWidth, innerMin)));
                }, (r, result) -> {
                    SubRenderer<A> subBuilder = r.pop();
                    String prefix1 = r.top().orderedItemPrefix(i[0]);
                    prefix1 = padTo(prefix1, prefixWidth);
                    r.top().appendSubrender(subBuilder, chainOnce(prefix1, repeat(prefixn)));
                    i[0] += 1;
                });
            }
            case DL:
                renderer.top().startBlock();
                return pending2(tree.children, (r, cs) -> {
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case DT:
                renderer.top().newLine();
                renderer.top().startEmphasis();
                return pending2(tree.children, (r, cs) -> {
                    r.top().endEmphasis();
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            case DD: {
                final long innerMin = sizeEstimate.minWidth - 2;
                renderer.push(renderer.top().newSubRenderer(
                        renderer.top().widthMinus(2, innerMin)));
                return pending2(tree.children, (r, cs) -> {
                    SubRenderer<A> subBuilder = r.pop();
                    r.top().appendSubrender(subBuilder, repeat("  "));
                    pushedStyle.unwind(r);
                    return RenderResult.none();
                });
            }
            case BREAK:
                renderer.top().newLineHard();
                pushedStyle.unwind(renderer);
                return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
            case TABLE:
                return renderTableTree(renderer, tree.table);
            case TABLE_ROW:
                if (tree.flag) {
                    return renderTableRowVert(renderer, tree.tableRow, pushedStyle);
                }
                return renderTableRow(renderer, tree.tableRow, pushedStyle);
            case TABLE_BODY:
                throw RustPanic.unimplemented("Unexpected TableBody while rendering");
            case TABLE_CELL:
                return renderTableCell(renderer, tree.tableCell, pushedStyle);
            case FRAG_START:
                renderer.top().recordFragStart(tree.text);
                pushedStyle.unwind(renderer);
                return TreeMapReduce.TreeMapResult.finished(RenderResult.none());
            default:
                throw RustPanic.unreachable();
        }
    }

    /**
     * Special case for digit-only superscripts: replace the digits with
     * superscript characters.
     */
    private static String supDigits(List<RenderNode> children) {
        if (children.size() != 1) {
            return null;
        }
        RenderNode node = children.get(0);
        if (node.kind != RenderNode.Kind.TEXT) {
            return null;
        }
        String s = node.text;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
        }
        char[] superscripts = {'⁰', '¹', '²', '³', '⁴', '⁵', '⁶', '⁷', '⁸', '⁹'};
        StringBuilder result = new StringBuilder();
        for (int i = 0; i < s.length(); i++) {
            result.append(superscripts[s.charAt(i) - '0']);
        }
        return result.toString();
    }

    /** Render a table. */
    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> renderTableTree(
            TextRenderer<A> renderer, RenderTable table) throws Html2TextError {
        // Now lay out the table.
        long numColumns = table.numColumns;

        // Heuristic: scale the column widths according to how much content there is.
        List<SizeEstimate> colSizes = new ArrayList<>();
        for (long i = 0; i < numColumns; i++) {
            colSizes.add(new SizeEstimate());
        }
        for (RenderTable.Row row : table.rows()) {
            long colno = 0;
            for (RenderTable.Cell cell : row.cells) {
                SizeEstimate estimate = cell.getSizeEstimate().copy();
                // If the cell has a colspan>1, then spread its size between the
                // columns.
                estimate.size = RenderTable.div(estimate.size, cell.colspan);
                estimate.minWidth = RenderTable.div(estimate.minWidth, cell.colspan);
                for (long i = 0; i < cell.colspan; i++) {
                    int idx = (int) (colno + i);
                    if (idx >= colSizes.size()) {
                        throw RustPanic.of("index out of bounds: the len is "
                                + colSizes.size() + " but the index is " + idx);
                    }
                    colSizes.set(idx, colSizes.get(idx).max(estimate));
                }
                colno += cell.colspan;
            }
        }
        long totSize = 0;
        for (SizeEstimate est : colSizes) {
            totSize += est.size;
        }
        long minSize = 0;
        for (SizeEstimate est : colSizes) {
            minSize += est.minWidth;
        }
        minSize += USize.saturatingSub(colSizes.size(), 1);
        long width = renderer.top().width();

        boolean vertRow = renderer.top().options.raw || USize.gt(minSize, width) || width == 0;

        List<Long> colWidths = new ArrayList<>();
        if (!vertRow) {
            for (SizeEstimate sz : colSizes) {
                if (sz.size == 0) {
                    colWidths.add(0L);
                } else if (USize.le(USize.divideUnsigned(USize.MAX_VALUE, width), sz.size)) {
                    // The provided width is too large to multiply by width,
                    // so do it the other way around.
                    colWidths.add(USize.min(sz.size, USize.max(
                            checkedMul(checkedDiv(width, totSize), sz.size), sz.minWidth)));
                } else {
                    colWidths.add(USize.min(sz.size, USize.max(
                            checkedDiv(checkedMul(sz.size, width), totSize), sz.minWidth)));
                }
            }
        } else {
            for (int i = 0; i < colSizes.size(); i++) {
                colWidths.add(width);
            }
        }

        if (!vertRow) {
            int numCols = colWidths.size();
            if (numCols > 0) {
                while (true) {
                    long curWidth = 0;
                    for (long w : colWidths) {
                        curWidth += w;
                    }
                    curWidth += numCols - 1;
                    if (USize.le(curWidth, width)) {
                        break;
                    }
                    // Find the column to take a column from: the one with the
                    // largest (width - min_width, width, MAX - colno) key, as
                    // the original's max_by_key (the last maximum).
                    int best = -1;
                    long bestKey0 = 0;
                    long bestKey1 = 0;
                    long bestKey2 = 0;
                    for (int colno = 0; colno < numCols; colno++) {
                        long w = colWidths.get(colno);
                        long key0 = USize.saturatingSub(w, colSizes.get(colno).minWidth);
                        long key2 = USize.MAX_VALUE - colno;
                        boolean take = best < 0 || USize.gt(key0, bestKey0)
                                || (key0 == bestKey0 && (USize.gt(w, bestKey1)
                                || (w == bestKey1 && USize.gt(key2, bestKey2))));
                        if (take) {
                            best = colno;
                            bestKey0 = key0;
                            bestKey1 = w;
                            bestKey2 = key2;
                        }
                    }
                    colWidths.set(best, colWidths.get(best) - 1);
                }
            }
        }

        long tableWidth;
        if (vertRow) {
            tableWidth = width;
        } else {
            long sum = 0;
            for (long w : colWidths) {
                sum += w;
            }
            long nonzero = 0;
            for (long w : colWidths) {
                if (USize.gt(w, 0)) {
                    nonzero += 1;
                }
            }
            tableWidth = sum + USize.saturatingSub(nonzero, 1);
        }

        renderer.top().startTable();
        renderer.tableDepth += 1;

        if (renderer.top().options.fenceTables && renderer.tableDepth == 1) {
            renderer.top().addInlineText("```");
        }

        if (tableWidth != 0 && renderer.top().options.drawBorders) {
            renderer.top().addHorizontalBorderWidth(tableWidth);
        }

        return TreeMapReduce.TreeMapResult.pending(table.intoRows(colWidths, vertRow),
                (r, cs) -> {
                    if (r.top().options.fenceTables && r.tableDepth == 1) {
                        r.top().addInlineText("```");
                    }
                    r.tableDepth -= 1;
                    return RenderResult.none();
                });
    }

    /** Multiply as Rust does: wrapping, in the reference's release build. */
    private static long checkedMul(long a, long b) {
        return a * b;
    }

    /** Divide as Rust does, panicking on a zero divisor. */
    private static long checkedDiv(long value, long divisor) {
        if (divisor == 0) {
            throw RustPanic.of("attempt to divide by zero");
        }
        return value / divisor;
    }

    /** Render one row of a table. */
    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> renderTableRow(
            TextRenderer<A> renderer, RenderTable.Row row, PushedStyleInfo pushedStyle)
            throws Html2TextError {
        List<Long> rowspans = new ArrayList<>();
        boolean anyOverhang = false;
        for (RenderTable.Cell cell : row.cells) {
            rowspans.add(cell.rowspan);
            if (cell.isDummy) {
                anyOverhang = true;
            }
        }
        final boolean haveOverhang = anyOverhang;
        return TreeMapReduce.TreeMapResult.pending(row.intoCells(false), (r, children) -> {
            List<SubRenderer<A>> cells = new ArrayList<>();
            for (RenderResult<A> child : children) {
                if (child.sub() == null) {
                    throw RustPanic.of("called `Option::unwrap()` on a `None` value");
                }
                cells.add(child.sub());
            }
            boolean anyContent = haveOverhang;
            if (!anyContent) {
                for (SubRenderer<A> c : cells) {
                    if (!c.isEmpty()) {
                        anyContent = true;
                        break;
                    }
                }
            }
            if (anyContent) {
                List<SubRenderer.Column<A>> columns = new ArrayList<>();
                for (int i = 0; i < cells.size(); i++) {
                    columns.add(new SubRenderer.Column<>(cells.get(i), rowspans.get(i)));
                }
                r.top().appendColumnsWithBorders(columns, true);
            }
            pushedStyle.unwind(r);
            return RenderResult.none();
        }, (r, node) -> {
            if (node.kind == RenderNode.Kind.TABLE_CELL) {
                r.push(r.top().newSubRenderer(node.tableCell.colWidth));
            } else {
                throw RustPanic.of("explicit panic");
            }
        }, (r, result) -> {
        });
    }

    /** Render one row of a table, cells stacked vertically. */
    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> renderTableRowVert(
            TextRenderer<A> renderer, RenderTable.Row row, PushedStyleInfo pushedStyle)
            throws Html2TextError {
        return TreeMapReduce.TreeMapResult.pending(row.intoCells(true), (r, children) -> {
            List<SubRenderer<A>> cells = new ArrayList<>();
            for (RenderResult<A> child : children) {
                if (child.sub() == null) {
                    throw RustPanic.of("called `Option::unwrap()` on a `None` value");
                }
                cells.add(child.sub());
            }
            r.top().appendVertRow(cells);
            pushedStyle.unwind(r);
            return RenderResult.none();
        }, (r, node) -> {
            if (node.kind == RenderNode.Kind.TABLE_CELL) {
                r.push(r.top().newSubRenderer(node.tableCell.colWidth));
            } else {
                throw Html2TextError.fail();
            }
        }, (r, result) -> {
        });
    }

    /** Render a single table cell. */
    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> renderTableCell(
            TextRenderer<A> renderer, RenderTable.Cell cell, PushedStyleInfo pushedStyle)
            throws Html2TextError {
        return pending2(cell.content, (r, cs) -> {
            pushedStyle.unwind(r);
            SubRenderer<A> subBuilder = r.pop();
            return RenderResult.of(subBuilder);
        });
    }

    private static <A> TreeMapReduce.TreeMapResult<TextRenderer<A>, RenderNode, RenderResult<A>> pending2(
            List<RenderNode> children,
            PendingCons<A> f) {
        return TreeMapReduce.TreeMapResult.pending(children, (renderer, cs) ->
                f.apply(renderer, cs));
    }

    /** A deferred constructor of the render result. */
    @FunctionalInterface
    private interface PendingCons<A> {
        /** Combine the children's results. */
        RenderResult<A> apply(TextRenderer<A> renderer, List<RenderResult<A>> children)
                throws Html2TextError;
    }

    /** An iterator which repeats a string forever. */
    private static Iterator<String> repeat(String s) {
        return new Iterator<String>() {
            @Override
            public boolean hasNext() {
                return true;
            }

            @Override
            public String next() {
                return s;
            }
        };
    }

    /** An iterator which yields one string then repeats another forever. */
    private static Iterator<String> chainOnce(String first, Iterator<String> rest) {
        return new Iterator<String>() {
            private boolean firstDone;

            @Override
            public boolean hasNext() {
                return true;
            }

            @Override
            public String next() {
                if (!firstDone) {
                    firstDone = true;
                    return first;
                }
                return rest.next();
            }
        };
    }

    /** Left-align a string, padding it with spaces to the given width. */
    private static String padTo(String s, long width) {
        if (s.length() >= width) {
            return s;
        }
        return s + " ".repeat((int) (width - s.length()));
    }
}
