package org.html2text.render;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.Iterator;
import java.util.List;
import java.util.function.UnaryOperator;

import org.html2text.Colour;
import org.html2text.HtmlError;
import org.html2text.ImageRenderMode;
import org.html2text.WhiteSpace;
import org.html2text.util.UnicodeWidth;

/**
 * A renderer which outputs plain text with annotations depending on a
 * decorator.
 *
 * @param <A> the annotation type of the decorator
 */
public final class SubRenderer<A> {
    /** Text width. */
    private final int width;
    /** Rendering options. */
    public final RenderOptions options;
    /** The currently generated lines. */
    private final Deque<RenderLine<List<A>>> lines = new ArrayDeque<>();
    /** Fragment starts which have not yet been output. */
    private final List<TaggedLineElement<List<A>>> pendingFrags = new ArrayList<>();
    /**
     * True at the end of a block, meaning we should add a blank line if any
     * other text is added.
     */
    private boolean atBlockEnd;
    private WrappedBlock<List<A>> wrapping;
    private final TextDecorator<A> decorator;
    private final List<A> annStack = new ArrayList<>();
    private final List<UnaryOperator<String>> textFilterStack = new ArrayList<>();
    /** The depth of pre block stacking. */
    private int preDepth;
    /** The current stack of whitespace wrapping settings. */
    private final List<WhiteSpace> wsStack = new ArrayList<>();
    /** Parts of table cells which overhang from the last row, because of rowspan. */
    private final List<LineSet<A>> overhangCells = new ArrayList<>();

    /** A new empty renderer. */
    public SubRenderer(int width, RenderOptions options, TextDecorator<A> decorator) {
        this.width = width;
        this.options = options;
        this.decorator = decorator;
    }

    /** The width this renderer wraps to. */
    public int width() {
        return width;
    }

    /** Render the links as lines. */
    public List<TaggedLine<A>> finalise(List<String> links) {
        if (options.includeLinkFootnotes) {
            return decorator.finalise(links);
        }
        return decorator.finalise(new ArrayList<>());
    }

    /** Append a line to the output. */
    private void addLine(RenderLine<List<A>> line) {
        if (!pendingFrags.isEmpty()) {
            if (line instanceof RenderLine.Text<List<A>> taggedLine) {
                TaggedLine<List<A>> tl = new TaggedLine<>();
                for (TaggedLineElement<List<A>> frag : pendingFrags) {
                    tl.push(frag);
                }
                pendingFrags.clear();
                for (TaggedLineElement<List<A>> part : taggedLine.line().elements()) {
                    tl.push(part);
                }
                line = new RenderLine.Text<>(tl);
            }
        }
        if (options.padBlockWidth) {
            TaggedLine<List<A>> tl = line.intoTaggedLine();
            tl.padTo(width, new ArrayList<>(annStack));
            line = new RenderLine.Text<>(tl);
        }
        lines.addLast(line);
    }

    /** Flushes the current wrapped block into the lines. */
    private void flushWrapping() throws HtmlError {
        if (wrapping != null) {
            WrappedBlock<List<A>> w = wrapping;
            wrapping = null;
            List<TaggedLineElement<List<A>>> frags = w.takeTrailingFragments();
            for (TaggedLine<List<A>> line : w.intoLines()) {
                addLine(new RenderLine.Text<>(line));
            }
            pendingFrags.addAll(frags);
        }
    }

    /** Flush the wrapping text and any border.  Only one should have anything to do. */
    private void flushAll() throws HtmlError {
        flushWrapping();
    }

    /** This renderer's lines, after flushing. */
    public List<RenderLine<List<A>>> intoLines() throws HtmlError {
        flushWrapping();
        return new ArrayList<>(lines);
    }

    /** Consume this renderer and return a multiline string with the result. */
    public String intoString() throws HtmlError {
        StringBuilder result = new StringBuilder();
        flushWrapping();
        for (RenderLine<List<A>> line : lines) {
            result.append(line.toPlainText());
            result.append('\n');
        }
        return result.toString();
    }

    /** Wrap links to width. */
    public void fmtLinks(List<TaggedLine<A>> links) {
        for (TaggedLine<A> line : links) {
            int pos = 0;
            TaggedLine<List<A>> wrappedLine = new TaggedLine<>();
            for (TaggedString<A> ts : line.taggedStrings()) {
                String s = ts.s().replace("\n", " ");
                List<A> tag = List.of(ts.tag());
                int lineWidth = UnicodeWidth.strWidth(s);
                if (options.wrapLinks && pos + lineWidth > width) {
                    // Split the string and start a new line.
                    StringBuilder buf = new StringBuilder();
                    for (int i = 0; i < s.length(); ) {
                        int c = s.codePointAt(i);
                        int charCount = Character.charCount(c);
                        int cWidth = Math.max(UnicodeWidth.charWidth(c), 0);
                        if (pos + cWidth > width) {
                            if (buf.length() > 0) {
                                wrappedLine.pushStr(new TaggedString<>(buf.toString(), tag));
                                buf.setLength(0);
                            }
                            addLine(new RenderLine.Text<>(wrappedLine));
                            wrappedLine = new TaggedLine<>();
                            pos = 0;
                        }
                        pos += cWidth;
                        buf.appendCodePoint(c);
                        i += charCount;
                    }
                    wrappedLine.pushStr(new TaggedString<>(buf.toString(), tag));
                } else {
                    wrappedLine.pushStr(new TaggedString<>(s, tag));
                    pos += lineWidth;
                }
            }
            addLine(new RenderLine.Text<>(wrappedLine));
        }
    }

    private void addHorizontalLine(BorderHoriz<List<A>> line) throws HtmlError {
        flushWrapping();
        addLine(new RenderLine.Line<>(line));
    }

    /** Add a horizontal border of this renderer's width. */
    public void addHorizontalBorder() throws HtmlError {
        flushWrapping();
        addLine(new RenderLine.Line<>(BorderHoriz.blank(width, new ArrayList<>(annStack))));
    }

    /** Add a horizontal border of the given width. */
    public void addHorizontalBorderWidth(int borderWidth) throws HtmlError {
        flushWrapping();
        addLine(new RenderLine.Line<>(BorderHoriz.blank(borderWidth, new ArrayList<>(annStack))));
    }

    /** The width left after the given prefix, or a TooNarrow error. */
    public int widthMinus(int prefixLen, int minWidth) throws HtmlError {
        int newWidth = width - prefixLen;
        if (newWidth < 0) {
            newWidth = 0;
        }
        if (newWidth < minWidth && !options.allowWidthOverflow) {
            throw HtmlError.of(HtmlError.Kind.TOO_NARROW);
        }
        return Math.max(newWidth, minWidth);
    }

    /** The current white-space mode. */
    public WhiteSpace wsMode() {
        return wsStack.isEmpty() ? WhiteSpace.NORMAL : wsStack.get(wsStack.size() - 1);
    }

    /** Update the white-space mode. */
    public void pushWs(WhiteSpace ws) {
        wsStack.add(ws);
    }

    /** End the current white-space mode. */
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

    /** Add an empty line to the output (between blocks). */
    public void addEmptyLine() throws HtmlError {
        flushAll();
        addLine(new RenderLine.Text<>(new TaggedLine<>()));
        atBlockEnd = false;
    }

    /** Create a sub-renderer for nested blocks. */
    public SubRenderer<A> newSubRenderer(int subWidth) {
        SubRenderer<A> result = new SubRenderer<>(subWidth, options.copy(),
                decorator.makeSubblockDecorator());
        // Copy the annotation stack
        result.annStack.addAll(annStack);
        return result;
    }

    /** Start a new block. */
    public void startBlock() throws HtmlError {
        flushAll();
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
    public void startTable() throws HtmlError {
        startBlock();
    }

    /** Start a new line, if necessary (but don't add a new line). */
    public void newLine() throws HtmlError {
        flushAll();
    }

    /** Start a new line. */
    public void newLineHard() throws HtmlError {
        if (wrapping == null) {
            addEmptyLine();
        } else if (wrapping.wordLen() == 0 && wrapping.lineLen() == 0) {
            addEmptyLine();
        } else {
            flushAll();
        }
    }

    /** The wrapped block, created if needed. */
    private WrappedBlock<List<A>> getWrappingOrInsert() {
        if (wrapping == null) {
            int wwidth = options.wrapWidth == null ? width
                    : Math.min(options.wrapWidth, width);
            wrapping = new WrappedBlock<>(wwidth, options.padBlockWidth,
                    options.allowWidthOverflow, new ArrayList<>(annStack));
        }
        return wrapping;
    }

    /** Add some inline text, wrapped at the appropriate width. */
    public void addInlineText(String text) throws HtmlError {
        if (!wsMode().preserveWhitespace() && atBlockEnd) {
            boolean allWhitespace = true;
            for (int i = 0; i < text.length(); ) {
                int c = text.codePointAt(i);
                i += Character.charCount(c);
                if (!org.html2text.util.Text.isWhitespace(c)) {
                    allWhitespace = false;
                    break;
                }
            }
            if (allWhitespace) {
                // Ignore whitespace between blocks.
                return;
            }
        }
        if (atBlockEnd) {
            startBlock();
        }
        // Do any filtering of the text
        String filteredText = text;
        for (UnaryOperator<String> filter : textFilterStack) {
            filteredText = filter.apply(filteredText);
        }
        WhiteSpace wsMode = wsMode();
        WrappedBlock<List<A>> wrappingBlock = getWrappingOrInsert();

        List<A> mainTag;
        List<A> contTag;
        if (preDepth > 0) {
            List<A> preTagStart = new ArrayList<>(annStack);
            preTagStart.add(decorator.decoratePreformatFirst());
            List<A> preTagCont = new ArrayList<>(annStack);
            preTagCont.add(decorator.decoratePreformatCont());
            mainTag = preTagStart;
            contTag = preTagCont;
        } else {
            // The annotations are copied, as the original clones the tag for
            // each span it stores.
            mainTag = new ArrayList<>(annStack);
            contTag = new ArrayList<>(annStack);
        }
        wrappingBlock.addText(filteredText, wsMode, mainTag, contTag);
    }

    /**
     * Add a new block from a sub renderer, prefixing every line by the text
     * from each iteration of prefixes.
     */
    public void appendSubrender(SubRenderer<A> other, Iterator<String> prefixes)
            throws HtmlError {
        flushWrapping();
        List<A> tag = new ArrayList<>(annStack);
        List<RenderLine<List<A>>> otherLines = other.intoLines();
        for (int i = 0; i < otherLines.size(); i++) {
            String prefix = prefixes.hasNext() ? prefixes.next() : null;
            RenderLine<List<A>> line = otherLines.get(i);
            if (prefix == null) {
                // The original zips the lines with the prefixes, so lines
                // without a prefix are dropped.
                continue;
            }
            if (line instanceof RenderLine.Text<List<A>> tline) {
                if (!prefix.isEmpty()) {
                    tline.line().insertFront(new TaggedString<>(prefix, tag));
                }
                addLine(new RenderLine.Text<>(tline.line()));
            } else {
                RenderLine.Line<List<A>> l = (RenderLine.Line<List<A>>) line;
                TaggedLine<List<A>> tline = new TaggedLine<>();
                tline.pushStr(new TaggedString<>(prefix, tag));
                tline.pushStr(new TaggedString<>(l.border().toPlainText(), tag));
                addLine(new RenderLine.Text<>(tline));
            }
        }
    }

    /**
     * Append a set of sub renderers joined left to right with a vertical
     * line, and add a horizontal line below.  If collapse is true, then merge
     * the top and bottom borders of the sub renderers with the surrounding
     * ones.
     */
    public void appendColumnsWithBorders(List<Column<A>> cols, boolean collapse) throws HtmlError {
        flushWrapping();

        int totWidth = 0;
        List<LineSet<A>> lineSets = new ArrayList<>();
        for (Column<A> col : cols) {
            int colWidth = col.renderer().width();
            int pos = totWidth;
            totWidth += colWidth + 1;
            List<RenderLine<List<A>>> cellLines = new ArrayList<>();
            for (RenderLine<List<A>> line : col.renderer().intoLines()) {
                if (line instanceof RenderLine.Text<List<A>> tline) {
                    tline.line().padTo(colWidth, new ArrayList<>(annStack));
                } else {
                    RenderLine.Line<List<A>> bord = (RenderLine.Line<List<A>>) line;
                    bord.border().stretchTo(colWidth);
                }
                cellLines.add(line);
            }
            lineSets.add(new LineSet<>(pos, colWidth, col.rowspan(), new ArrayDeque<>(cellLines)));
        }

        // Merge in any cells which overhang from the previous row.
        int lidx = 0;
        int lnextpos = 0;
        List<LineSet<A>> overhang = new ArrayList<>(overhangCells);
        overhangCells.clear();
        for (LineSet<A> ls : overhang) {
            while (lidx < lineSets.size() && lineSets.get(lidx).pos() < ls.pos()) {
                int lpos = lineSets.get(lidx).pos();
                lnextpos = lpos + lineSets.get(lidx).width() + 1;
                lidx += 1;
            }
            if (lidx >= lineSets.size()) {
                // This row doesn't extend this far.
                if (lnextpos < ls.pos()) {
                    // We need padding
                    int padWidth = ls.pos() - (lnextpos + 1);
                    if (padWidth < 0) {
                        padWidth = 0;
                    }
                    lineSets.add(new LineSet<>(lnextpos, padWidth, 1, new ArrayDeque<>()));
                }
                if (ls.pos() + ls.width() > totWidth) {
                    // +1 because we subtract one later
                    totWidth = ls.pos() + ls.width() + 1;
                }
                lineSets.add(ls);
            } else {
                lineSets.set(lidx, ls);
            }
        }

        // If we haven't added any columns, tot_width will be 0; otherwise it
        // will be one too high for a final unneeded border.
        totWidth = Math.max(totWidth - 1, 0);

        BorderHoriz<List<A>> nextBorder = BorderHoriz.blank(totWidth, new ArrayList<>(annStack));

        // Join the vertical lines to all the borders
        if (!lines.isEmpty() && lines.getLast() instanceof RenderLine.Line<List<A>> prevBorder) {
            int pos = 0;
            for (int i = 0; i < Math.max(lineSets.size() - 1, 0); i++) {
                LineSet<A> ls = lineSets.get(i);
                int w = ls.width();
                prevBorder.border().joinBelow(pos + w);
                nextBorder.joinAbove(pos + w);
                pos += w + 1;
            }
            if (!lineSets.isEmpty()) {
                // Stretch the previous border if this row is wider.
                LineSet<A> ls = lineSets.get(lineSets.size() - 1);
                prevBorder.border().extendTo(pos + ls.width());
            }
        }

        // If we're collapsing borders, then the bottom border of a nested
        // table is being merged into the bottom border of the containing
        // cell.  If that cell happens not to be the tallest cell in the row,
        // then we need to extend any vertical lines to the bottom.
        List<String> columnPadding = new ArrayList<>();
        for (int i = 0; i < lineSets.size(); i++) {
            columnPadding.add(null);
        }

        if (collapse) {
            // Collapse any top border
            int pos = 0;
            for (LineSet<A> ls : lineSets) {
                if (!ls.lines().isEmpty()
                        && ls.lines().getFirst() instanceof RenderLine.Line) {
                    RenderLine.Line<List<A>> line =
                            (RenderLine.Line<List<A>>) ls.lines().removeFirst();
                    if (lines.isEmpty()) {
                        throw new org.html2text.RustPanic("No previous line");
                    }
                    if (lines.getLast() instanceof RenderLine.Line) {
                        RenderLine.Line<List<A>> prevBorder =
                                (RenderLine.Line<List<A>>) lines.getLast();
                        prevBorder.border().mergeFromBelow(line.border(), pos);
                    } else {
                        throw new org.html2text.RustPanic(
                                "internal error: entered unreachable code");
                    }
                }
                pos += ls.width() + 1;
            }

            // Collapse any bottom border
            pos = 0;
            for (int colNo = 0; colNo < lineSets.size(); colNo++) {
                LineSet<A> ls = lineSets.get(colNo);
                if (!ls.lines().isEmpty()
                        && ls.lines().getLast() instanceof RenderLine.Line) {
                    RenderLine.Line<List<A>> line =
                            (RenderLine.Line<List<A>>) ls.lines().getLast();
                    nextBorder.mergeFromAbove(line.border(), pos);
                    columnPadding.set(colNo, line.border().toVerticalLinesAbove());
                    ls.lines().removeLast();
                }
                pos += ls.width() + 1;
            }
        }

        int cellHeight = 0;
        for (LineSet<A> ls : lineSets) {
            cellHeight = Math.max(cellHeight, ls.cellHeight());
        }
        char[] spaces = new char[totWidth];
        java.util.Arrays.fill(spaces, ' ');
        String spacesStr = new String(spaces);
        int lastCellno = Math.max(lineSets.size() - 1, 0);
        List<List<RenderLine<List<A>>>> cellLines = new ArrayList<>();
        for (LineSet<A> ls : lineSets) {
            cellLines.add(new ArrayList<>(ls.lines()));
        }
        for (int i = 0; i < cellHeight; i++) {
            TaggedLine<List<A>> line = new TaggedLine<>();
            for (int cellno = 0; cellno < lineSets.size(); cellno++) {
                LineSet<A> ls = lineSets.get(cellno);
                List<RenderLine<List<A>>> all = cellLines.get(cellno);
                if (i < all.size()) {
                    RenderLine<List<A>> cellLine = all.get(i);
                    if (cellLine instanceof RenderLine.Text<List<A>> tline) {
                        line.consume(tline.line());
                    } else {
                        RenderLine.Line<List<A>> bord = (RenderLine.Line<List<A>>) cellLine;
                        line.pushStr(new TaggedString<>(bord.border().toPlainText(),
                                new ArrayList<>(annStack)));
                    }
                } else {
                    String pad = columnPadding.get(cellno);
                    if (pad == null) {
                        pad = ls.width() <= spacesStr.length()
                                ? spacesStr.substring(0, ls.width())
                                : spacesStr;
                    }
                    line.pushStr(new TaggedString<>(pad, new ArrayList<>(annStack)));
                }
                if (cellno != lastCellno) {
                    line.pushChar(options.drawBorders ? '│' : ' ', new ArrayList<>(annStack));
                }
            }
            addLine(new RenderLine.Text<>(line));
        }
        // Handle overhanging cells
        int pos = 0;
        for (LineSet<A> ls : lineSets) {
            if (ls.rowspan() > 1) {
                if (ls.lines().size() > cellHeight) {
                    RenderLine<List<A>> l = new ArrayList<>(ls.lines()).get(cellHeight);
                    int tmppos = pos;
                    for (TaggedLineElement<List<A>> ts : l.intoTaggedLine().elements()) {
                        int w = ts.width();
                        nextBorder.addTextSpan(tmppos, ts);
                        tmppos += w;
                    }
                } else {
                    nextBorder.addTextSpan(pos, new TaggedLineElement.Str<>(
                            new TaggedString<>(" ".repeat(ls.width()), nextBorder.tag())));
                }
                int newLen = Math.max(ls.lines().size() - (cellHeight + 1), 0);
                while (ls.lines().size() > newLen) {
                    ls.lines().removeFirst();
                }
                overhangCells.add(new LineSet<>(ls.pos(), ls.width(), ls.rowspan() - 1,
                        ls.lines()));
            }
            pos += ls.width() + 1;
        }
        if (options.drawBorders) {
            addLine(new RenderLine.Line<>(nextBorder));
        }
    }

    /** A column to append: its renderer and its rowspan. */
    public record Column<A>(SubRenderer<A> renderer, int rowspan) {
    }

    /**
     * Append a set of sub renderers joined vertically with lines, for tables
     * which would otherwise be too wide for the screen.
     */
    public void appendVertRow(List<SubRenderer<A>> cols) throws HtmlError {
        flushWrapping();

        int selfWidth = width();
        boolean first = true;
        for (SubRenderer<A> col : cols) {
            if (first) {
                first = false;
            } else if (options.drawBorders) {
                addHorizontalLine(BorderHoriz.ofType(selfWidth,
                        BorderHoriz.BorderSegType.HORIZ_VERT, new ArrayList<>(annStack)));
            }
            appendSubrender(col, repeat(""));
        }
        if (options.drawBorders) {
            addHorizontalBorder();
        }
    }

    /** An iterator repeating the given string forever. */
    static Iterator<String> repeat(String s) {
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
    static Iterator<String> firstThenRepeat(String first, String rest) {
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

    /** Whether this renderer has no content. */
    public boolean empty() {
        if (!lines.isEmpty()) {
            return false;
        }
        return wrapping == null || wrapping.isEmpty();
    }

    /** Start a hyperlink. */
    public void startLink(String target) throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateLinkStart(target);
        annStack.add(deco.annotation());
        addInlineText(deco.text());
    }

    /** Finish a hyperlink started earlier. */
    public void endLink() throws HtmlError {
        addInlineText(decorator.decorateLinkEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Start an emphasised region. */
    public void startEmphasis() throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateEmStart();
        annStack.add(deco.annotation());
        addInlineText(deco.text());
    }

    /** Finish emphasised text started earlier. */
    public void endEmphasis() throws HtmlError {
        addInlineText(decorator.decorateEmEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Start a strong region. */
    public void startStrong() throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateStrongStart();
        annStack.add(deco.annotation());
        addInlineText(deco.text());
    }

    /** Finish strong text started earlier. */
    public void endStrong() throws HtmlError {
        addInlineText(decorator.decorateStrongEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Start a strikeout region. */
    public void startStrikeout() throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateStrikeoutStart();
        annStack.add(deco.annotation());
        addInlineText(deco.text());
        if (options.useUnicodeStrikeout) {
            textFilterStack.add(SubRenderer::filterTextStrikeout);
        }
    }

    /** Finish strikeout text started earlier. */
    public void endStrikeout() throws HtmlError {
        if (options.useUnicodeStrikeout) {
            if (textFilterStack.isEmpty()) {
                throw new org.html2text.RustPanic(
                        "end_strikeout() called without a corresponding start_strokeout()");
            }
            textFilterStack.remove(textFilterStack.size() - 1);
        }
        addInlineText(decorator.decorateStrikeoutEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Start a code region. */
    public void startCode() throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateCodeStart();
        annStack.add(deco.annotation());
        addInlineText(deco.text());
    }

    /** End a code region. */
    public void endCode() throws HtmlError {
        addInlineText(decorator.decorateCodeEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Add an image. */
    public void addImage(String src, String title) throws HtmlError {
        TextDecorator.Deco<A> deco;
        if (title.isEmpty()) {
            if (options.imgMode instanceof ImageRenderMode.IgnoreEmpty) {
                return;
            } else if (options.imgMode instanceof ImageRenderMode.Filename) {
                int slash = src.lastIndexOf('/');
                String subTitle = slash < 0 ? src : src.substring(slash + 1);
                deco = decorator.decorateImage(src, subTitle);
            } else if (options.imgMode instanceof ImageRenderMode.ShowAlways) {
                deco = decorator.decorateImage(src, title);
            } else if (options.imgMode instanceof ImageRenderMode.Replace replace) {
                deco = decorator.decorateImage(src, replace.text());
            } else {
                deco = decorator.decorateImage(src, title);
            }
        } else {
            deco = decorator.decorateImage(src, title);
        }
        annStack.add(deco.annotation());
        addInlineText(deco.text());
        annStack.remove(annStack.size() - 1);
    }

    /** The prefix string of a header of the given level. */
    public String headerPrefix(int level) {
        return decorator.headerPrefix(level);
    }

    /** The prefix string of a quoted block. */
    public String quotePrefix() {
        return decorator.quotePrefix();
    }

    /** The prefix string of an unordered list item. */
    public String unorderedItemPrefix() {
        return decorator.unorderedItemPrefix();
    }

    /** The prefix string of the ordered list item with the given number. */
    public String orderedItemPrefix(long i) {
        return decorator.orderedItemPrefix(i);
    }

    /** Record the start of a named HTML fragment. */
    public void recordFragStart(String fragname) {
        getWrappingOrInsert().addElement(new TaggedLineElement.FragmentStart<>(fragname));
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
    public void startSuperscript() throws HtmlError {
        TextDecorator.Deco<A> deco = decorator.decorateSuperscriptStart();
        annStack.add(deco.annotation());
        addInlineText(deco.text());
    }

    /** End a section of superscript text. */
    public void endSuperscript() throws HtmlError {
        addInlineText(decorator.decorateSuperscriptEnd());
        annStack.remove(annStack.size() - 1);
    }

    /** Cross text out with a combining character, as the original does. */
    static String filterTextStrikeout(String s) {
        StringBuilder result = new StringBuilder();
        for (int i = 0; i < s.length(); ) {
            int c = s.codePointAt(i);
            i += Character.charCount(c);
            result.appendCodePoint(c);
            if (Math.max(UnicodeWidth.charWidth(c), 0) > 0) {
                // This is a character with width (not a combining or other
                // zero-width character), so add a strikethrough combiner.
                result.append('\u0336');
            }
        }
        return result.toString();
    }

    /** State for a cell we're outputting to the lines. */
    static final class LineSet<A> {
        /** The cell's horizontal character position. */
        private final int pos;
        /** The cell's width. */
        private final int width;
        /** The cell's rowspan. */
        private final int rowspan;
        /** The remaining lines. */
        private final ArrayDeque<RenderLine<List<A>>> lines;

        LineSet(int pos, int width, int rowspan, ArrayDeque<RenderLine<List<A>>> lines) {
            this.pos = pos;
            this.width = width;
            this.rowspan = rowspan;
            this.lines = lines;
        }

        int pos() {
            return pos;
        }

        int width() {
            return width;
        }

        int rowspan() {
            return rowspan;
        }

        ArrayDeque<RenderLine<List<A>>> lines() {
            return lines;
        }

        /**
         * The number of lines this cell contributes to the row: for a cell
         * spanning several rows, the lines are split between them.
         */
        int cellHeight() {
            int totLines = lines.size();
            if (rowspan == 1) {
                return totLines;
            }
            // Divide the height by the rowspan.  We are only counting the
            // space between the horizontal borders, so we want to subtract
            // those before dividing; however we also want to round up, so it
            // turns out that we would add the same value back, which neatly
            // cancels out.
            return totLines / rowspan;
        }
    }
}
