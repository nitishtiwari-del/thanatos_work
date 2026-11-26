// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;
import java.util.Optional;

import html2text.Html2TextException;
import html2text.Panic;
import html2text.Usize;
import html2text.WhiteSpace;
import html2text.css.ComputedStyle;
import html2text.render.Annotation;
import html2text.render.SubRenderer;
import html2text.render.TaggedLine;
import html2text.render.TextDecorator;
import html2text.render.TextRenderer;
import html2text.tree.TreeMapReduce.Step;

/** Rendering of a render tree into text. */
public final class TreeRenderer {

    private static final char[] SUPERSCRIPTS = {
        '\u2070', '\u00b9', '\u00b2', '\u00b3', '\u2074',
        '\u2075', '\u2076', '\u2077', '\u2078', '\u2079',
    };

    private TreeRenderer() {
    }

    /**
     * Renders a tree into a renderer.
     *
     * @param context the context the document is rendered in
     * @param renderer the renderer to render into
     * @param decorator a decorator used to measure prefixes
     * @param tree the tree to render
     * @return the renderer with the rendered document
     * @throws Html2TextException if the document cannot be rendered
     */
    public static SubRenderer renderTreeToString(HtmlContext context, SubRenderer renderer,
            TextDecorator decorator, RenderNode tree) throws Html2TextException {
        // Phase 1: get size estimates.
        TreeMapReduce.<RenderNode, Object>run(tree,
                node -> precalcSizeEstimate(node, context, decorator));
        // Phase 2: actually render.
        TextRenderer textRenderer = new TextRenderer(renderer);
        TreeMapReduce.<RenderNode, Optional<SubRenderer>>run(tree,
                node -> doRenderNode(textRenderer, node));
        SubRenderer result = textRenderer.intoInner();
        List<TaggedLine<Annotation>> lines = result.finalise(textRenderer.links());
        // And add the links.
        if (!lines.isEmpty()) {
            result.startBlock();
            result.formatLinks(lines);
        }
        return result;
    }

    private static Step<RenderNode, Object> precalcSizeEstimate(RenderNode node,
            HtmlContext context, TextDecorator decorator) {
        if (node.hasSizeEstimate()) {
            return TreeMapReduce.nothing();
        }
        RenderNodeInfo info = node.info();
        List<RenderNode> children;
        if (info instanceof RenderNodeInfo.Table table) {
            // Collect all the indirect children which are render nodes.
            children = new ArrayList<>();
            for (RenderTableRow row : table.table().rows()) {
                for (RenderTableCell cell : row.cells()) {
                    children.addAll(cell.content());
                }
            }
        } else if (info instanceof RenderNodeInfo.TableRow
                || info instanceof RenderNodeInfo.TableBody
                || info instanceof RenderNodeInfo.TableCell) {
            throw new Panic("not implemented");
        } else {
            children = info.children();
            if (children == null) {
                // A leaf node: text, an image, a break or a fragment marker.
                node.calcSizeEstimate(context, decorator);
                return TreeMapReduce.nothing();
            }
        }
        return new Step.Pending<>(children, results -> {
            node.calcSizeEstimate(context, decorator);
            return null;
        }, null, null);
    }

    /** Keeps track of what style state has been applied to a renderer so that it can be undone. */
    private record PushedStyle(boolean colour, boolean bgColour, boolean whiteSpace,
            boolean preformat) {

        static PushedStyle apply(TextRenderer renderer, ComputedStyle style) {
            boolean colour = false;
            boolean bgColour = false;
            boolean whiteSpace = false;
            boolean preformat = false;
            if (style.colour().value() != null) {
                renderer.current().pushColour(style.colour().value());
                colour = true;
            }
            if (style.bgColour().value() != null) {
                renderer.current().pushBgColour(style.bgColour().value());
                bgColour = true;
            }
            WhiteSpace mode = style.whiteSpace().value();
            if (mode == WhiteSpace.PRE || mode == WhiteSpace.PRE_WRAP) {
                renderer.current().pushWhiteSpace(mode);
                whiteSpace = true;
            }
            if (style.internalPre()) {
                renderer.current().pushPreformat();
                preformat = true;
            }
            return new PushedStyle(colour, bgColour, whiteSpace, preformat);
        }

        void unwind(TextRenderer renderer) {
            if (bgColour) {
                renderer.current().popBgColour();
            }
            if (colour) {
                renderer.current().popColour();
            }
            if (whiteSpace) {
                renderer.current().popWhiteSpace();
            }
            if (preformat) {
                renderer.current().popPreformat();
            }
        }
    }

    private static Step<RenderNode, Optional<SubRenderer>> doRenderNode(TextRenderer renderer,
            RenderNode tree) throws Html2TextException {
        SizeEstimate sizeEstimate = tree.sizeEstimateOrZero();
        PushedStyle pushedStyle = PushedStyle.apply(renderer, tree.style());
        SubRenderer current = renderer.current();

        return switch (tree.info()) {
            case RenderNodeInfo.Text text -> {
                current.addInlineText(text.text());
                pushedStyle.unwind(renderer);
                yield finished();
            }
            case RenderNodeInfo.Container container ->
                    pending(container.children(), () -> pushedStyle.unwind(renderer));
            case RenderNodeInfo.Link link -> {
                renderer.startLink(link.target());
                yield pending(link.children(), () -> {
                    renderer.endLink();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Em em -> {
                current.startEmphasis();
                yield pending(em.children(), () -> {
                    renderer.current().endEmphasis();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Strong strong -> {
                current.startStrong();
                yield pending(strong.children(), () -> {
                    renderer.current().endStrong();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Strikeout strikeout -> {
                current.startStrikeout();
                yield pending(strikeout.children(), () -> {
                    renderer.current().endStrikeout();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Code code -> {
                current.startCode();
                yield pending(code.children(), () -> {
                    renderer.current().endCode();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Img img -> {
                current.addImage(img.src(), img.title());
                pushedStyle.unwind(renderer);
                yield finished();
            }
            case RenderNodeInfo.Svg svg -> {
                current.addImage("", svg.title());
                pushedStyle.unwind(renderer);
                yield finished();
            }
            case RenderNodeInfo.Block block -> {
                current.startBlock();
                yield pending(block.children(), () -> {
                    renderer.current().endBlock();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.ListItem item -> {
                current.startBlock();
                yield pending(item.children(), () -> {
                    renderer.current().endBlock();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Header header -> {
                String prefix = current.headerPrefix(header.level());
                long prefixSize = sizeEstimate.prefixSize();
                long innerWidth = Usize.saturatingSub(sizeEstimate.minWidth(), prefixSize);
                SubRenderer sub = current.newSubRenderer(
                        current.widthMinus(prefixSize, innerWidth));
                renderer.push(sub);
                yield pending(header.children(), () -> {
                    SubRenderer done = renderer.pop();
                    renderer.current().startBlock();
                    renderer.current().appendSubrender(done, repeat(prefix));
                    renderer.current().endBlock();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Div div -> {
                current.newLine();
                yield pending(div.children(), () -> {
                    renderer.current().newLine();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.BlockQuote quote -> {
                String prefix = current.quotePrefix();
                long innerWidth = sizeEstimate.minWidth() - prefix.length();
                SubRenderer sub = current.newSubRenderer(
                        current.widthMinus(prefix.length(), innerWidth));
                renderer.push(sub);
                yield pending(quote.children(), () -> {
                    SubRenderer done = renderer.pop();
                    renderer.current().startBlock();
                    renderer.current().appendSubrender(done, repeat(prefix));
                    renderer.current().endBlock();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Ul ul -> {
                String prefix = current.unorderedItemPrefix();
                long prefixLength = prefix.length();
                String indent = " ".repeat(prefix.length());
                yield new Step.Pending<>(ul.children(), results -> {
                    pushedStyle.unwind(renderer);
                    return Optional.empty();
                }, child -> {
                    long innerWidth = sizeEstimate.minWidth() - prefixLength;
                    renderer.push(renderer.current().newSubRenderer(
                            renderer.current().widthMinus(prefixLength, innerWidth)));
                }, result -> {
                    SubRenderer done = renderer.pop();
                    renderer.current().appendSubrender(done, onceThenRepeat(prefix, indent));
                });
            }
            case RenderNodeInfo.Ol ol -> {
                long numItems = ol.children().size();
                // The prefix width could be at either end if the start is negative.
                long prefixWidthMin = current.orderedItemPrefix(ol.start()).length();
                long prefixWidthMax =
                        current.orderedItemPrefix(ol.start() + numItems - 1).length();
                long prefixWidth = Usize.max(prefixWidthMin, prefixWidthMax);
                String prefixRest = padRight("", prefixWidth);
                long[] index = {ol.start()};
                yield new Step.Pending<>(ol.children(), results -> {
                    pushedStyle.unwind(renderer);
                    return Optional.empty();
                }, child -> {
                    long innerMin = sizeEstimate.minWidth() - sizeEstimate.prefixSize();
                    renderer.push(renderer.current().newSubRenderer(
                            renderer.current().widthMinus(prefixWidth, innerMin)));
                }, result -> {
                    SubRenderer done = renderer.pop();
                    String prefixFirst = padRight(
                            renderer.current().orderedItemPrefix(index[0]), prefixWidth);
                    renderer.current().appendSubrender(done,
                            onceThenRepeat(prefixFirst, prefixRest));
                    index[0] = index[0] + 1;
                });
            }
            case RenderNodeInfo.Dl dl -> {
                current.startBlock();
                yield new Step.Pending<>(dl.children(), results -> {
                    pushedStyle.unwind(renderer);
                    return Optional.empty();
                }, null, null);
            }
            case RenderNodeInfo.Dt dt -> {
                current.newLine();
                current.startEmphasis();
                yield pending(dt.children(), () -> {
                    renderer.current().endEmphasis();
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Dd dd -> {
                long innerMin = sizeEstimate.minWidth() - 2;
                renderer.push(current.newSubRenderer(current.widthMinus(2, innerMin)));
                yield pending(dd.children(), () -> {
                    SubRenderer done = renderer.pop();
                    renderer.current().appendSubrender(done, repeat("  "));
                    pushedStyle.unwind(renderer);
                });
            }
            case RenderNodeInfo.Break unused -> {
                current.newLineHard();
                pushedStyle.unwind(renderer);
                yield finished();
            }
            case RenderNodeInfo.Table table -> renderTableTree(renderer, table.table());
            case RenderNodeInfo.TableRow row -> row.vertical()
                    ? renderTableRowVert(row.row(), renderer, pushedStyle)
                    : renderTableRow(row.row(), renderer, pushedStyle);
            case RenderNodeInfo.TableBody unused ->
                    throw new Panic("not implemented: Unexpected TableBody while rendering");
            case RenderNodeInfo.TableCell cell ->
                    renderTableCell(cell.cell(), renderer, pushedStyle);
            case RenderNodeInfo.FragStart fragment -> {
                current.recordFragmentStart(fragment.name());
                pushedStyle.unwind(renderer);
                yield finished();
            }
            case RenderNodeInfo.Sup sup -> {
                // Special case for digit-only superscripts: use superscript characters.
                String digits = superscriptDigits(sup.children());
                if (digits != null) {
                    current.addInlineText(digits);
                    pushedStyle.unwind(renderer);
                    yield finished();
                }
                current.startSuperscript();
                yield pending(sup.children(), () -> {
                    renderer.current().endSuperscript();
                    pushedStyle.unwind(renderer);
                });
            }
        };
    }

    private static String superscriptDigits(List<RenderNode> children) {
        if (children.size() != 1) {
            return null;
        }
        if (!(children.get(0).info() instanceof RenderNodeInfo.Text text)) {
            return null;
        }
        String value = text.text();
        StringBuilder result = new StringBuilder();
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            result.append(SUPERSCRIPTS[c - '0']);
        }
        return result.toString();
    }

    private static String padRight(String text, long width) {
        long textWidth = text.length();
        if (Usize.ge(textWidth, width)) {
            return text;
        }
        return text + Usize.spaces(width - textWidth);
    }

    private static Step<RenderNode, Optional<SubRenderer>> renderTableTree(TextRenderer renderer,
            RenderTable table) throws Html2TextException {
        // Now lay out the table.
        long numColumns = table.numColumns();

        // Heuristic: scale the column widths according to how much content there is.
        int columns = Usize.toIndex(numColumns);
        SizeEstimate[] colSizes = new SizeEstimate[columns];
        for (int i = 0; i < columns; i++) {
            colSizes[i] = SizeEstimate.ZERO;
        }

        for (RenderTableRow row : table.rows()) {
            long columnNumber = 0;
            for (RenderTableCell cell : row.cells()) {
                SizeEstimate estimate = cell.sizeEstimate();
                // If the cell has a colspan > 1, spread its size between the columns.
                estimate = new SizeEstimate(Usize.div(estimate.size(), cell.colspan()),
                        Usize.div(estimate.minWidth(), cell.colspan()), estimate.prefixSize());
                for (long offset = 0; Usize.lt(offset, cell.colspan()); offset++) {
                    int index = Usize.toIndex(columnNumber + offset);
                    if (index >= columns) {
                        throw Panic.indexOutOfBounds(columns, columnNumber + offset);
                    }
                    colSizes[index] = colSizes[index].max(estimate);
                }
                columnNumber += cell.colspan();
            }
        }
        long totalSize = 0;
        long minSize = 0;
        for (SizeEstimate estimate : colSizes) {
            totalSize += estimate.size();
            minSize += estimate.minWidth();
        }
        minSize += Usize.saturatingSub(colSizes.length, 1);
        long width = renderer.current().width();

        boolean vertRow = renderer.current().options().raw
                || Usize.gt(minSize, width) || width == 0;

        List<Long> colWidths = new ArrayList<>();
        if (!vertRow) {
            for (SizeEstimate estimate : colSizes) {
                if (estimate.size() == 0) {
                    colWidths.add(0L);
                } else {
                    long scaled;
                    if (Usize.le(Usize.div(Usize.MAX, width), estimate.size())) {
                        // The provided width is too large to multiply by width, so do it the
                        // other way around.
                        scaled = Usize.max(Usize.div(width, totalSize) * estimate.size(),
                                estimate.minWidth());
                    } else {
                        scaled = Usize.max(Usize.div(estimate.size() * width, totalSize),
                                estimate.minWidth());
                    }
                    colWidths.add(Usize.min(estimate.size(), scaled));
                }
            }
        } else {
            for (int i = 0; i < colSizes.length; i++) {
                colWidths.add(width);
            }
        }

        if (!vertRow) {
            int numCols = colWidths.size();
            if (numCols > 0) {
                while (true) {
                    long currentWidth = numCols - 1;
                    for (long columnWidth : colWidths) {
                        currentWidth += columnWidth;
                    }
                    if (Usize.le(currentWidth, width)) {
                        break;
                    }
                    int widest = 0;
                    long[] bestKey = null;
                    for (int colno = 0; colno < numCols; colno++) {
                        long columnWidth = colWidths.get(colno);
                        long[] key = {
                            Usize.saturatingSub(columnWidth, colSizes[colno].minWidth()),
                            columnWidth,
                            Usize.MAX - colno,
                        };
                        if (bestKey == null || compareKeys(key, bestKey) > 0) {
                            bestKey = key;
                            widest = colno;
                        }
                    }
                    colWidths.set(widest, colWidths.get(widest) - 1);
                }
            }
        }

        long tableWidth;
        if (vertRow) {
            tableWidth = width;
        } else {
            long sum = 0;
            long nonEmpty = 0;
            for (long columnWidth : colWidths) {
                sum += columnWidth;
                if (Usize.gt(columnWidth, 0)) {
                    nonEmpty++;
                }
            }
            tableWidth = sum + Usize.saturatingSub(nonEmpty, 1);
        }

        renderer.current().startTable();
        renderer.enterTable();

        if (renderer.current().options().fenceTables && renderer.tableDepth() == 1) {
            renderer.current().addInlineText("```");
        }

        if (tableWidth != 0 && renderer.current().options().drawBorders) {
            renderer.current().addHorizontalBorderWidth(tableWidth);
        }

        return new Step.Pending<>(table.intoRows(colWidths, vertRow), results -> {
            if (renderer.current().options().fenceTables && renderer.tableDepth() == 1) {
                renderer.current().addInlineText("```");
            }
            renderer.leaveTable();
            return Optional.empty();
        }, null, null);
    }

    private static int compareKeys(long[] left, long[] right) {
        for (int i = 0; i < left.length; i++) {
            int result = Long.compareUnsigned(left[i], right[i]);
            if (result != 0) {
                return result;
            }
        }
        return 0;
    }

    private static Step<RenderNode, Optional<SubRenderer>> renderTableRow(RenderTableRow row,
            TextRenderer renderer, PushedStyle pushedStyle) {
        List<Long> rowspans = new ArrayList<>();
        boolean haveOverhang = false;
        for (RenderTableCell cell : row.cells()) {
            rowspans.add(cell.rowspan());
            haveOverhang = haveOverhang || cell.isDummy();
        }
        boolean overhang = haveOverhang;
        return new Step.Pending<>(row.intoCells(false), results -> {
            List<SubRenderer> cells = new ArrayList<>();
            boolean anyContent = false;
            for (Optional<SubRenderer> result : results) {
                SubRenderer cell = result.orElseThrow(Panic::unwrapNone);
                cells.add(cell);
                anyContent = anyContent || !cell.isEmpty();
            }
            if (overhang || anyContent) {
                List<SubRenderer.ColumnCell> columns = new ArrayList<>();
                for (int i = 0; i < cells.size() && i < rowspans.size(); i++) {
                    columns.add(new SubRenderer.ColumnCell(cells.get(i), rowspans.get(i)));
                }
                renderer.current().appendColumnsWithBorders(columns, true);
            }
            pushedStyle.unwind(renderer);
            return Optional.empty();
        }, node -> {
            if (node.info() instanceof RenderNodeInfo.TableCell cell) {
                renderer.push(renderer.current().newSubRenderer(cellWidth(cell.cell())));
            } else {
                throw new Panic("explicit panic");
            }
        }, null);
    }

    private static long cellWidth(RenderTableCell cell) {
        Long width = cell.colWidth();
        if (width == null) {
            throw Panic.unwrapNone();
        }
        return width;
    }

    private static Step<RenderNode, Optional<SubRenderer>> renderTableRowVert(RenderTableRow row,
            TextRenderer renderer, PushedStyle pushedStyle) {
        return new Step.Pending<>(row.intoCells(true), results -> {
            List<SubRenderer> cells = new ArrayList<>();
            for (Optional<SubRenderer> result : results) {
                cells.add(result.orElseThrow(Panic::unwrapNone));
            }
            renderer.current().appendVertRow(cells);
            pushedStyle.unwind(renderer);
            return Optional.empty();
        }, node -> {
            if (node.info() instanceof RenderNodeInfo.TableCell cell) {
                renderer.push(renderer.current().newSubRenderer(cellWidth(cell.cell())));
            } else {
                throw Html2TextException.fail();
            }
        }, null);
    }

    private static Step<RenderNode, Optional<SubRenderer>> renderTableCell(RenderTableCell cell,
            TextRenderer renderer, PushedStyle pushedStyle) {
        return new Step.Pending<>(cell.content(), results -> {
            pushedStyle.unwind(renderer);
            return Optional.of(renderer.pop());
        }, null, null);
    }

    /** Something to run when the children of a node have been rendered. */
    @FunctionalInterface
    private interface AfterChildren {
        void run() throws Html2TextException;
    }

    private static Step<RenderNode, Optional<SubRenderer>> pending(List<RenderNode> children,
            AfterChildren after) {
        return new Step.Pending<>(children, results -> {
            after.run();
            return Optional.empty();
        }, null, null);
    }

    private static Step<RenderNode, Optional<SubRenderer>> finished() {
        return new Step.Finished<>(Optional.empty());
    }

    private static Iterator<String> repeat(String value) {
        return new Iterator<>() {
            @Override
            public boolean hasNext() {
                return true;
            }

            @Override
            public String next() {
                return value;
            }
        };
    }

    private static Iterator<String> onceThenRepeat(String first, String rest) {
        return new Iterator<>() {
            private boolean used;

            @Override
            public boolean hasNext() {
                return true;
            }

            @Override
            public String next() {
                if (used) {
                    return rest;
                }
                used = true;
                return first;
            }
        };
    }
}
