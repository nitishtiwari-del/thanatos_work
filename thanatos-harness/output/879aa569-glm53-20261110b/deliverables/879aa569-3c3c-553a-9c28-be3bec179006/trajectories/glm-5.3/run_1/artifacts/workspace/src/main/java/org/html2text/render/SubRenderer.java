// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.List;

import org.html2text.Colour;
import org.html2text.Html2TextError;
import org.html2text.RustPanic;
import org.html2text.USize;
import org.html2text.UnicodeWidth;
import org.html2text.WhiteSpace;
import org.html2text.config.ImageRenderMode;
import org.html2text.config.RenderOptions;

/**
 * A renderer which just outputs plain text with annotations depending on a
 * decorator.
 */
public final class SubRenderer<A> {
    /** State for a cell we're outputting to the lines. */
    private static final class LineSet<A> {
        private long pos;
        private final long width;
        private long rowspan;
        private final Deque<RenderLine<List<A>>> lines = new ArrayDeque<>();

        LineSet(long pos, long width, long rowspan) {
            this.pos = pos;
            this.width = width;
            this.rowspan = rowspan;
        }

        private long cellHeight() {
            long totLines = lines.size();
            if (rowspan == 1) {
                return totLines;
            }
            // Divide the height by the rowspan. We are only counting the
            // space between the horizontal borders, so want to subtract those
            // before dividing. However we also want to round up, so it turns
            // out that we would add the same value back, which neatly cancels
            // out.
            return totLines / rowspan;
        }
    }

    private final long width;
    /** The rendering options. */
    public final RenderOptions options;
    private final List<RenderLine<List<A>>> lines = new ArrayList<>();
    private final List<TaggedLine.Element<List<A>>> pendingFrags = new ArrayList<>();
    private boolean atBlockEnd;
    private WrappedBlock<A> wrapping;
    private final TextDecorator<A> decorator;
    private final List<A> annStack = new ArrayList<>();
    private final List<java.util.function.UnaryOperator<String>> textFilterStack =
            new ArrayList<>();
    private int preDepth;
    private final List<WhiteSpace> wsStack = new ArrayList<>();
    /** Parts of table cells which overhang from the last row (because of rowspan). */
    private final List<LineSet<A>> overhangCells = new ArrayList<>();

    /** Construct a new empty SubRenderer. */
    public SubRenderer(long width, RenderOptions options, TextDecorator<A> decorator) {
        this.width = width;
        this.options = options;
        this.decorator = decorator;
    }

    /** Render links as lines. */
    public List<TaggedLine<A>> finalise(List<String> links) {
        if (options.includeLinkFootnotes) {
            return decorator.finalise(links);
        }
        return decorator.finalise(new ArrayList<>());
    }

    /** The current width in character cells. */
    public long width() {
        return width;
    }

    /** Append a line to the output, prepending any pending fragments. */
    private void addLine(RenderLine<List<A>> line) {
        if (!pendingFrags.isEmpty() && !line.isBorder()) {
            TaggedLine<List<A>> tl = new TaggedLine<>();
            List<TaggedLine.Element<List<A>>> frags = new ArrayList<>(pendingFrags);
            pendingFrags.clear();
            for (TaggedLine.Element<List<A>> frag : frags) {
                tl.push(frag);
            }
            for (TaggedLine.Element<List<A>> part : line.text.removeItems()) {
                tl.push(part);
            }
            line = RenderLine.ofText(tl);
        }
        if (options.padBlockWidth) {
            TaggedLine<List<A>> tl = line.intoTaggedLine();
            tl.padTo(width, new ArrayList<>(annStack));
            line = RenderLine.ofText(tl);
        }
        lines.add(line);
    }

    /** Append multiple lines to the output. */
    private void extendLines(Iterable<RenderLine<List<A>>> newLines) {
        for (RenderLine<List<A>> line : newLines) {
            addLine(line);
        }
    }

    /** Flushes the current wrapped block into the lines. */
    public void flushWrapping() throws Html2TextError {
        if (wrapping != null) {
            WrappedBlock<A> block = wrapping;
            wrapping = null;
            List<TaggedLine.Element<List<A>>> frags = block.takeTrailingFragments();
            for (TaggedLine<List<A>> line : block.intoLines()) {
                addLine(RenderLine.ofText(line));
            }
            pendingFrags.addAll(frags);
        }
    }

    /** Consumes this renderer and returns a multiline string with the result. */
    public String intoString() throws Html2TextError {
        flushWrapping();
        StringBuilder result = new StringBuilder();
        for (RenderLine<List<A>> line : lines) {
            result.append(line.toString());
            result.append('\n');
        }
        return result.toString();
    }

    /** Returns the lines of rendered text. */
    public List<RenderLine<List<A>>> intoLines() throws Html2TextError {
        flushWrapping();
        return lines;
    }

    /** Wrap links to width. */
    public void fmtLinks(List<TaggedLine<A>> links) throws Html2TextError {
        for (TaggedLine<A> line : links) {
            // Hard wrap.
            long pos = 0;
            TaggedLine<List<A>> wrappedLine = new TaggedLine<>();
            for (TaggedLine.TaggedString<A> ts : line.taggedStrings()) {
                // This is probably an invalid URL to start with.
                String s = ts.s.replace("\n", " ");
                List<A> tag = new ArrayList<>();
                tag.add(ts.tag);
                long strWidth = UnicodeWidth.strWidth(s);
                if (options.wrapLinks && USize.gt(pos + strWidth, width)) {
                    // Split the string and start a new line.
                    StringBuilder buf = new StringBuilder();
                    int i = 0;
                    while (i < s.length()) {
                        int cp = s.codePointAt(i);
                        i += Character.charCount(cp);
                        Integer cwBoxed = UnicodeWidth.widthOf(cp);
                        long cw = cwBoxed == null ? 0 : cwBoxed;
                        if (USize.gt(pos + cw, width)) {
                            if (buf.length() > 0) {
                                wrappedLine.pushStr(new TaggedLine.TaggedString<>(
                                        buf.toString(), new ArrayList<>(tag)));
                                buf.setLength(0);
                            }
                            addLine(RenderLine.ofText(wrappedLine));
                            wrappedLine = new TaggedLine<>();
                            pos = 0;
                        }
                        pos += cw;
                        buf.appendCodePoint(cp);
                    }
                    wrappedLine.pushStr(new TaggedLine.TaggedString<>(buf.toString(), tag));
                } else {
                    wrappedLine.pushStr(new TaggedLine.TaggedString<>(s, tag));
                    pos += strWidth;
                }
            }
            addLine(RenderLine.ofText(wrappedLine));
        }
    }

    private void addHorizontalLine(BorderHoriz<List<A>> line) throws Html2TextError {
        flushWrapping();
        addLine(RenderLine.ofBorder(line));
    }

    /** The width for a sub-block, given a prefix and a minimum width. */
    public long widthMinus(long prefixLen, long minWidth) throws Html2TextError {
        long newWidth = USize.saturatingSub(width, prefixLen);
        if (USize.lt(newWidth, minWidth) && !options.allowWidthOverflow) {
            throw Html2TextError.tooNarrow();
        }
        return USize.max(newWidth, minWidth);
    }

    private WhiteSpace wsMode() {
        return wsStack.isEmpty() ? WhiteSpace.NORMAL : wsStack.get(wsStack.size() - 1);
    }

    /** Add an empty line to the output (i.e. between blocks). */
    public void addEmptyLine() throws Html2TextError {
        flushWrapping();
        addLine(RenderLine.ofText(new TaggedLine<>()));
        atBlockEnd = false;
    }

    /** Create a sub-renderer for nested blocks. */
    public SubRenderer<A> newSubRenderer(long width) {
        SubRenderer<A> result = new SubRenderer<>(width, options.copy(),
                decorator.makeSubblockDecorator());
        result.annStack.addAll(annStack);
        return result;
    }

    /** Start a new block. */
    public void startBlock() throws Html2TextError {
        flushWrapping();
        boolean anyContent = false;
        for (RenderLine<List<A>> line : lines) {
            if (line.hasContent()) {
                anyContent = true;
                break;
            }
        }
        if (anyContent) {
            addEmptyLine();
        }
        atBlockEnd = false;
    }

    /** Start a new table. */
    public void startTable() throws Html2TextError {
        startBlock();
    }

    /** Start a new line, if necessary (but don't add a new line). */
    public void newLine() throws Html2TextError {
        flushWrapping();
    }

    /** Start a new line. */
    public void newLineHard() throws Html2TextError {
        if (wrapping == null) {
            addEmptyLine();
        } else if (wrapping.wordLen() == 0 && wrapping.lineLen() == 0) {
            addEmptyLine();
        } else {
            flushWrapping();
        }
    }

    /** Add a horizontal table border. */
    public void addHorizontalBorder() throws Html2TextError {
        flushWrapping();
        addLine(RenderLine.ofBorder(BorderHoriz.blank(width, new ArrayList<>(annStack))));
    }

    /** Add a horizontal border which is not the full width. */
    public void addHorizontalBorderWidth(long width) throws Html2TextError {
        flushWrapping();
        addLine(RenderLine.ofBorder(BorderHoriz.blank(width, new ArrayList<>(annStack))));
    }

    /** Update the white-space CSS setting. */
    public void pushWs(WhiteSpace ws) {
        wsStack.add(ws);
    }

    /** End the current white-space setting. */
    public void popWs() {
        if (!wsStack.isEmpty()) {
            wsStack.remove(wsStack.size() - 1);
        }
    }

    /** Begin a preformatted block. */
    public void pushPreformat() {
        preDepth += 1;
    }

    /** End a preformatted block. */
    public void popPreformat() {
        preDepth -= 1;
    }

    /** Mark the end of a block. */
    public void endBlock() {
        atBlockEnd = true;
    }

    private WrappedBlock<A> getWrappingOrInsert() {
        if (wrapping == null) {
            long wwidth;
            if (options.wrapWidth != null) {
                wwidth = USize.min(options.wrapWidth, width);
            } else {
                wwidth = width;
            }
            wrapping = new WrappedBlock<>(wwidth, options.padBlockWidth,
                    options.allowWidthOverflow, new ArrayList<>(annStack));
        }
        return wrapping;
    }

    /** Add some inline text (which should be wrapped) to the current block. */
    public void addInlineText(String text) throws Html2TextError {
        if (!wsMode().preserveWhitespace() && atBlockEnd && allWhitespace(text)) {
            // Ignore whitespace between blocks.
            return;
        }
        if (atBlockEnd) {
            startBlock();
        }
        String filteredText = text;
        for (java.util.function.UnaryOperator<String> filter : textFilterStack) {
            String filtered = filter.apply(filteredText);
            if (filtered != null) {
                filteredText = filtered;
            }
        }
        WhiteSpace wsMode = wsMode();
        WrappedBlock<A> block = getWrappingOrInsert();
        List<A> mainTag;
        List<A> contTag;
        if (preDepth > 0) {
            mainTag = new ArrayList<>(annStack);
            mainTag.add(decorator.decoratePreformatFirst());
            contTag = new ArrayList<>(annStack);
            contTag.add(decorator.decoratePreformatCont());
        } else {
            mainTag = new ArrayList<>(annStack);
            contTag = mainTag;
        }
        block.addText(filteredText, wsMode, mainTag, contTag);
    }

    private static boolean allWhitespace(String text) {
        int i = 0;
        while (i < text.length()) {
            int cp = text.codePointAt(i);
            if (!org.html2text.Chars.isWhitespace(cp)) {
                return false;
            }
            i += Character.charCount(cp);
        }
        return true;
    }

    /** Add a new block from a sub renderer, prefixing every line. */
    public void appendSubrender(SubRenderer<A> other, java.util.Iterator<String> prefixes)
            throws Html2TextError {
        flushWrapping();
        List<A> tag = new ArrayList<>(annStack);
        List<RenderLine<List<A>>> otherLines = other.intoLines();
        List<RenderLine<List<A>>> result = new ArrayList<>();
        int i = 0;
        while (i < otherLines.size() && prefixes.hasNext()) {
            String prefix = prefixes.next();
            RenderLine<List<A>> line = otherLines.get(i);
            if (!line.isBorder()) {
                TaggedLine<List<A>> tline = line.text;
                if (!prefix.isEmpty()) {
                    tline.insertFront(new TaggedLine.TaggedString<>(prefix,
                            new ArrayList<>(tag)));
                }
                result.add(RenderLine.ofText(tline));
            } else {
                TaggedLine<List<A>> tline = new TaggedLine<>();
                tline.pushStr(new TaggedLine.TaggedString<>(prefix, new ArrayList<>(tag)));
                tline.pushStr(new TaggedLine.TaggedString<>(line.border.toString(),
                        new ArrayList<>(tag)));
                result.add(RenderLine.ofText(tline));
            }
            i++;
        }
        extendLines(result);
    }

    /** A column to add to a table row: its renderer and rowspan. */
    public static final class Column<A> {
        /** The rendered cell. */
        public final SubRenderer<A> renderer;
        /** How many rows the cell spans. */
        public final long rowspan;

        /** A column. */
        public Column(SubRenderer<A> renderer, long rowspan) {
            this.renderer = renderer;
            this.rowspan = rowspan;
        }
    }

    /**
     * Append a set of sub renderers joined left-to-right with a vertical
     * line, and add a horizontal line below. If collapse is true, merge the
     * top and bottom borders of the subrenderers with the surrounding ones.
     */
    public void appendColumnsWithBorders(Iterable<Column<A>> cols, boolean collapse)
            throws Html2TextError {
        flushWrapping();

        long totWidth = 0;
        List<LineSet<A>> lineSets = new ArrayList<>();
        for (Column<A> col : cols) {
            long colWidth = col.renderer.width();
            long pos = totWidth;
            totWidth += colWidth + 1;
            LineSet<A> set = new LineSet<>(pos, colWidth, col.rowspan);
            for (RenderLine<List<A>> line : col.renderer.intoLines()) {
                if (!line.isBorder()) {
                    line.text.padTo(colWidth, new ArrayList<>(annStack));
                } else {
                    line.border.stretchTo(colWidth);
                }
                set.lines.add(line);
            }
            lineSets.add(set);
        }

        // Handle overhanging cells from the previous row.
        List<LineSet<A>> overhang = new ArrayList<>(overhangCells);
        overhangCells.clear();
        int lidx = 0;
        long lnextpos = 0;
        for (LineSet<A> ls : overhang) {
            while (lidx < lineSets.size() && USize.lt(lineSets.get(lidx).pos, ls.pos)) {
                long lpos = lineSets.get(lidx).pos;
                lnextpos = lpos + lineSets.get(lidx).width + 1;
                lidx += 1;
            }
            if (lidx >= lineSets.size()) {
                // This row doesn't extend this far.
                if (USize.lt(lnextpos, ls.pos)) {
                    // We need padding.
                    lineSets.add(new LineSet<>(lnextpos,
                            USize.saturatingSub(ls.pos, lnextpos + 1), 1));
                }
                if (USize.gt(ls.pos + ls.width, totWidth)) {
                    // +1 because we subtract one later.
                    totWidth = ls.pos + ls.width + 1;
                }
                lineSets.add(ls);
            } else {
                lineSets.set(lidx, ls);
            }
        }

        // If we haven't added any columns, tot_width will be 0; otherwise it
        // will be one too high for a final unneeded border.
        totWidth = USize.saturatingSub(totWidth, 1);

        BorderHoriz<List<A>> nextBorder = BorderHoriz.blank(totWidth, new ArrayList<>(annStack));

        // Join the vertical lines to all the borders.
        if (!lines.isEmpty()) {
            RenderLine<List<A>> last = lines.get(lines.size() - 1);
            if (last.isBorder()) {
                BorderHoriz<List<A>> prevBorder = last.border;
                long pos = 0;
                for (int i = 0; i < lineSets.size() - 1; i++) {
                    long w = lineSets.get(i).width;
                    prevBorder.joinBelow(pos + w);
                    nextBorder.joinAbove(pos + w);
                    pos += w + 1;
                }
                if (!lineSets.isEmpty()) {
                    // Stretch the previous border if this row is wider.
                    LineSet<A> ls = lineSets.get(lineSets.size() - 1);
                    prevBorder.extendTo(pos + ls.width);
                }
            }
        }

        // If we're collapsing borders, do so.
        String[] columnPadding = new String[lineSets.size()];
        if (collapse) {
            // Collapse any top border.
            long pos = 0;
            for (LineSet<A> ls : lineSets) {
                long w = ls.width;
                boolean startsBorder = !ls.lines.isEmpty() && ls.lines.peekFirst().isBorder();
                if (startsBorder) {
                    if (lines.isEmpty()) {
                        throw RustPanic.of("No previous line");
                    }
                    RenderLine<List<A>> last = lines.get(lines.size() - 1);
                    if (last.isBorder()) {
                        RenderLine<List<A>> line = ls.lines.pollFirst();
                        last.border.mergeFromBelow(line.border, pos);
                    } else {
                        throw RustPanic.unreachable();
                    }
                }
                pos += w + 1;
            }

            // Collapse any bottom border.
            pos = 0;
            for (int colNo = 0; colNo < lineSets.size(); colNo++) {
                LineSet<A> ls = lineSets.get(colNo);
                long w = ls.width;
                if (!ls.lines.isEmpty() && ls.lines.peekLast().isBorder()) {
                    RenderLine<List<A>> line = ls.lines.peekLast();
                    nextBorder.mergeFromAbove(line.border, pos);
                    columnPadding[colNo] = line.border.toVerticalLinesAbove();
                    ls.lines.pollLast();
                }
                pos += w + 1;
            }
        }

        long cellHeight = 0;
        for (LineSet<A> ls : lineSets) {
            cellHeight = USize.max(cellHeight, ls.cellHeight());
        }
        StringBuilder spaces = new StringBuilder();
        for (long i = 0; i < totWidth; i++) {
            spaces.append(' ');
        }
        long lastCellno = USize.saturatingSub(lineSets.size(), 1);
        for (long i = 0; i < cellHeight; i++) {
            TaggedLine<List<A>> line = new TaggedLine<>();
            for (int cellno = 0; cellno < lineSets.size(); cellno++) {
                LineSet<A> ls = lineSets.get(cellno);
                if (i < ls.lines.size()) {
                    RenderLine<List<A>> at = dequeGet(ls.lines, (int) i);
                    if (!at.isBorder()) {
                        line.consume(at.text);
                    } else {
                        line.pushStr(new TaggedLine.TaggedString<>(at.border.toString(),
                                new ArrayList<>(annStack)));
                    }
                } else {
                    String pad = columnPadding[cellno];
                    if (pad == null) {
                        pad = spaces.substring(0, (int) ls.width);
                    }
                    line.pushStr(new TaggedLine.TaggedString<>(pad,
                            new ArrayList<>(annStack)));
                }
                if (cellno != lastCellno) {
                    line.pushChar(options.drawBorders ? '│' : ' ', new ArrayList<>(annStack));
                }
            }
            addLine(RenderLine.ofText(line));
        }

        // Handle overhanging cells.
        {
            long pos = 0;
            for (LineSet<A> ls : lineSets) {
                if (ls.rowspan > 1) {
                    if (cellHeight < ls.lines.size()) {
                        RenderLine<List<A>> l = dequeGet(ls.lines, (int) cellHeight);
                        long tmppos = pos;
                        for (TaggedLine.Element<List<A>> ts : copiedElements(l)) {
                            long w = ts.width();
                            nextBorder.addTextSpan(tmppos, ts);
                            tmppos += w;
                        }
                    } else {
                        nextBorder.addTextSpan(pos, TaggedLine.Element.of(
                                new TaggedLine.TaggedString<>(
                                        " ".repeat((int) ls.width),
                                        new ArrayList<>(nextBorder.tag()))));
                    }
                    // Drop the lines already used.
                    long newLen = USize.saturatingSub(ls.lines.size(), cellHeight + 1);
                    while (ls.lines.size() > newLen) {
                        ls.lines.pollFirst();
                    }
                    ls.rowspan -= 1;
                    overhangCells.add(ls);
                }
                pos += ls.width + 1;
            }
        }
        if (options.drawBorders) {
            addLine(RenderLine.ofBorder(nextBorder));
        }
    }

    /** The elements of a line's tagged form, without consuming the line. */
    private static <A> List<TaggedLine.Element<List<A>>> copiedElements(
            RenderLine<List<A>> line) {
        List<TaggedLine.Element<List<A>>> result = new ArrayList<>();
        if (line.isBorder()) {
            return line.border.intoTaggedLine().removeItems();
        }
        result.addAll(line.text.elements());
        return result;
    }

    private static <T> T dequeGet(Deque<T> deque, int index) {
        int i = 0;
        for (T item : deque) {
            if (i == index) {
                return item;
            }
            i++;
        }
        throw new IndexOutOfBoundsException("index " + index + " out of range");
    }

    /** Append a set of sub renderers joined vertically with lines. */
    public void appendVertRow(Iterable<SubRenderer<A>> cols) throws Html2TextError {
        flushWrapping();
        long width = this.width;
        boolean first = true;
        for (SubRenderer<A> col : cols) {
            if (first) {
                first = false;
            } else if (options.drawBorders) {
                addHorizontalLine(BorderHoriz.ofType(width, BorderSegHoriz.HORIZ_VERT,
                        new ArrayList<>(annStack)));
            }
            appendSubrender(col, repeatStr(""));
        }
        if (options.drawBorders) {
            addHorizontalBorder();
        }
    }

    /** An iterator which repeats a string forever. */
    private static java.util.Iterator<String> repeatStr(String s) {
        return new java.util.Iterator<String>() {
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

    /** Whether this renderer has no content. */
    public boolean isEmpty() {
        if (!lines.isEmpty()) {
            return false;
        }
        return wrapping == null || wrapping.isEmpty();
    }

    /** Start a hyperlink. */
    public void startLink(String target) throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateLinkStart(target);
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
    }

    /** Finish a hyperlink started earlier. */
    public void endLink() throws Html2TextError {
        String s = decorator.decorateLinkEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Start an emphasised region. */
    public void startEmphasis() throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateEmStart();
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
    }

    /** Finish emphasised text started earlier. */
    public void endEmphasis() throws Html2TextError {
        String s = decorator.decorateEmEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Start a strong region. */
    public void startStrong() throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateStrongStart();
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
    }

    /** Finish strong text started earlier. */
    public void endStrong() throws Html2TextError {
        String s = decorator.decorateStrongEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Start a strikeout region. */
    public void startStrikeout() throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateStrikeoutStart();
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
        if (options.useUnicodeStrikeout) {
            textFilterStack.add(SubRenderer::filterTextStrikeout);
        }
    }

    /** Finish strikeout text started earlier. */
    public void endStrikeout() throws Html2TextError {
        if (options.useUnicodeStrikeout) {
            if (textFilterStack.isEmpty()) {
                throw RustPanic.of("end_strikeout() called without a corresponding "
                        + "start_strokeout()");
            }
            textFilterStack.remove(textFilterStack.size() - 1);
        }
        String s = decorator.decorateStrikeoutEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Start a code region. */
    public void startCode() throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateCodeStart();
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
    }

    /** End a code region. */
    public void endCode() throws Html2TextError {
        String s = decorator.decorateCodeEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Add an image. */
    public void addImage(String src, String title) throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated;
        if (title.isEmpty()) {
            switch (options.imgMode.kind()) {
                case IGNORE_EMPTY:
                    return;
                case FILENAME: {
                    int slash = src.lastIndexOf('/');
                    String subTitle = slash < 0 ? src : src.substring(slash + 1);
                    decorated = decorator.decorateImage(src, subTitle);
                    break;
                }
                case SHOW_ALWAYS:
                    decorated = decorator.decorateImage(src, title);
                    break;
                case REPLACE:
                default:
                    decorated = decorator.decorateImage(src, options.imgMode.replaceText());
                    break;
            }
        } else {
            decorated = decorator.decorateImage(src, title);
        }
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
        annStack.remove(annStack.size() - 1);
    }

    /** Get prefix string of header in specific level. */
    public String headerPrefix(long level) {
        return decorator.headerPrefix(level);
    }

    /** Get prefix string of quoted block. */
    public String quotePrefix() {
        return decorator.quotePrefix();
    }

    /** Get prefix string of unordered list item. */
    public String unorderedItemPrefix() {
        return decorator.unorderedItemPrefix();
    }

    /** Get prefix string of ith ordered list item. */
    public String orderedItemPrefix(long i) {
        return decorator.orderedItemPrefix(i);
    }

    /** Record the start of a named HTML fragment. */
    public void recordFragStart(String fragname) {
        getWrappingOrInsert().addElement(TaggedLine.Element.fragment(fragname));
    }

    /** Push a new foreground colour. */
    public void pushColour(Colour colour) {
        A ann = decorator.pushColour(colour);
        if (ann != null) {
            annStack.add(ann);
        }
    }

    /** Pop the last foreground colour. */
    public void popColour() {
        if (decorator.popColour()) {
            annStack.remove(annStack.size() - 1);
        }
    }

    /** Push a new background colour. */
    public void pushBgcolour(Colour colour) {
        A ann = decorator.pushBgcolour(colour);
        if (ann != null) {
            annStack.add(ann);
        }
    }

    /** Pop the last background colour. */
    public void popBgcolour() {
        if (decorator.popBgcolour()) {
            annStack.remove(annStack.size() - 1);
        }
    }

    /** Start a section of superscript text. */
    public void startSuperscript() throws Html2TextError {
        TextDecorator.DecoratedText<A> decorated = decorator.decorateSuperscriptStart();
        annStack.add(decorated.annotation);
        addInlineText(decorated.text);
    }

    /** End a section of superscript text. */
    public void endSuperscript() throws Html2TextError {
        String s = decorator.decorateSuperscriptEnd();
        addInlineText(s);
        annStack.remove(annStack.size() - 1);
    }

    /** Add a combining strikethrough to each character which takes up space. */
    private static String filterTextStrikeout(String s) {
        StringBuilder result = new StringBuilder();
        int i = 0;
        while (i < s.length()) {
            int cp = s.codePointAt(i);
            i += Character.charCount(cp);
            result.appendCodePoint(cp);
            Integer width = UnicodeWidth.widthOf(cp);
            if (width != null && width > 0) {
                // A character with width (not a combining or other character):
                // add a strikethrough combiner.
                result.append('\u0336');
            }
        }
        return result.toString();
    }
}
