// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayList;
import java.util.List;

import html2text.Chars;
import html2text.Html2TextException;
import html2text.Panic;
import html2text.UnicodeWidth;
import html2text.Usize;
import html2text.WhiteSpace;

/**
 * A block of text being built up and wrapped to a width, keeping the annotations of each span.
 *
 * <p>Text is added character by character: whitespace is gathered in {@code whitespaceLength},
 * then a word is gathered, and when the word is finished it is either added to the current line
 * or starts a new one.  In a preformatted block whitespace other than newlines counts as part of
 * a word.
 */
final class WrappedBlock {

    private final long width;
    private final List<TaggedLine<List<Annotation>>> text = new ArrayList<>();
    private TaggedLine<WsTag> line = new TaggedLine<>();
    /** The tag of the whitespace before the current word. */
    private WsTag spaceTag;
    /** The current word. */
    private TaggedLine<WsTag> word = new TaggedLine<>();
    private long wordLength;
    private long whitespaceLength;
    /** True if we have been forced to wrap a preformatted line. */
    private boolean preWrapped;
    private final boolean padBlocks;
    private final boolean allowOverflow;
    private final List<Annotation> defaultTag;

    WrappedBlock(long width, boolean padBlocks, boolean allowOverflow,
            List<Annotation> defaultTag) {
        this.width = width;
        this.padBlocks = padBlocks;
        this.allowOverflow = allowOverflow;
        this.defaultTag = defaultTag;
    }

    private void flushWord() throws Html2TextException {
        if (!word.isEmpty()) {
            WhiteSpace wsMode = WhiteSpace.NORMAL;
            for (TaggedLineElement<WsTag> element : word.elements()) {
                if (element instanceof TaggedLineElement.Str<WsTag> str) {
                    wsMode = str.value().tag().whiteSpace();
                    break;
                }
            }
            preWrapped = false;
            long spaceInLine = width - line.length();
            long spaceNeeded = whitespaceLength + wordLength;
            if (Usize.le(spaceNeeded, spaceInLine)) {
                if (Usize.gt(whitespaceLength, 0)) {
                    line.push(new TaggedLineElement.Str<>(
                            new TaggedString<>(Usize.spaces(whitespaceLength), spaceTag)));
                    spaceTag = null;
                    whitespaceLength = 0;
                }
                line.consume(word);
            } else {
                if (spaceTag != null) {
                    switch (spaceTag.whiteSpace()) {
                        case PRE:
                            // We're not word-wrapping, so output any portion that still fits.
                            if (Usize.ge(whitespaceLength, spaceInLine)) {
                                whitespaceLength -= spaceInLine;
                            } else if (Usize.gt(whitespaceLength, 0)) {
                                line.pushWhitespace(whitespaceLength, spaceTag);
                                spaceTag = null;
                                whitespaceLength = 0;
                            }
                            break;
                        case NORMAL:
                            // We're word-wrapping, so discard any whitespace.
                            spaceTag = null;
                            whitespaceLength = 0;
                            break;
                        case PRE_WRAP:
                            // Preserving whitespace except at wrap points.
                            spaceTag = null;
                            whitespaceLength = 0;
                            word.removeLeadingWhitespace();
                            line.removeTrailingSpaces();
                            break;
                        default:
                            break;
                    }
                }
                flushLine();

                if (wsMode == WhiteSpace.PRE) {
                    preWrapped = true;
                }

                // Write any remaining whitespace.
                while (Usize.gt(whitespaceLength, 0)) {
                    if (spaceTag == null) {
                        throw Panic.unwrapNone();
                    }
                    long toCopy = Usize.min(whitespaceLength, width);
                    line.pushWhitespace(toCopy, spaceTag);
                    if (toCopy == width) {
                        flushLine();
                    }
                    whitespaceLength -= toCopy;
                }
                spaceTag = null;

                // At this point we are either word-wrapping at the start of a line, or
                // preformatted with some whitespace at the start of the line.  Either way the
                // word is output directly, hard wrapping if needed.
                flushWordHardWrap();
            }
        }
        wordLength = 0;
    }

    /** Writes the current word out, hard wrapped. */
    private void flushWordHardWrap() throws Html2TextException {
        long lineLeft = width - line.length();
        for (TaggedLineElement<WsTag> element : word.removeItems()) {
            if (!(element instanceof TaggedLineElement.Str<WsTag> str)) {
                continue;
            }
            TaggedString<WsTag> piece = str.value();
            long pieceWidth = piece.width();
            long widthCopied = 0;
            int bytePos = 0;
            while (Usize.gt(pieceWidth - widthCopied, lineLeft)) {
                int splitIndex = 0;
                String rest = piece.text().substring(bytePos);
                for (int index = 0; index < rest.length();) {
                    int codePoint = rest.codePointAt(index);
                    int charWidth = UnicodeWidth.charWidth(codePoint);
                    if (charWidth == UnicodeWidth.NO_WIDTH) {
                        throw Panic.unwrapNone();
                    }
                    if (Usize.le(charWidth, lineLeft)) {
                        lineLeft -= charWidth;
                        widthCopied += charWidth;
                        index += Character.charCount(codePoint);
                        continue;
                    }
                    // Check if we've made no progress, for example if the first character is
                    // two cells wide and we only have a width of one.
                    if (index == 0 && line.width() == 0) {
                        if (allowOverflow) {
                            splitIndex = Character.charCount(codePoint);
                            widthCopied += charWidth;
                            break;
                        }
                        throw Html2TextException.tooNarrow();
                    }
                    splitIndex = index;
                    break;
                }
                line.push(new TaggedLineElement.Str<>(new TaggedString<>(
                        piece.text().substring(bytePos, bytePos + splitIndex), piece.tag())));
                bytePos += splitIndex;
                forceFlushLine();
                lineLeft = width;
            }
            if (bytePos == 0) {
                line.push(new TaggedLineElement.Str<>(piece));
                lineLeft -= pieceWidth;
            } else if (bytePos < piece.text().length()) {
                line.push(new TaggedLineElement.Str<>(
                        new TaggedString<>(piece.text().substring(bytePos), piece.tag())));
                lineLeft -= Usize.saturatingSub(pieceWidth, widthCopied);
            }
        }
    }

    private void flushLine() {
        if (!line.isEmpty()) {
            forceFlushLine();
        }
    }

    private void forceFlushLine() {
        TaggedLine<WsTag> finished = line;
        line = new TaggedLine<>();
        if (padBlocks) {
            finished.padTo(width, new WsTag(defaultTag, WhiteSpace.NORMAL));
        }
        text.add(finished.mapTag(WsTag::tag));
    }

    private void flush() throws Html2TextException {
        flushWord();
        flushLine();
    }

    /**
     * Returns any pending fragment starts.
     *
     * @return the trailing fragments
     */
    List<TaggedLineElement<List<Annotation>>> takeTrailingFragments() {
        List<TaggedLineElement<List<Annotation>>> result = new ArrayList<>();
        if (word.isEmpty()) {
            for (TaggedLineElement<WsTag> element : word.removeItems()) {
                result.add(element.mapTag(WsTag::tag));
            }
        }
        return result;
    }

    /**
     * Finishes the block and returns its lines.
     *
     * @return the wrapped lines
     * @throws Html2TextException if the text does not fit
     */
    List<TaggedLine<List<Annotation>>> intoLines() throws Html2TextException {
        flush();
        return text;
    }

    /**
     * Adds text to the block.
     *
     * @param newText the text to add
     * @param wsMode the white-space mode the text is in
     * @param mainTag the annotations for the text
     * @param wrapTag the annotations for a continuation line of preformatted text
     * @throws Html2TextException if the text does not fit
     */
    void addText(String newText, WhiteSpace wsMode, List<Annotation> mainTag,
            List<Annotation> wrapTag) throws Html2TextException {
        // Walk the text character by character, building up whitespace and then a word.
        List<Annotation> tag = preWrapped ? wrapTag : mainTag;
        int index = 0;
        while (index < newText.length()) {
            int codePoint = newText.codePointAt(index);
            index += Character.charCount(codePoint);

            if (Chars.isWordbreakPoint(codePoint) && Usize.gt(wordLength, 0)
                    && wsMode != WhiteSpace.PRE) {
                flushWord();
            }

            if (UnicodeWidth.isZeroWidthSpace(codePoint)) {
                // This is a zero width space; as we're doing the formatting we can omit it.
                continue;
            } else if (!Chars.alwaysTakesSpace(codePoint)) {
                if (wsMode.preserveWhitespace()) {
                    if (codePoint == '\n') {
                        flushWord();
                        forceFlushLine();
                        whitespaceLength = 0;
                        spaceTag = null;
                        preWrapped = false;
                        // Hard new line, so back to the main tag.
                        tag = mainTag;
                    } else if (codePoint == '\t') {
                        flushWord();
                        long tabStop = 8;
                        long pos = line.length() + wordLength + whitespaceLength;
                        boolean atLeastOneSpace = false;
                        while (Long.remainderUnsigned(pos, tabStop) != 0 || !atLeastOneSpace) {
                            if (Usize.ge(pos, width)) {
                                flushLine();
                                pos = 0;
                            } else {
                                line.pushChar(' ', new WsTag(tag, wsMode));
                                pos += 1;
                                atLeastOneSpace = true;
                            }
                        }
                    } else {
                        int charWidth = UnicodeWidth.charWidth(codePoint);
                        if (charWidth != UnicodeWidth.NO_WIDTH) {
                            if (word.isEmpty() && Chars.isWhitespace(codePoint)) {
                                whitespaceLength += charWidth;
                                spaceTag = new WsTag(tag, wsMode);
                            } else {
                                word.pushChar(codePoint, new WsTag(tag, wsMode));
                                wordLength += charWidth;
                            }
                        }
                    }
                } else {
                    // If not preserving whitespace, everything is collapsed and the line won't
                    // start with whitespace.
                    if (Usize.gt(line.length(), 0) && whitespaceLength == 0) {
                        spaceTag = new WsTag(tag, wsMode);
                        whitespaceLength = 1;
                    }
                }
            } else {
                // Non-whitespace character: add to the current word.
                int charWidth = UnicodeWidth.charWidth(codePoint);
                if (charWidth != UnicodeWidth.NO_WIDTH) {
                    wordLength += charWidth;
                    // Special case: detect wrapping a preformatted line to switch the tag.
                    if (wsMode == WhiteSpace.PRE
                            && Usize.gt(line.length() + whitespaceLength + wordLength, width)) {
                        preWrapped = true;
                        tag = wrapTag;
                    }
                    word.pushChar(codePoint, new WsTag(tag, wsMode));
                }
            }
        }
    }

    /**
     * Adds an element, such as a fragment start, to the current word.
     *
     * @param element the element to add
     */
    void addElement(TaggedLineElement<List<Annotation>> element) {
        word.push(element.mapTag(annotations -> new WsTag(annotations, WhiteSpace.NORMAL)));
    }

    /**
     * Returns the amount of text in the block.
     *
     * @return the number of lines plus the length of the pending line and word
     */
    long textLength() {
        return text.size() + line.length() + wordLength;
    }

    /**
     * Returns whether the block has no text at all.
     *
     * @return true if the block is empty
     */
    boolean isEmpty() {
        return textLength() == 0;
    }

    /**
     * Returns the length of the current word.
     *
     * @return the word length in cells
     */
    long wordLength() {
        return wordLength;
    }

    /**
     * Returns the length of the current line.
     *
     * @return the line length in cells
     */
    long lineLength() {
        return line.length();
    }
}
