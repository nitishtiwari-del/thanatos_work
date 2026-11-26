// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.ArrayList;
import java.util.List;

import org.html2text.css.PseudoContent;
import org.html2text.css.StyleData;
import org.html2text.dom.DomNode;
import org.html2text.render.TextDecorator;

/**
 * The DOM to render tree conversion: walks the parsed document and builds a
 * tree of {@link RenderNode}s, applying the CSS cascade as it goes.
 */
public final class RenderTreeBuilder {
    private RenderTreeBuilder() {
    }

    /** One node to process, with the style it inherits. */
    public static final class RenderInput {
        /** The DOM node. */
        public final DomNode handle;
        /** The style inherited from the parent. */
        public final ComputedStyle parentStyle;

        RenderInput(DomNode handle, ComputedStyle parentStyle) {
            this.handle = handle;
            this.parentStyle = parentStyle;
        }

        /** The children, each with the same inherited style. */
        public List<RenderInput> children() {
            List<RenderInput> result = new ArrayList<>();
            for (DomNode child : handle.children) {
                result.add(new RenderInput(child, parentStyle));
            }
            return result;
        }
    }

    /** Where to insert a node relative to another node's children. */
    private enum ChildPosition {
        START, END
    }

    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> pending(
            RenderInput input,
            TreeMapReduce.ResultReducer<HtmlContext, RenderNode> f) {
        return TreeMapReduce.TreeMapResult.pending(input.children(), f);
    }

    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> pendingNoempty(
            RenderInput input,
            TreeMapReduce.ResultReducer<HtmlContext, RenderNode> f) {
        return TreeMapReduce.TreeMapResult.pending(input.children(), (ctx, children) ->
                children.isEmpty() ? null : f.apply(ctx, children));
    }

    /** Insert a child at the start or end of another node, as the original does. */
    private static RenderNode insertChild(RenderNode newChild, RenderNode orig,
            ChildPosition position) {
        switch (orig.kind) {
            case BLOCK:
            case LIST_ITEM:
            case DD:
            case DT:
            case DL:
            case DIV:
            case BLOCKQUOTE:
            case CONTAINER: {
                List<RenderNode> newChildren = new ArrayList<>(orig.children);
                if (position == ChildPosition.START) {
                    newChildren.add(0, newChild);
                } else {
                    newChildren.add(newChild);
                }
                return withStyleAndChildren(orig, newChildren);
            }
            case TABLE_CELL: {
                List<RenderNode> newContent = new ArrayList<>(orig.tableCell.content);
                if (position == ChildPosition.START) {
                    newContent.add(0, newChild);
                } else {
                    newContent.add(newChild);
                }
                return RenderNode.tableCell(
                        new RenderTable.Cell(orig.tableCell.colspan,
                                orig.tableCell.rowspan, newContent,
                                orig.tableCell.style, false), orig.style);
            }
            case TABLE_ROW: {
                RenderTable.Row row = orig.tableRow;
                if (!row.cells.isEmpty()) {
                    RenderTable.Cell cell = row.cells.get(0);
                    List<RenderNode> newContent = new ArrayList<>(cell.content);
                    if (position == ChildPosition.START) {
                        newContent.add(0, newChild);
                    } else {
                        newContent.add(newChild);
                    }
                    List<RenderTable.Cell> newCells = new ArrayList<>(row.cells);
                    newCells.set(0, new RenderTable.Cell(cell.colspan, cell.rowspan, newContent,
                            cell.style, false));
                    return RenderNode.tableRow(new RenderTable.Row(newCells, row.style),
                            orig.flag, orig.style);
                }
                return orig;
            }
            case TABLE_BODY:
            case TABLE: {
                List<RenderTable.Row> rows = orig.kind == RenderNode.Kind.TABLE
                        ? orig.table.rows : orig.tableRows;
                if (!rows.isEmpty()) {
                    RenderTable.Row row = rows.get(0);
                    if (!row.cells.isEmpty()) {
                        RenderTable.Cell cell = row.cells.get(0);
                        List<RenderNode> newContent = new ArrayList<>(cell.content);
                        if (position == ChildPosition.START) {
                            newContent.add(0, newChild);
                        } else {
                            newContent.add(newChild);
                        }
                        List<RenderTable.Cell> newCells = new ArrayList<>(row.cells);
                        newCells.set(0, new RenderTable.Cell(cell.colspan, cell.rowspan,
                                newContent, cell.style, false));
                        List<RenderTable.Row> newRows = new ArrayList<>(rows);
                        newRows.set(0, new RenderTable.Row(newCells, row.style));
                        if (orig.kind == RenderNode.Kind.TABLE) {
                            return RenderNode.table(new RenderTable(newRows), orig.style);
                        }
                        return RenderNode.tableBody(newRows, orig.style);
                    }
                }
                return orig;
            }
            default: {
                List<RenderNode> children = new ArrayList<>();
                if (position == ChildPosition.START) {
                    children.add(newChild);
                    children.add(orig);
                } else {
                    children.add(orig);
                    children.add(newChild);
                }
                return RenderNode.withChildren(RenderNode.Kind.CONTAINER, children);
            }
        }
    }

    private static RenderNode withStyleAndChildren(RenderNode orig,
            List<RenderNode> children) {
        return RenderNode.withChildren(orig.kind, children, orig.style);
    }

    /**
     * Build a render tree from a parsed document, collecting the document's
     * CSS first if the context asks for it.
     */
    public static RenderNode domToRenderTree(DomNode handle, HtmlContext context)
            throws Html2TextError {
        if (context.useDocCss) {
            StyleData docStyleData = StyleData.domToStylesheet(handle);
            docStyleData.merge(context.takeStyleData());
            context.styleData = docStyleData;
        }
        ComputedStyle parentStyle = new ComputedStyle();
        return TreeMapReduce.treeMapReduce(context, new RenderInput(handle, parentStyle),
                RenderTreeBuilder::processDomNode);
    }

    /**
     * The string representation of the CSS rules parsed from a document, as
     * the original's {@code dom_to_parsed_style} returns.
     */
    public static String domToParsedStyle(DomNode document) {
        return StyleData.domToStylesheet(document).toString();
    }

    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> processDomNode(
            HtmlContext context, RenderInput input) throws Html2TextError {
        switch (input.handle.kind) {
            case DOCUMENT:
                return pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs));
            case COMMENT:
            case DOCTYPE:
            case PROCESSING_INSTRUCTION:
                return TreeMapReduce.TreeMapResult.nothing();
            case TEXT:
                return TreeMapReduce.TreeMapResult.finished(
                        RenderNode.text(input.handle.name, null));
            case ELEMENT:
                return processElement(context, input);
            default:
                return TreeMapReduce.TreeMapResult.nothing();
        }
    }

    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> processElement(
            HtmlContext context, RenderInput input) throws Html2TextError {
        DomNode handle = input.handle;
        ComputedStyle computed = context.styleData.computedStyle(input.parentStyle, handle,
                context.useDocCss);
        if (Boolean.TRUE.equals(computed.display.val())) {
            return TreeMapReduce.TreeMapResult.nothing();
        }
        PseudoContent before = computed.contentBefore == null ? null
                : computed.contentBefore.content.val();
        PseudoContent after = computed.contentAfter == null ? null
                : computed.contentAfter.content.val();

        boolean fragFromNameAttr = false;
        TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> result;
        String name = handle.name;
        if (handle.namespace == DomNode.Namespace.SVG && name.equals("svg")) {
            // Inline SVG: look for a <title> child for the title.
            String title = null;
            for (DomNode node : handle.children) {
                if (node.kind == DomNode.Kind.ELEMENT) {
                    if (node.namespace == DomNode.Namespace.SVG
                            && node.name.equals("title")) {
                        StringBuilder titleStr = new StringBuilder();
                        for (DomNode subnode : node.children) {
                            if (subnode.kind == DomNode.Kind.TEXT) {
                                titleStr.append(subnode.name);
                            }
                        }
                        title = titleStr.toString();
                    } else {
                        // The first item has to be <title>.
                        break;
                    }
                }
            }
            result = TreeMapReduce.TreeMapResult.finished(RenderNode.image(
                    RenderNode.Kind.SVG, null, title == null ? "" : title, computed));
        } else if (handle.namespace != DomNode.Namespace.HTML) {
            // Only HTML elements match the special cases below.
            result = pendingNoempty(input, (ctx, cs) ->
                    RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs, computed));
        } else {
            switch (name) {
            case "html":
            case "body":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs, computed));
                break;
            case "link":
            case "meta":
            case "hr":
            case "script":
            case "style":
            case "head":
                /* Ignore the head and its children. */
                result = TreeMapReduce.TreeMapResult.nothing();
                break;
            case "span":
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs, computed));
                break;
            case "a": {
                fragFromNameAttr = true;
                String href = handle.attr("href");
                if (href != null) {
                    String target = href;
                    result = pending(input, (ctx, cs) -> {
                        for (RenderNode c : cs) {
                            if (!c.isShallowEmpty()) {
                                return RenderNode.link(target, cs, computed);
                            }
                        }
                        return null;
                    });
                } else {
                    result = pending(input, (ctx, cs) ->
                            RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs, computed));
                }
                break;
            }
            case "em":
            case "i":
            case "ins":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.EM, cs, computed));
                break;
            case "strong":
            case "b":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.STRONG, cs, computed));
                break;
            case "s":
            case "del":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.STRIKEOUT, cs, computed));
                break;
            case "code":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.CODE, cs, computed));
                break;
            case "img": {
                String title = null;
                String src = null;
                for (DomNode.Attribute attr : handle.attributes) {
                    if (attr.name.equals("alt") && !attr.value.isEmpty()) {
                        title = attr.value;
                    }
                    if (attr.name.equals("src") && !attr.value.isEmpty()) {
                        src = attr.value;
                    }
                    if (title != null && src != null) {
                        break;
                    }
                }
                if (src != null) {
                    result = TreeMapReduce.TreeMapResult.finished(RenderNode.image(
                            RenderNode.Kind.IMG, src, title == null ? "" : title, computed));
                } else {
                    result = TreeMapReduce.TreeMapResult.nothing();
                }
                break;
            }
            case "h1":
            case "h2":
            case "h3":
            case "h4":
            case "h5":
            case "h6": {
                int level = name.charAt(1) - '0';
                result = pending(input, (ctx, cs) ->
                        RenderNode.header(level, cs, computed));
                break;
            }
            case "p":
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.BLOCK, cs, computed));
                break;
            case "li":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.LIST_ITEM, cs, computed));
                break;
            case "sup":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.SUP, cs, computed));
                break;
            case "div":
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.DIV, cs, computed));
                break;
            case "pre": {
                ComputedStyle preComputed = computed.clone();
                preComputed.whiteSpace.maybeUpdate(false, StyleOrigin.AGENT,
                        Specificity.none(), WhiteSpace.PRE);
                preComputed.internalPre = true;
                result = pending(input, (ctx, cs) -> RenderNode.withChildren(
                        RenderNode.Kind.BLOCK, cs, preComputed));
                break;
            }
            case "br":
                result = TreeMapReduce.TreeMapResult.finished(
                        RenderNode.of(RenderNode.Kind.BREAK, computed));
                break;
            case "wbr":
                result = TreeMapReduce.TreeMapResult.finished(
                        RenderNode.text("​", computed));
                break;
            case "table":
                result = tableToRenderTree(input, computed);
                break;
            case "thead":
            case "tbody":
                result = tbodyToRenderTree(input, computed);
                break;
            case "tr":
                result = trToRenderTree(input, computed);
                break;
            case "th":
            case "td":
                result = tdToRenderTree(input, computed);
                break;
            case "blockquote":
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.BLOCKQUOTE, cs, computed));
                break;
            case "ul":
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.UL, cs, computed));
                break;
            case "ol": {
                long start = 1;
                for (DomNode.Attribute attr : handle.attributes) {
                    if (attr.name.equals("start")) {
                        // The Rust parse target is i64, so a negative start
                        // keeps its value.
                        Long parsed = USize.parseI64(attr.value);
                        start = parsed == null ? 1 : parsed;
                        break;
                    }
                }
                final long olStart = start;
                result = pendingNoempty(input, (ctx, cs) -> {
                    List<RenderNode> items = new ArrayList<>();
                    for (RenderNode n : cs) {
                        if (n.kind == RenderNode.Kind.LIST_ITEM) {
                            items.add(n);
                        }
                    }
                    return RenderNode.orderedList(olStart, items, computed);
                });
                break;
            }
            case "dl":
                result = pendingNoempty(input, (ctx, cs) -> {
                    List<RenderNode> items = new ArrayList<>();
                    for (RenderNode n : cs) {
                        if (n.kind == RenderNode.Kind.DT || n.kind == RenderNode.Kind.DD) {
                            items.add(n);
                        }
                    }
                    return RenderNode.withChildren(RenderNode.Kind.DL, items, computed);
                });
                break;
            case "dt":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.DT, cs, computed));
                break;
            case "dd":
                result = pending(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.DD, cs, computed));
                break;
            default:
                result = pendingNoempty(input, (ctx, cs) ->
                        RenderNode.withChildren(RenderNode.Kind.CONTAINER, cs, computed));
                break;
            }
        }

        // Insert any pseudo-element content.
        if (before != null || after != null) {
            result = wrapPseudoContent(result, before, after);
        }

        // Insert a fragment start node if this element has an id (or name for <a>).
        String fragname = null;
        for (DomNode.Attribute attr : handle.attributes) {
            if (attr.name.equals("id") || (fragFromNameAttr && attr.name.equals("name"))) {
                fragname = attr.value;
                break;
            }
        }
        if (fragname == null) {
            return result;
        }
        final String frag = fragname;
        switch (result.kind) {
            case FINISHED:
                return TreeMapReduce.TreeMapResult.finished(insertChild(
                        RenderNode.fragStart(frag, null), result.finished,
                        ChildPosition.START));
            case NOTHING:
                return TreeMapReduce.TreeMapResult.finished(
                        RenderNode.fragStart(frag, null));
            case PENDING_CHILDREN:
            default: {
                List<RenderInput> children = result.children;
                TreeMapReduce.ResultReducer<HtmlContext, RenderNode> cons = result.cons;
                return TreeMapReduce.TreeMapResult.pending(children, (ctx, ch) -> {
                    RenderNode fragnode = RenderNode.fragStart(frag, null);
                    RenderNode node = cons.apply(ctx, ch);
                    if (node == null) {
                        return fragnode;
                    }
                    return insertChild(fragnode, node, ChildPosition.START);
                });
            }
        }
    }

    /** Wrap a node with the pseudo-element content, as the original does. */
    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> wrapPseudoContent(
            TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> result,
            PseudoContent before, PseudoContent after) {
        switch (result.kind) {
            case FINISHED:
                return TreeMapReduce.TreeMapResult.finished(
                        wrapNode(result.finished, before, after));
            case NOTHING:
                return result;
            case PENDING_CHILDREN:
            default: {
                List<RenderInput> children = result.children;
                TreeMapReduce.ResultReducer<HtmlContext, RenderNode> cons = result.cons;
                return TreeMapReduce.TreeMapResult.pending(children, (ctx, ch) -> {
                    RenderNode node = cons.apply(ctx, ch);
                    if (node == null) {
                        return null;
                    }
                    return wrapNode(node, before, after);
                });
            }
        }
    }

    private static RenderNode wrapNode(RenderNode node, PseudoContent before,
            PseudoContent after) {
        if (before != null) {
            node = insertChild(RenderNode.text(before.text, null), node, ChildPosition.START);
        }
        if (after != null) {
            node = insertChild(RenderNode.text(after.text, null), node, ChildPosition.END);
        }
        return node;
    }

    /** Convert a table, collecting the rows from any thead or tbody children. */
    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> tableToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pending(input, (ctx, rowset) -> {
            List<RenderTable.Row> rows = new ArrayList<>();
            for (RenderNode bodynode : rowset) {
                if (bodynode.kind == RenderNode.Kind.TABLE_BODY) {
                    rows.addAll(bodynode.tableRows);
                }
            }
            if (rows.isEmpty()) {
                return null;
            }
            return RenderNode.table(new RenderTable(rows), computed);
        });
    }

    /** Add rows from a thead or tbody. */
    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> tbodyToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pendingNoempty(input, (ctx, rowchildren) -> {
            List<RenderTable.Row> rows = new ArrayList<>();
            for (RenderNode rownode : rowchildren) {
                if (rownode.kind == RenderNode.Kind.TABLE_ROW) {
                    rows.add(rownode.tableRow);
                }
            }
            // Handle colspan=0 by replacing it: count the columns of each row,
            // treating a zero colspan as one for the count.
            boolean[] hasZero = new boolean[rows.size()];
            long[] numCols = new long[rows.size()];
            for (int i = 0; i < rows.size(); i++) {
                for (RenderTable.Cell cell : rows.get(i).cells) {
                    if (cell.colspan == 0) {
                        hasZero[i] = true;
                    }
                    numCols[i] += Math.max(cell.colspan, 1);
                }
            }
            long maxColumns = 1;
            for (long cols : numCols) {
                maxColumns = USize.max(maxColumns, cols);
            }
            for (int i = 0; i < rows.size(); i++) {
                if (!hasZero[i]) {
                    continue;
                }
                List<RenderTable.Cell> newCells = new ArrayList<>();
                for (RenderTable.Cell cell : rows.get(i).cells) {
                    if (cell.colspan == 0) {
                        // +1 because we said it had 1 to start with.
                        newCells.add(new RenderTable.Cell(
                                maxColumns - numCols[i] + 1, cell.rowspan, cell.content,
                                cell.style, false));
                    } else {
                        newCells.add(cell);
                    }
                }
                rows.set(i, new RenderTable.Row(newCells, rows.get(i).style));
            }
            return RenderNode.tableBody(rows, computed);
        });
    }

    /** Convert a table row to a render table row. */
    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> trToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pending(input, (ctx, cellnodes) -> {
            List<RenderTable.Cell> cells = new ArrayList<>();
            for (RenderNode cellnode : cellnodes) {
                if (cellnode.kind == RenderNode.Kind.TABLE_CELL) {
                    cells.add(cellnode.tableCell);
                }
            }
            return RenderNode.tableRow(new RenderTable.Row(cells, computed), false, computed);
        });
    }

    /** Convert a single table cell to a render node. */
    private static TreeMapReduce.TreeMapResult<HtmlContext, RenderInput, RenderNode> tdToRenderTree(
            RenderInput input, ComputedStyle computed) {
        long colspan = 1;
        long rowspan = 1;
        for (DomNode.Attribute attr : input.handle.attributes) {
            if (attr.name.equals("colspan")) {
                Long parsed = USize.parseUsize(attr.value);
                colspan = parsed == null ? 1 : parsed;
            }
            if (attr.name.equals("rowspan")) {
                Long parsed = USize.parseUsize(attr.value);
                rowspan = parsed == null ? 1 : USize.max(parsed, 1);
            }
        }
        final long finalColspan = colspan;
        final long finalRowspan = rowspan;
        return pending(input, (ctx, children) -> RenderNode.tableCell(
                new RenderTable.Cell(finalColspan, finalRowspan, children, computed, false),
                computed));
    }
}
