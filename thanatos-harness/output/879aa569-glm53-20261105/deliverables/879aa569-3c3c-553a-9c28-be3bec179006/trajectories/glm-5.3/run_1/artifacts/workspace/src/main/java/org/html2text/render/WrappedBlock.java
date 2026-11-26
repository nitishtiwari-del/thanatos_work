package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

import org.html2text.HtmlError;
import org.html2text.WhiteSpace;
import org.html2text.util.Text;
import org.html2text.util.UnicodeWidth;

/**
 * A block of text being wrapped, allowing extra metadata for spans.
 *
 * <p>The block keeps the finished lines, the line being built and the word
 * being built up, so that a word which does not fit can be wrapped as a
 * whole.
 *
 * @param <T> the tag type
 */
public final class WrappedBlock<T> {
    /** A tag with the white-space mode it was added in. */
    public record Wws<T>(T tag, WhiteSpace whiteSpace) {
    }

    /** A width meaning "unlimited": the line is already wider than the block. */
    private static final long HUGE = Long.MAX_VALUE;

    private final int width;
    private final List<TaggedLine<T>> text = new ArrayList<>();
    private TaggedLine<Wws<T>> line = new TaggedLine<>();
    private Wws<T> spacetag;
    private TaggedLine<Wws<T>> word = new TaggedLine<>();
    private int wordlen;
    private int wslen;
    /** If true, we've been forced to wrap a preformatted line. */
    private boolean preWrapped;
    private final boolean padBlocks;
    private final boolean allowOverflow;
    private final T defaultTag;

    /** A new block wrapping to the given width. */
    public WrappedBlock(int width, boolean padBlocks, boolean allowOverflow, T defaultTag) {
        this.width = width;
        this.padBlocks = padBlocks;
        this.allowOverflow = allowOverflow;
        this.defaultTag = defaultTag;
    }

    /** The width this block wraps to. */
    public int width() {
        return width;
    }

    /** The width of the word being built. */
    public int wordLen() {
        return wordlen;
    }

    /** The width of the line being built. */
    public int lineLen() {
        return line.len();
    }

    /** The space left on the line being built, as the original's width subtraction does it. */
    private long spaceInLine() {
        if (line.len() > width) {
            return HUGE;
        }
        return width - line.len();
    }

    /** Finish the current word, wrapping if it does not fit. */
    private void flushWord() throws HtmlError {
        if (!word.isEmpty()) {
            WhiteSpace wsMode = WhiteSpace.NORMAL;
            for (TaggedLineElement<Wws<T>> e : word.elements()) {
                if (e instanceof TaggedLineElement.Str<Wws<T>> ts) {
                    wsMode = ts.tagged().tag().whiteSpace();
                    break;
                }
            }
            preWrapped = false;
            long spaceInLine = spaceInLine();
            long spaceNeeded = (long) wslen + wordlen;
            if (spaceNeeded <= spaceInLine) {
                // Got enough space
                if (wslen > 0) {
                    Wws<T> spaceTag = spacetag;
                    spacetag = null;
                    line.pushStr(new TaggedString<>(" ".repeat(wslen), spaceTag));
                    wslen = 0;
                }
                line.consume(word);
                word = new TaggedLine<>();
            } else {
                // Not enough space
                if (spacetag != null) {
                    switch (spacetag.whiteSpace()) {
                        case PRE -> {
                            // We're not word-wrapping, so output any portion
                            // that still fits.
                            if (wslen >= spaceInLine) {
                                // Skip the whitespace
                                wslen -= (int) spaceInLine;
                            } else if (wslen > 0) {
                                line.pushWs(wslen, spacetag);
                                spacetag = null;
                                wslen = 0;
                            }
                        }
                        case NORMAL -> {
                            // We're word-wrapping, so discard any whitespace.
                            spacetag = null;
                            wslen = 0;
                        }
                        case PRE_WRAP -> {
                            // Preserving whitespace except at wrap points.
                            spacetag = null;
                            wslen = 0;
                            // Remove whitespace at the start of the word.
                            word.removeLeadingWhitespace();
                            // And remove spaces at the end of the line.
                            line.removeTrailingSpaces();
                        }
                    }
                }
                // Start a new line
                flushLine();

                if (wsMode == WhiteSpace.PRE) {
                    preWrapped = true;
                }

                // Write any remaining whitespace
                while (wslen > 0) {
                    int toCopy = Math.min(wslen, width);
                    line.pushWs(toCopy, spacetag);
                    if (toCopy == width) {
                        flushLine();
                    }
                    wslen -= toCopy;
                }
                spacetag = null;

                // At this point, either we're word-wrapping and at the start
                // of the line, or we're preformatted and may have some
                // whitespace at the start of the line.  In either case we just
                // keep outputting the word directly, hard wrapping if needed.
                flushWordHardWrap();
            }
        }
        wordlen = 0;
    }

    /**
     * Write the current word out, hard-wrapped.  This may originally be
     * preformatted, or be a word which just doesn't fit on the line.
     */
    private void flushWordHardWrap() throws HtmlError {
        long lineleft = spaceInLine();
        for (TaggedLineElement<Wws<T>> element : word.removeItems()) {
            if (!(element instanceof TaggedLineElement.Str<Wws<T>> piece)) {
                continue;
            }
            String s = piece.tagged().s();
            int w = piece.width();
            int wpos = 0;
            int bpos = 0;
            while (w - wpos > lineleft) {
                int splitIdx = 0;
                int i = bpos;
                while (i < s.length()) {
                    int c = s.codePointAt(i);
                    int charCount = Character.charCount(c);
                    int cWidth = UnicodeWidth.charWidth(c);
                    if (cWidth == UnicodeWidth.NONE) {
                        throw new org.html2text.RustPanic(
                                "called `Option::unwrap()` on a `None` value");
                    }
                    int idx = i - bpos;
                    if (cWidth <= lineleft) {
                        lineleft -= cWidth;
                        wpos += cWidth;
                        i += charCount;
                    } else {
                        // Check if we've made no progress, for example if the
                        // first character is 2 cells wide and we only have a
                        // width of 1.
                        if (idx == 0 && line.width() == 0) {
                            if (allowOverflow) {
                                splitIdx = charCount;
                                wpos += cWidth;
                                break;
                            }
                            throw HtmlError.of(HtmlError.Kind.TOO_NARROW);
                        }
                        splitIdx = idx;
                        break;
                    }
                }
                line.pushStr(new TaggedString<>(s.substring(bpos, bpos + splitIdx),
                        piece.tagged().tag()));
                bpos += splitIdx;
                forceFlushLine();
                lineleft = width;
            }
            if (bpos == 0) {
                line.pushStr(piece.tagged());
                lineleft = subUspace(lineleft, w);
            } else if (bpos < s.length()) {
                line.pushStr(new TaggedString<>(s.substring(bpos), piece.tagged().tag()));
                lineleft -= Math.max(w - wpos, 0);
            }
        }
    }

    /**
     * Subtract, as the original's unsigned subtraction does it: a negative
     * result wraps round to a value larger than any width.
     */
    private static long subUspace(long value, int amount) {
        long out = value - amount;
        return out < 0 ? HUGE : out;
    }

    /** Flush the line being built, if it has any content. */
    private void flushLine() {
        if (!line.isEmpty()) {
            forceFlushLine();
        }
    }

    /** Move the line being built into the finished lines. */
    private void forceFlushLine() {
        TaggedLine<Wws<T>> tmpLine = line;
        line = new TaggedLine<>();
        if (padBlocks) {
            tmpLine.padTo(width, new Wws<>(defaultTag, WhiteSpace.NORMAL));
        }
        text.add(tmpLine.mapTag(Wws::tag));
    }

    /** Flush the word being built and the line being built. */
    private void flush() throws HtmlError {
        flushWord();
        flushLine();
    }

    /** If there are any pending fragment starts, return them. */
    public List<TaggedLineElement<T>> takeTrailingFragments() {
        if (word.isEmpty()) {
            List<TaggedLineElement<T>> out = new ArrayList<>();
            for (TaggedLineElement<Wws<T>> e : word.removeItems()) {
                out.add(e.mapTag(Wws::tag));
            }
            return out;
        }
        return new ArrayList<>();
    }

    /** The finished lines, after flushing. */
    public List<TaggedLine<T>> intoLines() throws HtmlError {
        flush();
        return text;
    }

    /** The finished lines so far, without flushing. */
    public List<TaggedLine<T>> lines() {
        return text;
    }

    /**
     * Add some text to the block, wrapping it as the given white-space mode
     * says.
     */
    public void addText(String text, WhiteSpace wsMode, T mainTag, T wrapTag) throws HtmlError {
        // We walk character by character.
        // 1. First, build up whitespace columns in wslen.
        //    - In normal mode wslen will always be 0 or 1.
        //    - If wslen > 0, then spacetag will always be set.
        // 2. Next build up a word (non-whitespace).
        // 2a. If the word gets too long for the line, it is hard-wrapped.
        // 2b. If we get to more whitespace, output the first whitespace and
        //     the word and continue.
        //
        // In "pre" mode, we treat whitespace other than newlines as word
        // characters.
        T tag = preWrapped ? wrapTag : mainTag;
        int idx = 0;
        while (idx < text.length()) {
            int c = text.codePointAt(idx);
            idx += Character.charCount(c);
            if (isWordbreakPoint(c) && wordlen > 0 && wsMode != WhiteSpace.PRE) {
                flushWord();
            }

            if (c == '\u200B') {
                // This is a zero-width space.  As we're doing the formatting,
                // we can just omit it.
                continue;
            } else if (!alwaysTakesSpace(c)) {
                if (wsMode.preserveWhitespace()) {
                    switch (c) {
                        case '\n' -> {
                            flushWord();
                            forceFlushLine();
                            wslen = 0;
                            spacetag = null;
                            preWrapped = false;
                            // Hard new line, so back to the main tag.
                            tag = mainTag;
                        }
                        case '\t' -> {
                            // Flush the word.
                            flushWord();

                            final int tabStop = 8;
                            long pos = line.len() + wordlen + wslen;
                            boolean atLeastOneSpace = false;
                            while (pos % tabStop != 0 || !atLeastOneSpace) {
                                if (pos >= width) {
                                    flushLine();
                                    pos = 0;
                                } else {
                                    line.pushChar(' ', new Wws<>(tag, wsMode));
                                    pos += 1;
                                    atLeastOneSpace = true;
                                }
                            }
                        }
                        default -> {
                            int cwidth = UnicodeWidth.charWidth(c);
                            if (cwidth != UnicodeWidth.NONE) {
                                if (word.isEmpty() && Text.isWhitespace(c)) {
                                    wslen += cwidth;
                                    spacetag = new Wws<>(tag, wsMode);
                                } else {
                                    // Add the character.
                                    word.pushChar(c, new Wws<>(tag, wsMode));
                                    wordlen += cwidth;
                                }
                            }
                        }
                    }
                } else {
                    // If not preserving whitespace, everything is collapsed,
                    // and the line won't start with whitespace.
                    if (line.len() > 0 && wslen == 0) {
                        spacetag = new Wws<>(tag, wsMode);
                        wslen = 1;
                    }
                }
            } else {
                // Non-whitespace character: add to the current word.
                int cwidth = UnicodeWidth.charWidth(c);
                if (cwidth != UnicodeWidth.NONE) {
                    wordlen += cwidth;
                    // Special case: detect wrapping preformatted lines, to
                    // switch the tag.
                    if (wsMode == WhiteSpace.PRE && (long) line.len() + wslen + wordlen > width) {
                        preWrapped = true;
                        tag = wrapTag;
                    }
                    word.pushChar(c, new Wws<>(tag, wsMode));
                }
            }
        }
    }

    /** Add an element (a fragment start) to the word being built. */
    public void addElement(TaggedLineElement<T> elt) {
        word.push(elt.mapTag(t -> new Wws<>(t, WhiteSpace.NORMAL)));
    }

    /** Whether this character always takes space: non-whitespace and hard spaces. */
    static boolean alwaysTakesSpace(int c) {
        if (c == '\u00A0') {
            return true;
        }
        return !Text.isWhitespace(c);
    }

    /** Whether a word before this character is allowed to be broken. */
    static boolean isWordbreakPoint(int c) {
        if (c == '\u00A0') {
            return false;
        }
        if (c == '\u200B') {
            return true;
        }
        return Text.isWhitespace(c);
    }

    /** The number of columns of text in this block, including the parts being built. */
    public int textLen() {
        return text.size() + line.len() + wordlen;
    }

    /** Whether this block has no text at all. */
    public boolean isEmpty() {
        return textLen() == 0;
    }
}
