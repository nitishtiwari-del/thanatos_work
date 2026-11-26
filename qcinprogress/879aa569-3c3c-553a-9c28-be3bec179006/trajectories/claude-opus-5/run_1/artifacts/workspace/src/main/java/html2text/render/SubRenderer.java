// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.Iterator;
import java.util.LinkedList;
import java.util.List;
import java.util.function.UnaryOperator;

import html2text.Chars;
import html2text.Colour;
import html2text.Html2TextException;
import html2text.Panic;
import html2text.UnicodeWidth;
import html2text.Usize;
import html2text.WhiteSpace;
import html2text.config.ImageRenderMode;

/**
 * A renderer which outputs plain text with annotations depending on a decorator.
 *
 * <p>One renderer renders one block: nested blocks (list items, table cells, quotes) are
 * rendered into their own renderer and the result is appended to the parent, which is how
 * indentation and table layout are built up.
 */
public final class SubRenderer {

    private static final char VERTICAL_LINE = '│';
    private static final char STRIKETHROUGH = '\u0336';

    /** The text width. */
    private final long width;
    /** The rendering options. */
    private final RenderOptions options;
    /** The currently generated lines. */
    private LinkedList<RenderLine<List<Annotation>>> lines = new LinkedList<>();
    /** Fragment start items which have not yet been output. */
    private final List<TaggedLineElement<List<Annotation>>> pendingFragments = new ArrayList<>();
    /** True at the end of a block, meaning a blank line is needed before more text. */
    private boolean atBlockEnd;
    private WrappedBlock wrapping;
    private final TextDecorator decorator;
    private final List<Annotation> annotationStack = new ArrayList<>();
    private final List<UnaryOperator<String>> textFilterStack = new ArrayList<>();
    /** The depth of {@code <pre>} block stacking. */
    private long preDepth;
    /** The current stack of whitespace wrapping settings. */
    private final Deque<WhiteSpace> whiteSpaceStack = new ArrayDeque<>();
    /** Parts of table cells which overhang from the last row because of a rowspan. */
    private final List<LineSet> overhangCells = new ArrayList<>();

    /** The state of a cell being written out to the lines. */
    private static final class LineSet {
        /** The cell's horizontal character position. */
        private long position;
        /** The cell's width. */
        private long width;
        /** The cell's rowspan. */
        private long rowspan;
        /** The remaining lines. */
        private List<RenderLine<List<Annotation>>> lines = new ArrayList<>();

        long cellHeight() {
            long totalLines = lines.size();
            if (rowspan == 1) {
                return totalLines;
            }
            // Divide the height by the rowspan.  Only the space between the horizontal borders
            // is counted, so the borders would be subtracted before dividing; as the result is
            // rounded up, the same value is added back, which cancels out.
            return Usize.div(totalLines, rowspan);
        }

        RenderLine<List<Annotation>> first() {
            return lines.isEmpty() ? null : lines.get(0);
        }

        RenderLine<List<Annotation>> last() {
            return lines.isEmpty() ? null : lines.get(lines.size() - 1);
        }

        RenderLine<List<Annotation>> get(long index) {
            return Usize.ge(index, lines.size()) ? null : lines.get(Usize.toIndex(index));
        }
    }

    /**
     * Constructs a new empty renderer.
     *
     * @param width the width to render to
     * @param options the rendering options
     * @param decorator the decorator to use
     */
    public SubRenderer(long width, RenderOptions options, TextDecorator decorator) {
        this.width = width;
        this.options = options;
        this.decorator = decorator;
    }

    /**
     * Returns the rendering options.
     *
     * @return the options
     */
    public RenderOptions options() {
        return options;
    }

    /**
     * Renders the links of a document as lines to append.
     *
     * @param links the targets of the links in the document
     * @return the lines to append
     */
    public List<TaggedLine<Annotation>> finalise(List<String> links) {
        if (options.includeLinkFootnotes) {
            return decorator.finalise(links);
        }
        return decorator.finalise(new ArrayList<>());
    }

    /** Appends a line to the output, prepending any pending fragments to a non-border line. */
    private void addLine(RenderLine<List<Annotation>> line) {
        RenderLine<List<Annotation>> result = line;
        if (!pendingFragments.isEmpty() && result instanceof RenderLine.Text<List<Annotation>> text) {
            TaggedLine<List<Annotation>> merged = new TaggedLine<>();
            for (TaggedLineElement<List<Annotation>> fragment : pendingFragments) {
                merged.push(fragment);
            }
            for (TaggedLineElement<List<Annotation>> part : text.line().elements()) {
                merged.push(part);
            }
            pendingFragments.clear();
            result = new RenderLine.Text<>(merged);
        }
        if (options.padBlockWidth) {
            TaggedLine<List<Annotation>> padded = result.intoTaggedLine();
            padded.padTo(width, tag());
            result = new RenderLine.Text<>(padded);
        }
        lines.addLast(result);
    }

    private void extendLines(Iterable<RenderLine<List<Annotation>>> newLines) {
        for (RenderLine<List<Annotation>> line : newLines) {
            addLine(line);
        }
    }

    /** Flushes the current wrapped block into the lines. */
    private void flushWrapping() throws Html2TextException {
        if (wrapping != null) {
            WrappedBlock block = wrapping;
            wrapping = null;
            List<TaggedLineElement<List<Annotation>>> fragments = block.takeTrailingFragments();
            for (TaggedLine<List<Annotation>> line : block.intoLines()) {
                addLine(new RenderLine.Text<>(line));
            }
            pendingFragments.addAll(fragments);
        }
    }

    /** Flushes the wrapping text and border; only one should have anything to do. */
    private void flushAll() throws Html2TextException {
        flushWrapping();
    }

    /**
     * Consumes this renderer and returns a multiline string with the result.
     *
     * @return the rendered text
     * @throws Html2TextException if the text does not fit
     */
    public String intoString() throws Html2TextException {
        StringBuilder result = new StringBuilder();
        flushWrapping();
        for (RenderLine<List<Annotation>> line : lines) {
            result.append(line.text());
            result.append('\n');
        }
        return result.toString();
    }

    /**
     * Wraps the link footnotes to the width and adds them.
     *
     * @param links the footnote lines
     */
    public void formatLinks(List<TaggedLine<Annotation>> links) {
        for (TaggedLine<Annotation> line : links) {
            // Hard wrap.
            long position = 0;
            TaggedLine<List<Annotation>> wrappedLine = new TaggedLine<>();
            for (TaggedString<Annotation> taggedString : line.taggedStrings()) {
                // The target is probably an invalid URL to start with, so it is not escaped.
                String text = taggedString.text().replace('\n', ' ');
                List<Annotation> tag = List.of(taggedString.tag());

                long textWidth = UnicodeWidth.strWidth(text);
                if (options.wrapLinks && Usize.gt(position + textWidth, width)) {
                    // Split the string and start a new line.
                    StringBuilder buffer = new StringBuilder();
                    int index = 0;
                    while (index < text.length()) {
                        int codePoint = text.codePointAt(index);
                        index += Character.charCount(codePoint);
                        long charWidth = UnicodeWidth.charWidthOrZero(codePoint);
                        if (Usize.gt(position + charWidth, width)) {
                            if (buffer.length() > 0) {
                                wrappedLine.pushStr(new TaggedString<>(buffer.toString(), tag));
                                buffer = new StringBuilder();
                            }
                            addLine(new RenderLine.Text<>(wrappedLine));
                            wrappedLine = new TaggedLine<>();
                            position = 0;
                        }
                        position += charWidth;
                        buffer.appendCodePoint(codePoint);
                    }
                    wrappedLine.pushStr(new TaggedString<>(buffer.toString(), tag));
                } else {
                    wrappedLine.pushStr(new TaggedString<>(text, tag));
                    position += textWidth;
                }
            }
            addLine(new RenderLine.Text<>(wrappedLine));
        }
    }

    /**
     * Returns the rendered lines.
     *
     * @return the lines
     * @throws Html2TextException if the text does not fit
     */
    public LinkedList<RenderLine<List<Annotation>>> intoLines() throws Html2TextException {
        flushWrapping();
        LinkedList<RenderLine<List<Annotation>>> result = lines;
        lines = new LinkedList<>();
        return result;
    }

    private void addHorizontalLine(BorderHoriz<List<Annotation>> line) throws Html2TextException {
        flushWrapping();
        addLine(new RenderLine.Line<>(line));
    }

    /**
     * Returns the width left after a prefix, failing if that is too narrow.
     *
     * @param prefixLength the width of the prefix
     * @param minWidth the minimum width needed
     * @return the width for the nested block
     * @throws Html2TextException if the result would be too narrow
     */
    public long widthMinus(long prefixLength, long minWidth) throws Html2TextException {
        long newWidth = Usize.saturatingSub(width, prefixLength);
        if (Usize.lt(newWidth, minWidth) && !options.allowWidthOverflow) {
            throw Html2TextException.tooNarrow();
        }
        return Usize.max(newWidth, minWidth);
    }

    private WhiteSpace whiteSpaceMode() {
        WhiteSpace mode = whiteSpaceStack.peek();
        return mode == null ? WhiteSpace.NORMAL : mode;
    }

    private List<Annotation> tag() {
        return List.copyOf(annotationStack);
    }

    private WrappedBlock wrappingOrInsert() {
        if (wrapping == null) {
            long wrapWidth = options.wrapWidth == null ? width
                    : Usize.min(options.wrapWidth, width);
            wrapping = new WrappedBlock(wrapWidth, options.padBlockWidth,
                    options.allowWidthOverflow, tag());
        }
        return wrapping;
    }

    private static String filterTextStrikeout(String text) {
        StringBuilder result = new StringBuilder();
        int index = 0;
        while (index < text.length()) {
            int codePoint = text.codePointAt(index);
            index += Character.charCount(codePoint);
            result.appendCodePoint(codePoint);
            if (UnicodeWidth.charWidthOrZero(codePoint) > 0) {
                // This is a character with width (not a combining or other character) so add a
                // strikethrough combiner.
                result.append(STRIKETHROUGH);
            }
        }
        return result.toString();
    }

    // ----------------------------------------------------------- the renderer

    /**
     * Adds an empty line to the output, as between blocks.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void addEmptyLine() throws Html2TextException {
        flushAll();
        addLine(new RenderLine.Text<>(new TaggedLine<>()));
        atBlockEnd = false;
    }

    /**
     * Creates a sub renderer for a nested block.
     *
     * @param subWidth the width of the nested block
     * @return the new renderer
     */
    public SubRenderer newSubRenderer(long subWidth) {
        SubRenderer result = new SubRenderer(subWidth, options.copy(),
                decorator.makeSubblockDecorator());
        // Copy the annotation stack.
        result.annotationStack.addAll(annotationStack);
        return result;
    }

    /**
     * Starts a new block.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startBlock() throws Html2TextException {
        flushAll();
        boolean haveContent = false;
        for (RenderLine<List<Annotation>> line : lines) {
            if (line.hasContent()) {
                haveContent = true;
                break;
            }
        }
        if (haveContent) {
            addEmptyLine();
        }
        atBlockEnd = false;
    }

    /**
     * Starts a new table.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startTable() throws Html2TextException {
        startBlock();
    }

    /**
     * Starts a new line, if necessary, but does not add one.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void newLine() throws Html2TextException {
        flushAll();
    }

    /**
     * Starts a new line.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void newLineHard() throws Html2TextException {
        if (wrapping == null) {
            addEmptyLine();
        } else if (wrapping.wordLength() == 0 && wrapping.lineLength() == 0) {
            addEmptyLine();
        } else {
            flushAll();
        }
    }

    /**
     * Adds a horizontal table border.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void addHorizontalBorder() throws Html2TextException {
        flushWrapping();
        addLine(new RenderLine.Line<>(new BorderHoriz<>(width, tag())));
    }

    /**
     * Adds a horizontal border which is not the full width.
     *
     * @param borderWidth the width of the border
     * @throws Html2TextException if the text does not fit
     */
    public void addHorizontalBorderWidth(long borderWidth) throws Html2TextException {
        flushWrapping();
        addLine(new RenderLine.Line<>(new BorderHoriz<>(borderWidth, tag())));
    }

    /**
     * Updates the white-space setting.
     *
     * @param whiteSpace the new setting
     */
    public void pushWhiteSpace(WhiteSpace whiteSpace) {
        whiteSpaceStack.push(whiteSpace);
    }

    /** Ends the current white-space setting. */
    public void popWhiteSpace() {
        whiteSpaceStack.poll();
    }

    /** Begins a preformatted block, which indicates we are inside a {@code <pre>} element. */
    public void pushPreformat() {
        preDepth++;
    }

    /** Ends a preformatted block. */
    public void popPreformat() {
        preDepth--;
    }

    /** Marks the end of a block. */
    public void endBlock() {
        atBlockEnd = true;
    }

    /**
     * Adds some inline text, which will be wrapped at the appropriate width.
     *
     * @param text the text to add
     * @throws Html2TextException if the text does not fit
     */
    public void addInlineText(String text) throws Html2TextException {
        if (!whiteSpaceMode().preserveWhitespace() && atBlockEnd && isAllWhitespace(text)) {
            // Ignore whitespace between blocks.
            return;
        }
        if (atBlockEnd) {
            startBlock();
        }
        String filtered = null;
        for (UnaryOperator<String> filter : textFilterStack) {
            filtered = filter.apply(filtered == null ? text : filtered);
        }
        String filteredText = filtered == null ? text : filtered;
        WhiteSpace whiteSpace = whiteSpaceMode();
        WrappedBlock block = wrappingOrInsert();
        List<Annotation> mainTag;
        List<Annotation> contTag;
        if (preDepth > 0) {
            List<Annotation> start = new ArrayList<>(annotationStack);
            List<Annotation> cont = new ArrayList<>(annotationStack);
            start.add(decorator.decoratePreformatFirst());
            cont.add(decorator.decoratePreformatCont());
            mainTag = List.copyOf(start);
            contTag = List.copyOf(cont);
        } else {
            mainTag = tag();
            contTag = mainTag;
        }
        block.addText(filteredText, whiteSpace, mainTag, contTag);
    }

    private static boolean isAllWhitespace(String text) {
        int index = 0;
        while (index < text.length()) {
            int codePoint = text.codePointAt(index);
            if (!Chars.isWhitespace(codePoint)) {
                return false;
            }
            index += Character.charCount(codePoint);
        }
        return true;
    }

    /**
     * Returns the current width in character cells.
     *
     * @return the width
     */
    public long width() {
        return width;
    }

    /**
     * Adds a block from a sub renderer, prefixing every line with the corresponding prefix.
     *
     * @param other the sub renderer to append
     * @param prefixes the prefixes, one per line
     * @throws Html2TextException if the text does not fit
     */
    public void appendSubrender(SubRenderer other, Iterator<String> prefixes)
            throws Html2TextException {
        flushWrapping();
        List<Annotation> tag = tag();
        List<RenderLine<List<Annotation>>> newLines = new ArrayList<>();
        for (RenderLine<List<Annotation>> line : other.intoLines()) {
            if (!prefixes.hasNext()) {
                break;
            }
            String prefix = prefixes.next();
            if (line instanceof RenderLine.Text<List<Annotation>> text) {
                TaggedLine<List<Annotation>> tline = text.line();
                if (!prefix.isEmpty()) {
                    tline.insertFront(new TaggedString<>(prefix, tag));
                }
                newLines.add(new RenderLine.Text<>(tline));
            } else {
                BorderHoriz<List<Annotation>> border =
                        ((RenderLine.Line<List<Annotation>>) line).border();
                TaggedLine<List<Annotation>> tline = new TaggedLine<>();
                tline.push(new TaggedLineElement.Str<>(new TaggedString<>(prefix, tag)));
                tline.push(new TaggedLineElement.Str<>(new TaggedString<>(border.text(), tag)));
                newLines.add(new RenderLine.Text<>(tline));
            }
        }
        extendLines(newLines);
    }

    /**
     * Appends a set of sub renderers joined left to right with a vertical line, and adds a
     * horizontal line below.
     *
     * @param columns the cells of the row with their rowspans
     * @param collapse if true, merge the top and bottom borders of the cells with the
     *     surrounding ones
     * @throws Html2TextException if the text does not fit
     */
    public void appendColumnsWithBorders(List<ColumnCell> columns, boolean collapse)
            throws Html2TextException {
        flushWrapping();

        long totalWidth = 0;
        List<LineSet> lineSets = new ArrayList<>();
        for (ColumnCell column : columns) {
            SubRenderer renderer = column.renderer();
            LineSet lineSet = new LineSet();
            lineSet.position = totalWidth;
            lineSet.width = renderer.width;
            lineSet.rowspan = column.rowspan();
            totalWidth += renderer.width + 1;
            for (RenderLine<List<Annotation>> line : renderer.intoLines()) {
                if (line instanceof RenderLine.Text<List<Annotation>> text) {
                    text.line().padTo(lineSet.width, tag());
                } else {
                    ((RenderLine.Line<List<Annotation>>) line).border().stretchTo(lineSet.width);
                }
                lineSet.lines.add(line);
            }
            lineSets.add(lineSet);
        }

        {
            // Character position from line sets.
            int index = 0;
            long nextPosition = 0;
            List<LineSet> overhang = new ArrayList<>(overhangCells);
            overhangCells.clear();
            for (LineSet cell : overhang) {
                while (index < lineSets.size() && Usize.lt(lineSets.get(index).position, cell.position)) {
                    long position = lineSets.get(index).position;
                    nextPosition = position + lineSets.get(index).width + 1;
                    index++;
                }
                if (index >= lineSets.size()) {
                    // This row doesn't extend this far.
                    if (Usize.lt(nextPosition, cell.position)) {
                        // We need padding.
                        LineSet padding = new LineSet();
                        padding.position = nextPosition;
                        padding.width = Usize.saturatingSub(cell.position, nextPosition + 1);
                        padding.rowspan = 1;
                        lineSets.add(padding);
                    }
                    if (Usize.gt(cell.position + cell.width, totalWidth)) {
                        // One more than needed, as one is subtracted later.
                        totalWidth = cell.position + cell.width + 1;
                    }
                    lineSets.add(cell);
                } else {
                    lineSets.set(index, cell);
                }
            }
        }

        // If no columns were added, totalWidth will be 0; otherwise it will be one too high for
        // a final unneeded border.
        totalWidth = Usize.saturatingSub(totalWidth, 1);

        BorderHoriz<List<Annotation>> nextBorder = new BorderHoriz<>(totalWidth, tag());

        // Join the vertical lines to all the borders.
        if (!lines.isEmpty() && lines.getLast() instanceof RenderLine.Line<List<Annotation>> last) {
            BorderHoriz<List<Annotation>> previousBorder = last.border();
            long position = 0;
            for (int index = 0; index < lineSets.size() - 1; index++) {
                long cellWidth = lineSets.get(index).width;
                previousBorder.joinBelow(position + cellWidth);
                nextBorder.joinAbove(position + cellWidth);
                position += cellWidth + 1;
            }
            if (!lineSets.isEmpty()) {
                // Stretch the previous border if this row is wider.
                previousBorder.extendTo(position + lineSets.get(lineSets.size() - 1).width);
            }
        }

        // If bottom borders are collapsed, the bottom border of a nested table is merged into
        // the bottom border of the containing cell.  If that cell happens not to be the tallest
        // cell in the row, any vertical lines need extending to the bottom; what to do is
        // remembered here for when the containing border is updated.
        List<String> columnPadding = new ArrayList<>();
        for (int index = 0; index < lineSets.size(); index++) {
            columnPadding.add(null);
        }

        if (collapse) {
            // Collapse any top border.
            long position = 0;
            for (LineSet lineSet : lineSets) {
                long cellWidth = lineSet.width;
                boolean startsBorder = lineSet.first() instanceof RenderLine.Line;
                if (startsBorder) {
                    if (lines.isEmpty()) {
                        throw new Panic("No previous line");
                    }
                    if (lines.getLast() instanceof RenderLine.Line<List<Annotation>> previous) {
                        RenderLine<List<Annotation>> first = lineSet.lines.remove(0);
                        if (first instanceof RenderLine.Line<List<Annotation>> border) {
                            previous.border().mergeFromBelow(border.border(), position);
                        }
                    } else {
                        throw Panic.unreachable();
                    }
                }
                position += cellWidth + 1;
            }

            // Collapse any bottom border.
            position = 0;
            for (int columnNumber = 0; columnNumber < lineSets.size(); columnNumber++) {
                LineSet lineSet = lineSets.get(columnNumber);
                long cellWidth = lineSet.width;
                if (lineSet.last() instanceof RenderLine.Line<List<Annotation>> border) {
                    nextBorder.mergeFromAbove(border.border(), position);
                    columnPadding.set(columnNumber, border.border().toVerticalLinesAbove());
                    lineSet.lines.remove(lineSet.lines.size() - 1);
                }
                position += cellWidth + 1;
            }
        }

        long cellHeight = 0;
        for (LineSet lineSet : lineSets) {
            cellHeight = Usize.max(cellHeight, lineSet.cellHeight());
        }
        String spaces = Usize.spaces(totalWidth);
        // lineSets can be empty; if so lastCell can safely be 0 as it won't be used.
        int lastCell = Math.max(lineSets.size() - 1, 0);
        for (long row = 0; Usize.lt(row, cellHeight); row++) {
            TaggedLine<List<Annotation>> line = new TaggedLine<>();
            for (int cellNumber = 0; cellNumber < lineSets.size(); cellNumber++) {
                LineSet lineSet = lineSets.get(cellNumber);
                RenderLine<List<Annotation>> cellLine = lineSet.get(row);
                if (cellLine instanceof RenderLine.Text<List<Annotation>> text) {
                    line.consume(text.line());
                } else if (cellLine instanceof RenderLine.Line<List<Annotation>> border) {
                    line.push(new TaggedLineElement.Str<>(
                            new TaggedString<>(border.border().text(), tag())));
                } else {
                    String padding = columnPadding.get(cellNumber);
                    if (padding == null) {
                        padding = spaces.substring(0, Usize.toIndex(lineSet.width));
                    }
                    line.push(new TaggedLineElement.Str<>(new TaggedString<>(padding, tag())));
                }
                if (cellNumber != lastCell) {
                    line.pushChar(options.drawBorders ? VERTICAL_LINE : ' ', tag());
                }
            }
            addLine(new RenderLine.Text<>(line));
        }

        // Handle overhanging cells.
        {
            long position = 0;
            for (LineSet lineSet : lineSets) {
                if (Usize.gt(lineSet.rowspan, 1)) {
                    RenderLine<List<Annotation>> overhangLine = lineSet.get(cellHeight);
                    if (overhangLine != null) {
                        long textPosition = position;
                        for (TaggedLineElement<List<Annotation>> element
                                : overhangLine.intoTaggedLine().elements()) {
                            long elementWidth = element.width();
                            nextBorder.addTextSpan(textPosition, element);
                            textPosition += elementWidth;
                        }
                    } else {
                        nextBorder.addTextSpan(position, new TaggedLineElement.Str<>(
                                new TaggedString<>(Usize.spaces(lineSet.width),
                                        nextBorder.tag())));
                    }
                    long newLength = Usize.saturatingSub(lineSet.lines.size(), cellHeight + 1);
                    while (Usize.gt(lineSet.lines.size(), newLength)) {
                        lineSet.lines.remove(0);
                    }
                    LineSet remaining = new LineSet();
                    remaining.position = lineSet.position;
                    remaining.width = lineSet.width;
                    remaining.rowspan = lineSet.rowspan - 1;
                    remaining.lines = lineSet.lines;
                    overhangCells.add(remaining);
                }
                position += lineSet.width + 1;
            }
        }
        if (options.drawBorders) {
            addLine(new RenderLine.Line<>(nextBorder));
        }
    }

    /**
     * A cell of a table row, with the rowspan it covers.
     *
     * @param renderer the renderer holding the cell's content
     * @param rowspan how many rows the cell covers
     */
    public record ColumnCell(SubRenderer renderer, long rowspan) {
    }

    /**
     * Appends a set of sub renderers joined vertically with lines, for tables which would
     * otherwise be too wide for the screen.
     *
     * @param columns the cells of the row
     * @throws Html2TextException if the text does not fit
     */
    public void appendVertRow(List<SubRenderer> columns) throws Html2TextException {
        flushWrapping();

        boolean first = true;
        for (SubRenderer column : columns) {
            if (first) {
                first = false;
            } else if (options.drawBorders) {
                addHorizontalLine(new BorderHoriz<>(width, BorderHoriz.Seg.HORIZ_VERT, tag()));
            }
            appendSubrender(column, repeat(""));
        }
        if (options.drawBorders) {
            addHorizontalBorder();
        }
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

    /**
     * Returns whether this renderer has no content.
     *
     * @return true if there is nothing rendered
     */
    public boolean isEmpty() {
        return lines.isEmpty() && (wrapping == null || wrapping.isEmpty());
    }

    /**
     * Starts a hyperlink.
     *
     * @param target the target of the link
     * @throws Html2TextException if the text does not fit
     */
    public void startLink(String target) throws Html2TextException {
        TextDecorator.Start start = decorator.decorateLinkStart(target);
        annotationStack.add(start.annotation());
        addInlineText(start.text());
    }

    /**
     * Finishes a hyperlink started earlier.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endLink() throws Html2TextException {
        addInlineText(decorator.decorateLinkEnd());
        popAnnotation();
    }

    /**
     * Starts an emphasised region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startEmphasis() throws Html2TextException {
        TextDecorator.Start start = decorator.decorateEmStart();
        annotationStack.add(start.annotation());
        addInlineText(start.text());
    }

    /**
     * Finishes an emphasised region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endEmphasis() throws Html2TextException {
        addInlineText(decorator.decorateEmEnd());
        popAnnotation();
    }

    /**
     * Starts a strong region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startStrong() throws Html2TextException {
        TextDecorator.Start start = decorator.decorateStrongStart();
        annotationStack.add(start.annotation());
        addInlineText(start.text());
    }

    /**
     * Finishes a strong region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endStrong() throws Html2TextException {
        addInlineText(decorator.decorateStrongEnd());
        popAnnotation();
    }

    /**
     * Starts a struck out region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startStrikeout() throws Html2TextException {
        TextDecorator.Start start = decorator.decorateStrikeoutStart();
        annotationStack.add(start.annotation());
        addInlineText(start.text());
        if (options.useUnicodeStrikeout) {
            textFilterStack.add(SubRenderer::filterTextStrikeout);
        }
    }

    /**
     * Finishes a struck out region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endStrikeout() throws Html2TextException {
        if (options.useUnicodeStrikeout) {
            if (textFilterStack.isEmpty()) {
                throw new Panic(
                        "end_strikeout() called without a corresponding start_strokeout()");
            }
            textFilterStack.remove(textFilterStack.size() - 1);
        }
        addInlineText(decorator.decorateStrikeoutEnd());
        popAnnotation();
    }

    /**
     * Starts a code region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startCode() throws Html2TextException {
        TextDecorator.Start start = decorator.decorateCodeStart();
        annotationStack.add(start.annotation());
        addInlineText(start.text());
    }

    /**
     * Ends a code region.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endCode() throws Html2TextException {
        addInlineText(decorator.decorateCodeEnd());
        popAnnotation();
    }

    /**
     * Adds an image.
     *
     * @param src the source of the image
     * @param title the title of the image
     * @throws Html2TextException if the text does not fit
     */
    public void addImage(String src, String title) throws Html2TextException {
        TextDecorator.Start start;
        if (title.isEmpty()) {
            switch (options.imageMode.kind()) {
                case IGNORE_EMPTY:
                    return;
                case FILENAME: {
                    int slash = src.lastIndexOf('/');
                    String subTitle = slash >= 0 ? src.substring(slash + 1) : src;
                    start = decorator.decorateImage(src, subTitle);
                    break;
                }
                case SHOW_ALWAYS:
                    start = decorator.decorateImage(src, title);
                    break;
                case REPLACE:
                    start = decorator.decorateImage(src, options.imageMode.replacement());
                    break;
                default:
                    throw Panic.unreachable();
            }
        } else {
            start = decorator.decorateImage(src, title);
        }
        annotationStack.add(start.annotation());
        addInlineText(start.text());
        popAnnotation();
    }

    /**
     * Returns the prefix of a header at the given level.
     *
     * @param level the header level
     * @return the prefix
     */
    public String headerPrefix(long level) {
        return decorator.headerPrefix(level);
    }

    /**
     * Returns the prefix of a quoted block.
     *
     * @return the prefix
     */
    public String quotePrefix() {
        return decorator.quotePrefix();
    }

    /**
     * Returns the prefix of an unordered list item.
     *
     * @return the prefix
     */
    public String unorderedItemPrefix() {
        return decorator.unorderedItemPrefix();
    }

    /**
     * Returns the prefix of the ith ordered list item.
     *
     * @param index the item number
     * @return the prefix
     */
    public String orderedItemPrefix(long index) {
        return decorator.orderedItemPrefix(index);
    }

    /**
     * Records the start of a named HTML fragment.
     *
     * @param fragmentName the name of the fragment
     */
    public void recordFragmentStart(String fragmentName) {
        wrappingOrInsert().addElement(new TaggedLineElement.FragmentStart<>(fragmentName));
    }

    /**
     * Pushes a new foreground colour.
     *
     * @param colour the colour
     */
    public void pushColour(Colour colour) {
        Annotation annotation = decorator.pushColour(colour);
        if (annotation != null) {
            annotationStack.add(annotation);
        }
    }

    /** Pops the last foreground colour. */
    public void popColour() {
        if (decorator.popColour()) {
            popAnnotation();
        }
    }

    /**
     * Pushes a new background colour.
     *
     * @param colour the colour
     */
    public void pushBgColour(Colour colour) {
        Annotation annotation = decorator.pushBgColour(colour);
        if (annotation != null) {
            annotationStack.add(annotation);
        }
    }

    /** Pops the last background colour. */
    public void popBgColour() {
        if (decorator.popBgColour()) {
            popAnnotation();
        }
    }

    /**
     * Starts a section of superscript text.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void startSuperscript() throws Html2TextException {
        TextDecorator.Start start = decorator.decorateSuperscriptStart();
        annotationStack.add(start.annotation());
        addInlineText(start.text());
    }

    /**
     * Ends a section of superscript text.
     *
     * @throws Html2TextException if the text does not fit
     */
    public void endSuperscript() throws Html2TextException {
        addInlineText(decorator.decorateSuperscriptEnd());
        popAnnotation();
    }

    private void popAnnotation() {
        if (!annotationStack.isEmpty()) {
            annotationStack.remove(annotationStack.size() - 1);
        }
    }
}
