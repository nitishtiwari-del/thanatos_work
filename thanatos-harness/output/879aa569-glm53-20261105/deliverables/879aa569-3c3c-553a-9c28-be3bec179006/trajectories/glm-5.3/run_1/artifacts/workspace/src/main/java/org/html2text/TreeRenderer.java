package org.html2text;

import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

import org.html2text.RenderNode.Info;
import org.html2text.RenderNode.SizeEstimate;
import org.html2text.render.SubRenderer;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TextRenderer;

/**
 * Rendering the render tree into text: first estimating the sizes of the
 * nodes, then walking the tree and adding the text to a renderer.
 */
final class TreeRenderer {
    private TreeRenderer() {
    }

    /**
     * The result of rendering one node: the sub renderer it produced, or
     * none.  A null result means the node produced no result at all, which
     * the original distinguishes from a result which is no sub renderer.
     */
    record NodeResult<A>(SubRenderer<A> sub) {
    }

    /** Keep track of what style state has been applied to a renderer, so we can undo it. */
    private static final class PushedStyleInfo {
        private boolean colour;
        private boolean bgcolour;
        private boolean whiteSpace;
        private boolean preformat;

        /** Apply the style's colours and modes to the renderer. */
        static <A> PushedStyleInfo apply(TextRenderer<A> render, ComputedStyle style) {
            PushedStyleInfo result = new PushedStyleInfo();
            if (style.colour().isPresent()) {
                render.pushColour(style.colour().get());
                result.colour = true;
            }
            if (style.bgColour().isPresent()) {
                render.pushBgcolour(style.bgColour().get());
                result.bgcolour = true;
            }
            WhiteSpace ws = style.whiteSpace().orElse(null);
            if (ws != null) {
                if (ws == WhiteSpace.PRE || ws == WhiteSpace.PRE_WRAP) {
                    render.pushWs(ws);
                    result.whiteSpace = true;
                }
            }
            if (style.internalPre()) {
                render.pushPreformat();
                result.preformat = true;
            }
            return result;
        }

        /** Undo the style changes. */
        <A> void unwind(TextRenderer<A> renderer) {
            if (bgcolour) {
                renderer.popBgcolour();
            }
            if (colour) {
                renderer.popColour();
            }
            if (whiteSpace) {
                renderer.popWs();
            }
            if (preformat) {
                renderer.popPreformat();
            }
        }
    }

    /** Render a tree into the given renderer. */
    static <A> SubRenderer<A> renderTreeToString(HtmlContext context, SubRenderer<A> renderer,
            TextDecorator<A> decorator, RenderNode tree) throws HtmlError {
        // Phase 1: get size estimates.
        Render.treeMapReduce(context, tree, (ctx, node) -> precalcSizeEstimate(node, ctx,
                decorator));

        // Phase 2: actually render.
        TextRenderer<A> textRenderer = new TextRenderer<>(renderer);
        Render.treeMapReduce(textRenderer, tree, (r, node) -> doRenderNode(r, node, decorator));

        List<String> links = textRenderer.links();
        SubRenderer<A> result = textRenderer.intoInner();
        List<TaggedLine<A>> lines = result.finalise(links);
        // And add the links
        if (!lines.isEmpty()) {
            result.startBlock();
            result.fmtLinks(lines);
        }
        return result;
    }

    /** Calculate the size estimate of a node, after its children. */
    private static <C> Render.TreeMapResult<C, RenderNode, Void> precalcSizeEstimate(
            RenderNode node, HtmlContext context, TextDecorator<?> decorator) {
        if (node.sizeEstimate != null) {
            return new Render.TreeMapResult.Nothing<>();
        }
        if (node.info instanceof Info.Text || node.info instanceof Info.Img
                || node.info instanceof Info.Svg || node.info instanceof Info.Break
                || node.info instanceof Info.FragStart) {
            node.calcSizeEstimate(context, decorator);
            return new Render.TreeMapResult.Nothing<>();
        }
        List<RenderNode> children;
        if (node.info instanceof Info.Table table) {
            // Return all the indirect children which are render nodes.
            children = new ArrayList<>();
            for (RenderNode.RenderTableRow row : table.table().rows) {
                for (RenderNode.RenderTableCell cell : row.cells) {
                    children.addAll(cell.content);
                }
            }
        } else {
            children = node.children();
        }
        return new Render.TreeMapResult.PendingChildren<>(children, (ctx, cs) -> {
            node.calcSizeEstimate(context, decorator);
            return null;
        }, null, null);
    }

    /** Render one node, or defer it until its children are rendered. */
    private static <A> Render.TreeMapResult<TextRenderer<A>, RenderNode, TreeRenderer.NodeResult<A>>
            doRenderNode(TextRenderer<A> renderer, RenderNode tree, TextDecorator<A> decorator)
            throws HtmlError {
        SizeEstimate sizeEstimate = tree.sizeEstimate();

        PushedStyleInfo pushedStyle = PushedStyleInfo.apply(renderer, tree.style);

        Info info = tree.info;
        if (info instanceof Info.Text text) {
            renderer.addInlineText(text.text());
            pushedStyle.unwind(renderer);
            return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
        }
        if (info instanceof Info.Img img) {
            renderer.addImage(img.src(), img.title());
            pushedStyle.unwind(renderer);
            return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
        }
        if (info instanceof Info.Svg svg) {
            renderer.addImage("", svg.title());
            pushedStyle.unwind(renderer);
            return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
        }
        if (info instanceof Info.Container) {
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Block || info instanceof Info.ListItem) {
            renderer.startBlock();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endBlock();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Link link) {
            renderer.startLink(link.href());
            return new Render.TreeMapResult.PendingChildren<>(link.children(), (r, cs) -> {
                r.endLink();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Em) {
            renderer.startEmphasis();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endEmphasis();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Strong) {
            renderer.startStrong();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endStrong();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Strikeout) {
            renderer.startStrikeout();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endStrikeout();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Code) {
            renderer.startCode();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endCode();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Block) {
            renderer.startBlock();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endBlock();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Header header) {
            String prefix = renderer.headerPrefix(header.level());
            int prefixSize = sizeEstimate.prefixSize();
            int minWidth = sizeEstimate.minWidth();
            int innerWidth = Math.max(minWidth - prefixSize, 0);
            SubRenderer<A> subBuilder = renderer.newSubRenderer(
                    renderer.widthMinus(prefixSize, innerWidth));
            renderer.push(subBuilder);
            return new Render.TreeMapResult.PendingChildren<>(header.children(), (r, cs) -> {
                SubRenderer<A> done = r.pop();
                r.startBlock();
                r.appendSubrender(done, repeat(prefix));
                r.endBlock();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Div) {
            renderer.newLine();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.newLine();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.BlockQuote) {
            String prefix = renderer.quotePrefix();
            int innerWidth = sizeEstimate.minWidth() - prefix.length();
            SubRenderer<A> subBuilder = renderer.newSubRenderer(
                    renderer.widthMinus(prefix.length(), innerWidth));
            renderer.push(subBuilder);
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                SubRenderer<A> done = r.pop();
                r.startBlock();
                r.appendSubrender(done, repeat(prefix));
                r.endBlock();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Ul items) {
            String prefix = renderer.unorderedItemPrefix();
            int prefixLen = prefix.length();
            return new Render.TreeMapResult.PendingChildren<>(items.children(),
                    (r, cs) -> {
                        pushedStyle.unwind(r);
                        return new NodeResult<>(null);
                    },
                    (r, ignored) -> {
                        int innerWidth = sizeEstimate.minWidth() - prefixLen;
                        SubRenderer<A> subBuilder = r.newSubRenderer(
                                r.widthMinus(prefixLen, innerWidth));
                        r.push(subBuilder);
                    },
                    (r, ignored) -> {
                        SubRenderer<A> done = r.pop();
                        String indent = " ".repeat(prefix.length());
                        r.appendSubrender(done, firstThenRepeat(prefix, indent));
                    });
        }
        if (info instanceof Info.Ol ol) {
            long start = ol.start();
            int numItems = ol.children().size();
            // The prefix width could be at either end if the start is negative.
            long minNumber = start;
            long maxNumber = start + numItems - 1;
            int prefixWidthMin = renderer.orderedItemPrefix(minNumber).length();
            int prefixWidthMax = renderer.orderedItemPrefix(maxNumber).length();
            int prefixWidth = Math.max(prefixWidthMin, prefixWidthMax);
            String prefixn = " ".repeat(prefixWidth);
            long[] counter = { start };
            return new Render.TreeMapResult.PendingChildren<>(ol.children(),
                    (r, cs) -> {
                        pushedStyle.unwind(r);
                        return new NodeResult<>(null);
                    },
                    (r, ignored) -> {
                        int innerMin = sizeEstimate.minWidth() - sizeEstimate.prefixSize();
                        SubRenderer<A> subBuilder = r.newSubRenderer(
                                r.widthMinus(prefixWidth, innerMin));
                        r.push(subBuilder);
                    },
                    (r, ignored) -> {
                        SubRenderer<A> done = r.pop();
                        String prefix1 = r.orderedItemPrefix(counter[0]);
                        // Pad the prefix on the right to the width of the
                        // widest number, as the original's {: <width$} does.
                        if (prefix1.length() < prefixWidth) {
                            prefix1 = prefix1 + " ".repeat(prefixWidth - prefix1.length());
                        }
                        r.appendSubrender(done, firstThenRepeat(prefix1, prefixn));
                        counter[0] = counter[0] + 1;
                    });
        }
        if (info instanceof Info.Dl) {
            renderer.startBlock();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(),
                    (r, cs) -> {
                        pushedStyle.unwind(r);
                        return new NodeResult<>(null);
                    }, null, null);
        }
        if (info instanceof Info.Dt) {
            renderer.newLine();
            renderer.startEmphasis();
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                r.endEmphasis();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Dd) {
            int innerMin = sizeEstimate.minWidth() - 2;
            SubRenderer<A> subBuilder = renderer.newSubRenderer(renderer.widthMinus(2, innerMin));
            renderer.push(subBuilder);
            return new Render.TreeMapResult.PendingChildren<>(tree.children(), (r, cs) -> {
                SubRenderer<A> done = r.pop();
                r.appendSubrender(done, repeat("  "));
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        if (info instanceof Info.Break) {
            renderer.newLineHard();
            pushedStyle.unwind(renderer);
            return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
        }
        if (info instanceof Info.Table table) {
            return renderTableTree(renderer, table.table());
        }
        if (info instanceof Info.TableRow row) {
            if (row.vert()) {
                return renderTableRowVert(renderer, row.row(), pushedStyle);
            }
            return renderTableRow(renderer, row.row(), pushedStyle);
        }
        if (info instanceof Info.TableCell cell) {
            return renderTableCell(renderer, cell.cell(), pushedStyle);
        }
        if (info instanceof Info.TableBody) {
            throw new RustPanic("not yet implemented: Unexpected TableBody while rendering");
        }
        if (info instanceof Info.FragStart frag) {
            renderer.recordFragStart(frag.fragname());
            pushedStyle.unwind(renderer);
            return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
        }
        if (info instanceof Info.Sup sup) {
            String digitstr = supDigits(sup.children());
            if (digitstr != null) {
                renderer.addInlineText(digitstr);
                pushedStyle.unwind(renderer);
                return new Render.TreeMapResult.Finished<>(new NodeResult<>(null));
            }
            renderer.startSuperscript();
            return new Render.TreeMapResult.PendingChildren<>(sup.children(), (r, cs) -> {
                r.endSuperscript();
                pushedStyle.unwind(r);
                return new NodeResult<>(null);
            }, null, null);
        }
        throw new RustPanic("internal error: entered unreachable code");
    }

    /** An iterator repeating the given string forever. */
    private static Iterator<String> repeat(String s) {
        return new Iterator<>() {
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

    /** An iterator giving the first string once, then the second forever. */
    private static Iterator<String> firstThenRepeat(String first, String rest) {
        return new Iterator<>() {
            private boolean usedFirst;

            @Override
            public boolean hasNext() {
                return true;
            }

            @Override
            public String next() {
                if (!usedFirst) {
                    usedFirst = true;
                    return first;
                }
                return rest;
            }
        };
    }

    /** Replace a string of digits with superscript characters. */
    private static String supDigits(List<RenderNode> children) {
        if (children.size() != 1) {
            return null;
        }
        if (!(children.get(0).info instanceof Info.Text text)) {
            return null;
        }
        String s = text.text();
        if (s.isEmpty()) {
            // An empty string would give an empty result, which the original
            // does not treat as digits.
            return null;
        }
        char[] superscripts = { '\u2070', '\u00B9', '\u00B2', '\u00B3', '\u2074', '\u2075',
                '\u2076', '\u2077', '\u2078', '\u2079' };
        StringBuilder out = new StringBuilder();
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            out.append(superscripts[c - '0']);
        }
        return out.toString();
    }

    /** Now lay out the table. */
    private static <A> Render.TreeMapResult<TextRenderer<A>, RenderNode, TreeRenderer.NodeResult<A>>
            renderTableTree(TextRenderer<A> renderer, RenderNode.RenderTable table)
            throws HtmlError {
        int numColumns = table.numColumns;

        // Heuristic: scale the column widths according to how much content
        // there is.
        List<SizeEstimate> colSizes = new ArrayList<>();
        for (int i = 0; i < numColumns; i++) {
            colSizes.add(new SizeEstimate(0, 0, 0));
        }
        for (RenderNode.RenderTableRow row : table.rows) {
            int colno = 0;
            for (RenderNode.RenderTableCell cell : row.cells) {
                SizeEstimate estimate = cell.getSizeEstimate();
                int size = estimate.size() / cell.colspan;
                int minWidth = estimate.minWidth() / cell.colspan;
                estimate = new SizeEstimate(size, minWidth, 0);
                for (int i = 0; i < cell.colspan; i++) {
                    int idx = colno + i;
                    if (idx >= numColumns) {
                        // Should not happen, but don't crash.
                        break;
                    }
                    colSizes.set(idx, colSizes.get(idx).max(estimate));
                }
                colno += cell.colspan;
            }
        }
        long totSize = 0;
        for (SizeEstimate est : colSizes) {
            totSize += est.size();
        }
        long minSize = Math.max(colSizes.size() - 1, 0);
        for (SizeEstimate est : colSizes) {
            minSize += est.minWidth();
        }
        int width = renderer.width();

        boolean vertRow = renderer.options().raw || (minSize > width || width == 0);

        long[] colWidths = new long[numColumns];
        if (!vertRow) {
            for (int i = 0; i < numColumns; i++) {
                SizeEstimate sz = colSizes.get(i);
                if (sz.size() == 0) {
                    colWidths[i] = 0;
                } else {
                    long scaled = sz.size() * width / totSize;
                    if (scaled < sz.minWidth()) {
                        scaled = sz.minWidth();
                    }
                    colWidths[i] = Math.min(sz.size(), scaled);
                }
            }
        } else {
            for (int i = 0; i < numColumns; i++) {
                colWidths[i] = width;
            }
        }

        if (!vertRow) {
            int numCols = colWidths.length;
            if (numCols > 0) {
                while (true) {
                    long curWidth = numCols - 1;
                    for (long w : colWidths) {
                        curWidth += w;
                    }
                    if (curWidth <= width) {
                        break;
                    }
                    int best = 0;
                    long bestKey0 = Long.MIN_VALUE;
                    long bestKey1 = Long.MIN_VALUE;
                    long bestKey2 = Long.MIN_VALUE;
                    for (int colno = 0; colno < numCols; colno++) {
                        long key0 = colWidths[colno] - colSizes.get(colno).minWidth();
                        if (key0 < 0) {
                            key0 = 0;
                        }
                        long key1 = colWidths[colno];
                        long key2 = Long.MAX_VALUE - colno;
                        if (key0 > bestKey0 || (key0 == bestKey0 && key1 > bestKey1)
                                || (key0 == bestKey0 && key1 == bestKey1
                                        && key2 > bestKey2)) {
                            best = colno;
                            bestKey0 = key0;
                            bestKey1 = key1;
                            bestKey2 = key2;
                        }
                    }
                    colWidths[best] -= 1;
                    if (colWidths[best] < 0) {
                        // The original subtracts from an unsigned width,
                        // which wraps round to a huge value.
                        colWidths[best] = Long.MAX_VALUE - 1;
                    }
                }
            }
        }

        int tableWidth;
        if (vertRow) {
            tableWidth = width;
        } else {
            long tot = 0;
            int count = 0;
            for (long w : colWidths) {
                tot += w;
                if (w > 0) {
                    count++;
                }
            }
            tableWidth = (int) (tot + Math.max(count - 1, 0));
        }

        renderer.startTable();
        renderer.tableDepth += 1;

        if (renderer.options().fenceTables && renderer.tableDepth == 1) {
            renderer.addInlineText("```");
        }

        if (tableWidth != 0 && renderer.options().drawBorders) {
            renderer.addHorizontalBorderWidth(tableWidth);
        }

        List<Integer> colWidthList = new ArrayList<>();
        for (long w : colWidths) {
            colWidthList.add((int) w);
        }
        return new Render.TreeMapResult.PendingChildren<>(table.intoRows(colWidthList, vertRow),
                (r, cs) -> {
                    if (r.options().fenceTables && r.tableDepth == 1) {
                        r.addInlineText("```");
                    }
                    r.tableDepth -= 1;
                    return new NodeResult<>(null);
                }, null, null);
    }

    /** Render a row of a table, horizontally. */
    private static <A> Render.TreeMapResult<TextRenderer<A>, RenderNode, TreeRenderer.NodeResult<A>>
            renderTableRow(TextRenderer<A> renderer, RenderNode.RenderTableRow row,
            PushedStyleInfo pushedStyle) {
        List<Integer> rowspans = new ArrayList<>();
        boolean anyOverhang = false;
        for (RenderNode.RenderTableCell cell : row.cells) {
            rowspans.add(cell.rowspan);
            if (cell.isDummy) {
                anyOverhang = true;
            }
        }
        final boolean haveOverhang = anyOverhang;
        return new Render.TreeMapResult.PendingChildren<>(row.intoCells(false),
                (builders, children) -> {
                    List<SubRenderer.Column<A>> cols = new ArrayList<>();
                    for (int i = 0; i < children.size(); i++) {
                        SubRenderer<A> cellRenderer = children.get(i).sub();
                        if (cellRenderer == null) {
                            throw new RustPanic(
                                    "called `Option::unwrap()` on a `None` value");
                        }
                        int rowspan = i < rowspans.size() ? rowspans.get(i) : 1;
                        cols.add(new SubRenderer.Column<>(cellRenderer, rowspan));
                    }
                    boolean anyContent = false;
                    for (SubRenderer.Column<A> c : cols) {
                        if (!c.renderer().empty()) {
                            anyContent = true;
                            break;
                        }
                    }
                    if (haveOverhang || anyContent) {
                        builders.appendColumnsWithBorders(cols, true);
                    }
                    pushedStyle.unwind(builders);
                    return new NodeResult<>(null);
                },
                (r, node) -> {
                    if (node.info instanceof Info.TableCell cell) {
                        Integer colWidth = cell.cell().colWidth;
                        if (colWidth == null) {
                            throw new RustPanic(
                                    "called `Option::unwrap()` on a `None` value");
                        }
                        SubRenderer<A> subBuilder = r.newSubRenderer(colWidth);
                        r.push(subBuilder);
                    } else {
                        throw new RustPanic("internal error: entered unreachable code");
                    }
                },
                (r, node) -> {
                });
    }

    /** Render a row of a table, vertically. */
    private static <A> Render.TreeMapResult<TextRenderer<A>, RenderNode, TreeRenderer.NodeResult<A>>
            renderTableRowVert(TextRenderer<A> renderer, RenderNode.RenderTableRow row,
            PushedStyleInfo pushedStyle) {
        return new Render.TreeMapResult.PendingChildren<>(row.intoCells(true),
                (builders, children) -> {
                    List<SubRenderer<A>> cols = new ArrayList<>();
                    for (NodeResult<A> child : children) {
                        SubRenderer<A> sub = child.sub();
                        if (sub == null) {
                            throw new RustPanic(
                                    "called `Option::unwrap()` on a `None` value");
                        }
                        cols.add(sub);
                    }
                    builders.appendVertRow(cols);
                    pushedStyle.unwind(builders);
                    return new NodeResult<>(null);
                },
                (r, node) -> {
                    if (node.info instanceof Info.TableCell cell) {
                        Integer colWidth = cell.cell().colWidth;
                        if (colWidth == null) {
                            throw new RustPanic(
                                    "called `Option::unwrap()` on a `None` value");
                        }
                        SubRenderer<A> subBuilder = r.newSubRenderer(colWidth);
                        r.push(subBuilder);
                    } else {
                        throw HtmlError.of(HtmlError.Kind.FAIL);
                    }
                },
                (r, node) -> {
                });
    }

    /** Render the content of a table cell. */
    private static <A> Render.TreeMapResult<TextRenderer<A>, RenderNode, TreeRenderer.NodeResult<A>>
            renderTableCell(TextRenderer<A> renderer, RenderNode.RenderTableCell cell,
            PushedStyleInfo pushedStyle) {
        return new Render.TreeMapResult.PendingChildren<>(cell.content,
                (r, cs) -> {
                    pushedStyle.unwind(r);
                    SubRenderer<A> subBuilder = r.pop();
                    return new NodeResult<>(subBuilder);
                }, null, null);
    }
}
