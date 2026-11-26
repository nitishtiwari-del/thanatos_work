// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.List;

import html2text.Html2TextException;
import html2text.Usize;
import html2text.WhiteSpace;
import html2text.css.ComputedStyle;
import html2text.css.Display;
import html2text.css.DomExtract;
import html2text.css.PseudoContent;
import html2text.css.Specificity;
import html2text.css.StyleData;
import html2text.css.StyleOrigin;
import html2text.dom.Attribute;
import html2text.dom.DomNode;
import html2text.tree.TreeMapReduce.Step;

/** Conversion of a parsed document into the render tree. */
public final class TreeBuilder {

    private static final String ZERO_WIDTH_SPACE = "\u200B";

    private TreeBuilder() {
    }

    /**
     * Converts a document into a render tree.
     *
     * @param document the document node
     * @param context the context the document is rendered in
     * @return the root of the render tree, or null if there is nothing to render
     * @throws Html2TextException if the document cannot be processed
     */
    public static RenderNode domToRenderTree(DomNode document, HtmlContext context)
            throws Html2TextException {
        if (context.useDocCss()) {
            StyleData documentStyle = DomExtract.domToStylesheet(document);
            documentStyle.merge(context.styleData());
            context.setStyleData(documentStyle);
        }
        return TreeMapReduce.run(document, node -> processNode(node, context));
    }

    /** Where a generated child is inserted. */
    private enum ChildPosition {
        START,
        END,
    }

    private static Step<DomNode, RenderNode> processNode(DomNode node, HtmlContext context) {
        switch (node.kind()) {
            case DOCUMENT:
                return pending(node, children ->
                        RenderNode.of(new RenderNodeInfo.Container(children)));
            case COMMENT:
                return TreeMapReduce.nothing();
            case TEXT:
                return new Step.Finished<>(RenderNode.of(new RenderNodeInfo.Text(node.text())));
            case ELEMENT:
                return processElement(node, context);
            default:
                // Anything else (a doctype) is not rendered.
                return TreeMapReduce.nothing();
        }
    }

    private static Step<DomNode, RenderNode> processElement(DomNode node, HtmlContext context) {
        boolean fragmentFromNameAttribute = false;

        ComputedStyle computed = context.styleData()
                .computedStyle(new ComputedStyle(), node, context.useDocCss());
        if (computed.display().value() == Display.NONE) {
            return TreeMapReduce.nothing();
        }
        ComputedStyle computedBefore = computed.contentBefore();
        ComputedStyle computedAfter = computed.contentAfter();

        Step<DomNode, RenderNode> result;
        // Only HTML elements, and the SVG root, are given special treatment.
        String name = DomNode.HTML_NS.equals(node.namespace()) ? node.name() : null;

        if (node.isSvgElement("svg")) {
            // Inline SVG: look for a <title> child for the title.
            String title = null;
            for (DomNode child : node.children()) {
                if (child.kind() == DomNode.Kind.ELEMENT) {
                    if (child.isSvgElement("title")) {
                        StringBuilder titleText = new StringBuilder();
                        for (DomNode subNode : child.children()) {
                            if (subNode.kind() == DomNode.Kind.TEXT) {
                                titleText.append(subNode.text());
                            }
                        }
                        title = titleText.toString();
                    } else {
                        // The first item has to be <title>.
                        break;
                    }
                }
            }
            result = new Step.Finished<>(RenderNode.styled(
                    new RenderNodeInfo.Svg(title == null ? "" : title), computed));
        } else if (name == null) {
            // An element of another namespace is treated like an unknown element.
            result = pendingNoEmpty(node, children ->
                    RenderNode.styled(new RenderNodeInfo.Container(children), computed));
        } else {
            switch (name) {
                case "html":
                case "body":
                    // Process children, but don't add anything.
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Container(children), computed));
                    break;
                case "link":
                case "meta":
                case "hr":
                case "script":
                case "style":
                case "head":
                    // Ignore the head and its children.
                    result = TreeMapReduce.nothing();
                    break;
                case "span":
                    // Process children, but don't add anything.
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Container(children), computed));
                    break;
                case "a": {
                    String target = null;
                    fragmentFromNameAttribute = true;
                    for (Attribute attribute : node.attributes()) {
                        if (attribute.name().equals("href")) {
                            target = attribute.value();
                            break;
                        }
                    }
                    String href = target;
                    if (href != null) {
                        result = new Step.Pending<>(node.children(), children -> {
                            for (RenderNode child : children) {
                                if (!child.isShallowEmpty()) {
                                    return RenderNode.styled(
                                            new RenderNodeInfo.Link(href, children), computed);
                                }
                            }
                            return null;
                        }, null, null);
                    } else {
                        result = pending(node, children -> RenderNode.styled(
                                new RenderNodeInfo.Container(children), computed));
                    }
                    break;
                }
                case "em":
                case "i":
                case "ins":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Em(children), computed));
                    break;
                case "strong":
                case "b":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Strong(children), computed));
                    break;
                case "s":
                case "del":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Strikeout(children), computed));
                    break;
                case "code":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Code(children), computed));
                    break;
                case "img": {
                    String title = null;
                    String src = null;
                    for (Attribute attribute : node.attributes()) {
                        if (attribute.name().equals("alt") && !attribute.value().isEmpty()) {
                            title = attribute.value();
                        }
                        if (attribute.name().equals("src") && !attribute.value().isEmpty()) {
                            src = attribute.value();
                        }
                        if (title != null && src != null) {
                            break;
                        }
                    }
                    // Ignore <img> without src.
                    if (src != null) {
                        result = new Step.Finished<>(RenderNode.styled(
                                new RenderNodeInfo.Img(src, title == null ? "" : title), computed));
                    } else {
                        result = TreeMapReduce.nothing();
                    }
                    break;
                }
                case "h1":
                case "h2":
                case "h3":
                case "h4":
                case "h5":
                case "h6": {
                    long level = name.charAt(1) - '0';
                    result = pending(node, children -> RenderNode.styled(
                            new RenderNodeInfo.Header(level, children), computed));
                    break;
                }
                case "p":
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Block(children), computed));
                    break;
                case "li":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.ListItem(children), computed));
                    break;
                case "sup":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Sup(children), computed));
                    break;
                case "div":
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Div(children), computed));
                    break;
                case "pre":
                    result = pending(node, children -> {
                        ComputedStyle preStyle = computed;
                        preStyle.whiteSpace().maybeUpdate(false, StyleOrigin.AGENT,
                                new Specificity(), WhiteSpace.PRE);
                        preStyle.setInternalPre(true);
                        return RenderNode.styled(new RenderNodeInfo.Block(children), preStyle);
                    });
                    break;
                case "br":
                    result = new Step.Finished<>(
                            RenderNode.styled(RenderNodeInfo.Break.INSTANCE, computed));
                    break;
                case "wbr":
                    result = new Step.Finished<>(RenderNode.styled(
                            new RenderNodeInfo.Text(ZERO_WIDTH_SPACE), computed));
                    break;
                case "table":
                    result = tableToRenderTree(node, computed);
                    break;
                case "thead":
                case "tbody":
                    result = tbodyToRenderTree(node, computed);
                    break;
                case "tr":
                    result = trToRenderTree(node, computed);
                    break;
                case "th":
                case "td":
                    result = tdToRenderTree(node, computed);
                    break;
                case "blockquote":
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.BlockQuote(children), computed));
                    break;
                case "ul":
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Ul(children), computed));
                    break;
                case "ol": {
                    long start = 1;
                    for (Attribute attribute : node.attributes()) {
                        if (attribute.name().equals("start")) {
                            start = parseI64(attribute.value(), 1);
                            break;
                        }
                    }
                    long listStart = start;
                    result = pendingNoEmpty(node, children -> {
                        // There can be extra nodes which aren't list items (like whitespace text
                        // nodes), which need filtering out to avoid messing up the rendering.
                        List<RenderNode> items = new ArrayList<>();
                        for (RenderNode child : children) {
                            if (child.info() instanceof RenderNodeInfo.ListItem) {
                                items.add(child);
                            }
                        }
                        return RenderNode.styled(new RenderNodeInfo.Ol(listStart, items), computed);
                    });
                    break;
                }
                case "dl":
                    result = pendingNoEmpty(node, children -> {
                        // There can be extra nodes which aren't terms or definitions (like
                        // whitespace text nodes), which need filtering out.
                        List<RenderNode> items = new ArrayList<>();
                        for (RenderNode child : children) {
                            if (child.info() instanceof RenderNodeInfo.Dt
                                    || child.info() instanceof RenderNodeInfo.Dd) {
                                items.add(child);
                            }
                        }
                        return RenderNode.styled(new RenderNodeInfo.Dl(items), computed);
                    });
                    break;
                case "dt":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Dt(children), computed));
                    break;
                case "dd":
                    result = pending(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Dd(children), computed));
                    break;
                default:
                    result = pendingNoEmpty(node, children ->
                            RenderNode.styled(new RenderNodeInfo.Container(children), computed));
                    break;
            }
        }

        String fragment = null;
        for (Attribute attribute : node.attributes()) {
            if (attribute.name().equals("id")
                    || (fragmentFromNameAttribute && attribute.name().equals("name"))) {
                fragment = attribute.value();
                break;
            }
        }

        if (computedBefore != null || computedAfter != null) {
            result = wrapPseudoContent(result, computedBefore, computedAfter);
        }

        if (fragment == null) {
            return result;
        }
        String fragmentName = fragment;
        if (result instanceof Step.Finished<DomNode, RenderNode> finished) {
            return new Step.Finished<>(insertChild(
                    RenderNode.of(new RenderNodeInfo.FragStart(fragmentName)), finished.value(),
                    ChildPosition.START));
        }
        if (result instanceof Step.Nothing) {
            return new Step.Finished<>(
                    RenderNode.of(new RenderNodeInfo.FragStart(fragmentName)));
        }
        Step.Pending<DomNode, RenderNode> pending =
                (Step.Pending<DomNode, RenderNode>) result;
        return new Step.Pending<>(pending.children(), children -> {
            RenderNode fragmentNode = RenderNode.of(new RenderNodeInfo.FragStart(fragmentName));
            RenderNode inner = pending.reducer().reduce(children);
            if (inner == null) {
                return fragmentNode;
            }
            return insertChild(fragmentNode, inner, ChildPosition.START);
        }, pending.before(), pending.after());
    }

    private static Step<DomNode, RenderNode> wrapPseudoContent(Step<DomNode, RenderNode> result,
            ComputedStyle computedBefore, ComputedStyle computedAfter) {
        if (result instanceof Step.Finished<DomNode, RenderNode> finished) {
            return new Step.Finished<>(
                    insertPseudoContent(finished.value(), computedBefore, computedAfter));
        }
        if (result instanceof Step.Nothing) {
            // There is nothing to wrap.
            return result;
        }
        Step.Pending<DomNode, RenderNode> pending = (Step.Pending<DomNode, RenderNode>) result;
        return new Step.Pending<>(pending.children(), children -> {
            RenderNode node = pending.reducer().reduce(children);
            if (node == null) {
                return null;
            }
            return insertPseudoContent(node, computedBefore, computedAfter);
        }, pending.before(), pending.after());
    }

    private static RenderNode insertPseudoContent(RenderNode node, ComputedStyle computedBefore,
            ComputedStyle computedAfter) {
        RenderNode result = node;
        if (computedBefore != null) {
            PseudoContent content = computedBefore.content().value();
            if (content != null) {
                result = insertChild(RenderNode.of(new RenderNodeInfo.Text(content.text())),
                        result, ChildPosition.START);
            }
        }
        if (computedAfter != null) {
            PseudoContent content = computedAfter.content().value();
            if (content != null) {
                result = insertChild(RenderNode.of(new RenderNodeInfo.Text(content.text())),
                        result, ChildPosition.END);
            }
        }
        return result;
    }

    /**
     * Prepends or appends a generated node to an existing render node.
     *
     * <p>For block elements the node is inserted at the front of their children, as otherwise
     * the renderer is liable to drop a fragment start marker before the new line indicating the
     * end of the previous paragraph.  For a container the same is done just to make the data
     * less pointlessly nested.
     */
    private static RenderNode insertChild(RenderNode newChild, RenderNode original,
            ChildPosition position) {
        List<RenderNode> children = switch (original.info()) {
            case RenderNodeInfo.Block block -> block.children();
            case RenderNodeInfo.ListItem item -> item.children();
            case RenderNodeInfo.Dd dd -> dd.children();
            case RenderNodeInfo.Dt dt -> dt.children();
            case RenderNodeInfo.Dl dl -> dl.children();
            case RenderNodeInfo.Div div -> div.children();
            case RenderNodeInfo.BlockQuote quote -> quote.children();
            case RenderNodeInfo.Container container -> container.children();
            case RenderNodeInfo.TableCell cell -> cell.cell().content();
            default -> null;
        };
        if (children != null) {
            if (position == ChildPosition.START) {
                children.add(0, newChild);
            } else {
                children.add(newChild);
            }
            return original;
        }
        // For table rows and tables, push down if there's any content.
        if (original.info() instanceof RenderNodeInfo.TableRow row) {
            if (!row.row().cells().isEmpty()) {
                insertIntoCell(row.row().cells().get(0), newChild, position);
            }
            return original;
        }
        List<RenderTableRow> rows = switch (original.info()) {
            case RenderNodeInfo.TableBody body -> body.rows();
            case RenderNodeInfo.Table table -> table.table().rows();
            default -> null;
        };
        if (rows != null) {
            if (!rows.isEmpty() && !rows.get(0).cells().isEmpty()) {
                insertIntoCell(rows.get(0).cells().get(0), newChild, position);
            }
            return original;
        }
        // For anything else, just make a new container with the new node and the original one.
        List<RenderNode> container = new ArrayList<>();
        if (position == ChildPosition.START) {
            container.add(newChild);
            container.add(original);
        } else {
            container.add(original);
            container.add(newChild);
        }
        return RenderNode.of(new RenderNodeInfo.Container(container));
    }

    private static void insertIntoCell(RenderTableCell cell, RenderNode newChild,
            ChildPosition position) {
        if (position == ChildPosition.START) {
            cell.content().add(0, newChild);
        } else {
            cell.content().add(newChild);
        }
    }

    private static Step<DomNode, RenderNode> tableToRenderTree(DomNode node,
            ComputedStyle computed) {
        return pending(node, children -> {
            List<RenderTableRow> rows = new ArrayList<>();
            for (RenderNode child : children) {
                if (child.info() instanceof RenderNodeInfo.TableBody body) {
                    rows.addAll(body.rows());
                }
            }
            if (rows.isEmpty()) {
                return null;
            }
            return RenderNode.styled(new RenderNodeInfo.Table(new RenderTable(rows)), computed);
        });
    }

    private static Step<DomNode, RenderNode> tbodyToRenderTree(DomNode node,
            ComputedStyle computed) {
        return pendingNoEmpty(node, children -> {
            List<RenderTableRow> rows = new ArrayList<>();
            for (RenderNode child : children) {
                if (child.info() instanceof RenderNodeInfo.TableRow row) {
                    rows.add(row.row());
                }
            }

            // Handle colspan=0 by replacing it: for each row, note whether it has a zero colspan
            // and how many columns it covers otherwise.
            long maxColumns = 1;
            boolean[] hasZero = new boolean[rows.size()];
            long[] numCols = new long[rows.size()];
            for (int i = 0; i < rows.size(); i++) {
                boolean zero = false;
                long columns = 0;
                for (RenderTableCell cell : rows.get(i).cells()) {
                    zero = zero || cell.colspan() == 0;
                    // Treat the column as having colspan 1 for initial counting.
                    columns += Usize.max(cell.colspan(), 1);
                }
                hasZero[i] = zero;
                numCols[i] = columns;
                if (i == 0 || Usize.gt(columns, maxColumns)) {
                    maxColumns = columns;
                }
            }

            for (int i = 0; i < rows.size(); i++) {
                // Note this won't be sensible if more than one column has colspan=0, but that's
                // not very well defined anyway.
                if (hasZero[i]) {
                    for (RenderTableCell cell : rows.get(i).cells()) {
                        if (cell.colspan() == 0) {
                            // One more because the column was counted as one to start with.
                            cell.setColspan(maxColumns - numCols[i] + 1);
                        }
                    }
                }
            }

            return RenderNode.styled(new RenderNodeInfo.TableBody(rows), computed);
        });
    }

    private static Step<DomNode, RenderNode> trToRenderTree(DomNode node, ComputedStyle computed) {
        return pending(node, children -> {
            List<RenderTableCell> cells = new ArrayList<>();
            for (RenderNode child : children) {
                if (child.info() instanceof RenderNodeInfo.TableCell cell) {
                    cells.add(cell.cell());
                }
            }
            RenderTableRow row = new RenderTableRow(cells, computed.copy());
            return RenderNode.styled(new RenderNodeInfo.TableRow(row, false), computed);
        });
    }

    private static Step<DomNode, RenderNode> tdToRenderTree(DomNode node, ComputedStyle computed) {
        long colspan = 1;
        long rowspan = 1;
        for (Attribute attribute : node.attributes()) {
            if (attribute.name().equals("colspan")) {
                colspan = parseUsize(attribute.value(), 1);
            }
            if (attribute.name().equals("rowspan")) {
                rowspan = Usize.max(parseUsize(attribute.value(), 1), 1);
            }
        }
        long cellColspan = colspan;
        long cellRowspan = rowspan;
        return pending(node, children -> {
            RenderTableCell cell = new RenderTableCell(cellColspan, cellRowspan, children,
                    computed.copy());
            return RenderNode.styled(new RenderNodeInfo.TableCell(cell), computed);
        });
    }

    private static Step<DomNode, RenderNode> pending(DomNode node,
            TreeMapReduce.Reducer<RenderNode> reducer) {
        return new Step.Pending<>(node.children(), reducer, null, null);
    }

    private static Step<DomNode, RenderNode> pendingNoEmpty(DomNode node,
            TreeMapReduce.Reducer<RenderNode> reducer) {
        return new Step.Pending<>(node.children(), children -> {
            if (children.isEmpty()) {
                return null;
            }
            return reducer.reduce(children);
        }, null, null);
    }

    private static long parseI64(String text, long fallback) {
        try {
            return Long.parseLong(text);
        } catch (NumberFormatException e) {
            return fallback;
        }
    }

    private static long parseUsize(String text, long fallback) {
        try {
            return Long.parseUnsignedLong(text.startsWith("+") ? text.substring(1) : text);
        } catch (NumberFormatException e) {
            return fallback;
        }
    }
}
