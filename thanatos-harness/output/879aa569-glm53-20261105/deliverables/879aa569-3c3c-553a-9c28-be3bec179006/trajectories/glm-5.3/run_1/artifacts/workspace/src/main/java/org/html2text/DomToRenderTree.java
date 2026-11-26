package org.html2text;

import java.util.ArrayList;
import java.util.List;

import org.html2text.css.StyleData;
import org.html2text.dom.Dom;
import org.html2text.RenderNode.Info;
import org.html2text.RenderTree;
import org.html2text.util.Text;

import org.jsoup.nodes.Element;
import org.jsoup.nodes.Node;
import org.jsoup.nodes.TextNode;

/**
 * Turning a DOM document into the render tree: one node at a time, each node
 * computing its style from the style data and the rules which match it.
 */
final class DomToRenderTree {
    private DomToRenderTree() {
    }

    /** A node of the DOM to process, with the style of its parent. */
    private record RenderInput(Node handle, ComputedStyle parentStyle) {

        /** The children of this node, each with the same parent style. */
        List<RenderInput> children() {
            List<RenderInput> out = new ArrayList<>();
            for (Node child : Dom.children(handle)) {
                out.add(new RenderInput(child, parentStyle));
            }
            return out;
        }
    }

    /** Turn a DOM document into a render tree. */
    static RenderTree domToRenderTreeWithContext(Node handle, HtmlContext context)
            throws HtmlError {
        if (context.useDocCss) {
            StyleData docStyleData = StyleData.domToStylesheet(handle);
            docStyleData.merge(context.styleData);
            context.styleData = docStyleData;
        }

        ComputedStyle parentStyle = new ComputedStyle();
        RenderNode result = Render.treeMapReduce(context, new RenderInput(handle, parentStyle),
                (ctx, input) -> processDomNode(input, ctx));
        if (result == null) {
            throw HtmlError.of(HtmlError.Kind.FAIL);
        }
        return new RenderTree(result);
    }

    /** A deferred result, taking the node's children. */
    private static <R> Render.TreeMapResult<HtmlContext, RenderInput, R> pending(RenderInput input,
            Render.Reducer<HtmlContext, RenderInput, R> f) {
        return new Render.TreeMapResult.PendingChildren<>(input.children(), f, null, null);
    }

    /** A deferred result which is dropped if it has no children. */
    private static <R> Render.TreeMapResult<HtmlContext, RenderInput, R> pendingNoempty(
            RenderInput input, Render.Reducer<HtmlContext, RenderInput, R> f) {
        return new Render.TreeMapResult.PendingChildren<>(input.children(),
                (ctx, children) -> children.isEmpty() ? null : f.apply(ctx, children), null, null);
    }

    /** Process one DOM node. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> processDomNode(
            RenderInput input, HtmlContext context) throws HtmlError {
        Node handle = input.handle();
        switch (Dom.kind(handle)) {
            case DOCUMENT:
                return pending(input, (ctx, cs) -> RenderNode.of(new Info.Container(cs)));
            case COMMENT:
                return new Render.TreeMapResult.Nothing<>();
            case ELEMENT:
                return processElement(input, context, (Element) handle);
            case TEXT:
                return new Render.TreeMapResult.Finished<>(
                        RenderNode.of(new Info.Text(Dom.text(handle))));
            default:
                return new Render.TreeMapResult.Nothing<>();
        }
    }

    /** Process one DOM element. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> processElement(
            RenderInput input, HtmlContext context, Element element) throws HtmlError {
        boolean useDocCss = context.useDocCss;
        ComputedStyle computed = context.styleData.computedStyle(input.parentStyle(), element,
                useDocCss);
        if (computed.display().orElse(ComputedStyle.Display.OTHER)
                == ComputedStyle.Display.NONE) {
            return new Render.TreeMapResult.Nothing<>();
        }

        ComputedStyle computedBefore = computed.contentBefore();
        ComputedStyle computedAfter = computed.contentAfter();

        boolean fragFromNameAttr = false;
        String name = Dom.localName(element);
        boolean isHtml = Dom.isHtml(element);
        boolean isSvg = Dom.isSvg(element);

        Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> result;
        if (isSvg && name.equals("svg")) {
            // Inline SVG: look for a <title> child for the title.
            String title = null;
            for (Node node : Dom.children(element)) {
                if (node instanceof Element child) {
                    if (Dom.isSvg(child) && Dom.localName(child).equals("title")) {
                        StringBuilder titleStr = new StringBuilder();
                        for (Node subnode : Dom.children(child)) {
                            if (Dom.kind(subnode) == Dom.NodeKind.TEXT) {
                                titleStr.append(Dom.text(subnode));
                            }
                        }
                        title = titleStr.toString();
                    } else {
                        // The first item has to be <title>
                        break;
                    }
                }
            }
            result = new Render.TreeMapResult.Finished<>(
                    RenderNode.styled(new Info.Svg(title == null ? "" : title), computed));
        } else if (!isHtml) {
            // Elements in other namespaces are treated as unknown containers.
            result = pendingNoempty(input,
                    (ctx, cs) -> RenderNode.styled(new Info.Container(cs), computed));
        } else {
            switch (name) {
                case "html", "body" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Container(cs), computed));
                case "link", "meta", "hr", "script", "style", "head" -> {
                    // Ignore the head and its children.
                    return new Render.TreeMapResult.Nothing<>();
                }
                case "span" -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Container(cs), computed));
                case "a" -> {
                    fragFromNameAttr = true;
                    String target = null;
                    for (Dom.Attribute attr : Dom.attributes(element)) {
                        if (attr.name().equals("href")) {
                            target = attr.value();
                            break;
                        }
                    }
                    String href = target;
                    if (href != null) {
                        result = pending(input, (ctx, cs) -> {
                            boolean any = false;
                            for (RenderNode c : cs) {
                                if (!c.isShallowEmpty()) {
                                    any = true;
                                    break;
                                }
                            }
                            if (any) {
                                return RenderNode.styled(new Info.Link(href, cs), computed);
                            }
                            return null;
                        });
                    } else {
                        result = pending(input,
                                (ctx, cs) -> RenderNode.styled(new Info.Container(cs), computed));
                    }
                }
                case "em", "i", "ins" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Em(cs), computed));
                case "strong", "b" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Strong(cs), computed));
                case "s", "del" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Strikeout(cs), computed));
                case "code" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Code(cs), computed));
                case "img" -> {
                    String title = null;
                    String src = null;
                    for (Dom.Attribute attr : Dom.attributes(element)) {
                        if (attr.name().equals("alt") && !attr.value().isEmpty()) {
                            title = attr.value();
                        }
                        if (attr.name().equals("src") && !attr.value().isEmpty()) {
                            src = attr.value();
                        }
                        if (title != null && src != null) {
                            break;
                        }
                    }
                    if (src != null) {
                        result = new Render.TreeMapResult.Finished<>(RenderNode.styled(
                                new Info.Img(src, title == null ? "" : title), computed));
                    } else {
                        // Ignore <img> without src.
                        result = new Render.TreeMapResult.Nothing<>();
                    }
                }
                case "h1", "h2", "h3", "h4", "h5", "h6" -> {
                    int level = Integer.parseInt(name.substring(1));
                    result = pending(input,
                            (ctx, cs) -> RenderNode.styled(new Info.Header(level, cs), computed));
                }
                case "p" -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Block(cs), computed));
                case "li" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.ListItem(cs), computed));
                case "sup" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Sup(cs), computed));
                case "div" -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Div(cs), computed));
                case "pre" -> {
                    ComputedStyle preComputed = computed;
                    preComputed.pushPre();
                    preComputed.setInternalPre(true);
                    result = pending(input,
                            (ctx, cs) -> RenderNode.styled(new Info.Block(cs), preComputed));
                }
                case "br" -> result = new Render.TreeMapResult.Finished<>(
                        RenderNode.styled(new Info.Break(), computed));
                case "wbr" -> result = new Render.TreeMapResult.Finished<>(
                        RenderNode.styled(new Info.Text("\u200B"), computed));
                case "table" -> result = tableToRenderTree(input, computed);
                case "thead", "tbody" -> result = tbodyToRenderTree(input, computed);
                case "tr" -> result = trToRenderTree(input, computed);
                case "th", "td" -> result = tdToRenderTree(input, computed);
                case "blockquote" -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.BlockQuote(cs), computed));
                case "ul" -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Ul(cs), computed));
                case "ol" -> {
                    long start = 1;
                    for (Dom.Attribute attr : Dom.attributes(element)) {
                        if (attr.name().equals("start")) {
                            start = parseI64(attr.value(), 1);
                            break;
                        }
                    }
                    final long olStart = start;
                    result = pendingNoempty(input, (ctx, cs) -> {
                        // There can be extra nodes which aren't list items,
                        // like whitespace text nodes.
                        List<RenderNode> filtered = new ArrayList<>();
                        for (RenderNode n : cs) {
                            if (n.info instanceof Info.ListItem) {
                                filtered.add(n);
                            }
                        }
                        return RenderNode.styled(new Info.Ol(olStart, filtered), computed);
                    });
                }
                case "dl" -> result = pendingNoempty(input, (ctx, cs) -> {
                    // There can be extra nodes which aren't terms or
                    // definitions, like whitespace text nodes.
                    List<RenderNode> filtered = new ArrayList<>();
                    for (RenderNode n : cs) {
                        if (n.info instanceof Info.Dt || n.info instanceof Info.Dd) {
                            filtered.add(n);
                        }
                    }
                    return RenderNode.styled(new Info.Dl(filtered), computed);
                });
                case "dt" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Dt(cs), computed));
                case "dd" -> result = pending(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Dd(cs), computed));
                default -> result = pendingNoempty(input,
                        (ctx, cs) -> RenderNode.styled(new Info.Container(cs), computed));
            }
        }

        String fragment = null;
        for (Dom.Attribute attr : Dom.attributes(element)) {
            if (attr.name().equals("id") || (fragFromNameAttr && attr.name().equals("name"))) {
                fragment = attr.value();
                break;
            }
        }

        // Insert any pseudo-element content.
        if (computedBefore != null || computedAfter != null) {
            result = wrapWithPseudoContent(result, computedBefore, computedAfter);
        }

        if (fragment == null) {
            return result;
        }
        return insertFragmentStart(result, fragment);
    }

    /** Parse a 64-bit integer, defaulting to the given value. */
    private static long parseI64(String value, long def) {
        if (value.isEmpty()) {
            return def;
        }
        int i = 0;
        boolean negative = false;
        if (value.charAt(0) == '+' || value.charAt(0) == '-') {
            negative = value.charAt(0) == '-';
            i = 1;
        }
        if (i >= value.length()) {
            return def;
        }
        long val = 0;
        boolean overflow = false;
        for (; i < value.length(); i++) {
            char c = value.charAt(i);
            if (c < '0' || c > '9') {
                return def;
            }
            if (!overflow) {
                val = val * 10 + (c - '0');
                if (val < 0) {
                    overflow = true;
                }
            }
        }
        if (overflow) {
            return def;
        }
        return negative ? -val : val;
    }

    /** Wrap a result with the content of pseudo-elements. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode>
            wrapWithPseudoContent(Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> result,
                    ComputedStyle computedBefore, ComputedStyle computedAfter) {
        if (result instanceof Render.TreeMapResult.Finished<HtmlContext, RenderInput, RenderNode> f) {
            return new Render.TreeMapResult.Finished<>(
                    wrapNode(f.result(), computedBefore, computedAfter));
        }
        if (result instanceof Render.TreeMapResult.Nothing<HtmlContext, RenderInput, RenderNode>) {
            return result;
        }
        Render.TreeMapResult.PendingChildren<HtmlContext, RenderInput, RenderNode> pc =
                (Render.TreeMapResult.PendingChildren<HtmlContext, RenderInput, RenderNode>) result;
        return new Render.TreeMapResult.PendingChildren<>(pc.children(), (ctx, ch) -> {
            RenderNode node = pc.cons().apply(ctx, ch);
            if (node == null) {
                return null;
            }
            return wrapNode(node, computedBefore, computedAfter);
        }, pc.prefn(), pc.postfn());
    }

    /** Add the pseudo-element content around a node. */
    private static RenderNode wrapNode(RenderNode node, ComputedStyle computedBefore,
            ComputedStyle computedAfter) {
        if (computedBefore != null && computedBefore.content() != null) {
            node = insertChild(RenderNode.of(new Info.Text(computedBefore.content().text())), node,
                    ChildPosition.START);
        }
        if (computedAfter != null && computedAfter.content() != null) {
            node = insertChild(RenderNode.of(new Info.Text(computedAfter.content().text())), node,
                    ChildPosition.END);
        }
        return node;
    }

    /** Insert a fragment start marker before a result. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode>
            insertFragmentStart(Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> result,
                    String fragname) {
        if (result instanceof Render.TreeMapResult.Finished<HtmlContext, RenderInput,
                RenderNode> f) {
            return new Render.TreeMapResult.Finished<>(insertChild(
                    RenderNode.of(new Info.FragStart(fragname)), f.result(), ChildPosition.START));
        }
        if (result instanceof Render.TreeMapResult.Nothing<HtmlContext, RenderInput, RenderNode>) {
            return new Render.TreeMapResult.Finished<>(
                    RenderNode.of(new Info.FragStart(fragname)));
        }
        Render.TreeMapResult.PendingChildren<HtmlContext, RenderInput, RenderNode> pc =
                (Render.TreeMapResult.PendingChildren<HtmlContext, RenderInput, RenderNode>) result;
        return new Render.TreeMapResult.PendingChildren<>(pc.children(), (ctx, ch) -> {
            RenderNode fragnode = RenderNode.of(new Info.FragStart(fragname));
            RenderNode node = pc.cons().apply(ctx, ch);
            if (node == null) {
                return fragnode;
            }
            return insertChild(fragnode, node, ChildPosition.START);
        }, pc.prefn(), pc.postfn());
    }

    /** Where to insert a child relative to a node. */
    private enum ChildPosition {
        /** At the start. */
        START,
        /** At the end. */
        END
    }

    /**
     * Prepend or append a marker node to an existing node, pushing it down
     * into block elements so that the renderer does not drop it.
     */
    private static RenderNode insertChild(RenderNode newChild, RenderNode orig,
            ChildPosition position) {
        List<RenderNode> children = null;
        if (orig.info instanceof Info.Container c) {
            children = c.children();
        } else if (orig.info instanceof Info.Block c) {
            children = c.children();
        } else if (orig.info instanceof Info.ListItem c) {
            children = c.children();
        } else if (orig.info instanceof Info.Dd c) {
            children = c.children();
        } else if (orig.info instanceof Info.Dt c) {
            children = c.children();
        } else if (orig.info instanceof Info.Dl c) {
            children = c.children();
        } else if (orig.info instanceof Info.Div c) {
            children = c.children();
        } else if (orig.info instanceof Info.BlockQuote c) {
            children = c.children();
        } else if (orig.info instanceof Info.TableCell cell) {
            children = cell.cell().content;
        }
        if (children != null) {
            if (position == ChildPosition.START) {
                children.add(0, newChild);
            } else {
                children.add(newChild);
            }
            return orig;
        }
        if (orig.info instanceof Info.TableRow row) {
            // If the row is empty, then there isn't really anything to attach
            // the fragment start to.
            if (!row.row().cells.isEmpty()) {
                List<RenderNode> content = row.row().cells.get(0).content;
                if (position == ChildPosition.START) {
                    content.add(0, newChild);
                } else {
                    content.add(newChild);
                }
            }
            return orig;
        }
        if (orig.info instanceof Info.TableBody body) {
            if (!body.rows().isEmpty()) {
                insertIntoRow(body.rows().get(0), newChild, position);
            }
            return orig;
        }
        if (orig.info instanceof Info.Table table) {
            if (!table.table().rows.isEmpty()) {
                insertIntoRow(table.table().rows.get(0), newChild, position);
            }
            return orig;
        }
        // For anything else, just make a new container with the new child
        // node and the original one.
        List<RenderNode> both = new ArrayList<>();
        if (position == ChildPosition.START) {
            both.add(newChild);
            both.add(orig);
        } else {
            both.add(orig);
            both.add(newChild);
        }
        return RenderNode.of(new Info.Container(both));
    }

    /** Insert a marker into the first cell of a row. */
    private static void insertIntoRow(RenderNode.RenderTableRow row, RenderNode newChild,
            ChildPosition position) {
        if (row.cells.isEmpty()) {
            return;
        }
        List<RenderNode> content = row.cells.get(0).content;
        if (position == ChildPosition.START) {
            content.add(0, newChild);
        } else {
            content.add(newChild);
        }
    }

    /** Convert a table into a render node. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> tableToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pending(input, (ctx, rowset) -> {
            List<RenderNode.RenderTableRow> rows = new ArrayList<>();
            for (RenderNode bodynode : rowset) {
                if (bodynode.info instanceof Info.TableBody body) {
                    rows.addAll(body.rows());
                }
                // Anything else found in a table is ignored.
            }
            if (rows.isEmpty()) {
                return null;
            }
            return RenderNode.styled(
                    new Info.Table(new RenderNode.RenderTable(rows)), computed);
        });
    }

    /** Add rows from a thead or tbody. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> tbodyToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pendingNoempty(input, (ctx, rowchildren) -> {
            List<RenderNode.RenderTableRow> rows = new ArrayList<>();
            for (RenderNode rownode : rowchildren) {
                if (rownode.info instanceof Info.TableRow row) {
                    rows.add(row.row());
                }
                // Anything else is ignored.
            }

            // Handle colspan=0 by replacing it.  For each row, whether any
            // cell has colspan 0, and the sum of the colspans (counting a
            // colspan of 0 as 1).
            List<int[]> numColumns = new ArrayList<>();
            for (RenderNode.RenderTableRow row : rows) {
                boolean hasZero = false;
                int sum = 0;
                for (RenderNode.RenderTableCell cell : row.cells) {
                    if (cell.colspan == 0) {
                        hasZero = true;
                    }
                    sum += Math.max(cell.colspan, 1);
                }
                numColumns.add(new int[] { hasZero ? 1 : 0, sum });
            }
            int maxColumns = 1;
            for (int[] nc : numColumns) {
                maxColumns = Math.max(maxColumns, nc[1]);
            }

            for (int i = 0; i < rows.size(); i++) {
                // This won't be sensible if more than one column has
                // colspan=0, but that's not very well defined anyway.
                if (numColumns.get(i)[0] != 0) {
                    for (RenderNode.RenderTableCell cell : rows.get(i).cells) {
                        if (cell.colspan == 0) {
                            // +1 because we said it had 1 to start with
                            cell.colspan = maxColumns - numColumns.get(i)[1] + 1;
                        }
                    }
                }
            }
            return RenderNode.styled(new Info.TableBody(rows), computed);
        });
    }

    /** Convert a table row to a render node. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> trToRenderTree(
            RenderInput input, ComputedStyle computed) {
        return pending(input, (ctx, cellnodes) -> {
            List<RenderNode.RenderTableCell> cells = new ArrayList<>();
            for (RenderNode cellnode : cellnodes) {
                if (cellnode.info instanceof Info.TableCell cell) {
                    cells.add(cell.cell());
                }
                // Anything else is ignored.
            }
            RenderNode.RenderTableRow row = new RenderNode.RenderTableRow(cells, null,
                    computed);
            return RenderNode.styled(new Info.TableRow(row, false), computed);
        });
    }

    /** Convert a single table cell to a render node. */
    private static Render.TreeMapResult<HtmlContext, RenderInput, RenderNode> tdToRenderTree(
            RenderInput input, ComputedStyle computed) {
        int[] span = { 1, 1 };
        for (Dom.Attribute attr : Dom.attributes((Element) input.handle())) {
            if (attr.name().equals("colspan")) {
                span[0] = parseUsize(attr.value(), 1);
            }
            if (attr.name().equals("rowspan")) {
                span[1] = Math.max(parseUsize(attr.value(), 1), 1);
            }
        }
        return pending(input, (ctx, children) -> RenderNode.styled(
                new Info.TableCell(new RenderNode.RenderTableCell(span[0], span[1], children,
                        computed, false)), computed));
    }

    /** Parse a non-negative integer, defaulting to the given value. */
    private static int parseUsize(String value, int def) {
        Integer parsed = Text.parseUsize(value);
        return parsed == null ? def : parsed;
    }
}
