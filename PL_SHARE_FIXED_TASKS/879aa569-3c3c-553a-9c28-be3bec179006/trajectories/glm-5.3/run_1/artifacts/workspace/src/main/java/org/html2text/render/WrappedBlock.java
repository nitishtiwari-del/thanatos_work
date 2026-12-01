// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

import org.html2text.Chars;
import org.html2text.Html2TextError;
import org.html2text.RustPanic;
import org.html2text.USize;
import org.html2text.UnicodeWidth;
import org.html2text.WhiteSpace;

/** A type to build up wrapped text, allowing extra metadata for spans. */
public final class WrappedBlock<A> {
    /** A tag extended with a white-space setting. */
    static final class WithWs<A> {
        final List<A> tag;
        final WhiteSpace ws;

        WithWs(List<A> tag, WhiteSpace ws) {
            this.tag = tag;
            this.ws = ws;
        }

        @Override
        public boolean equals(Object other) {
            if (!(other instanceof WithWs<?>)) {
                return false;
            }
            WithWs<?> o = (WithWs<?>) other;
            return Objects.equals(tag, o.tag) && ws == o.ws;
        }

        @Override
        public int hashCode() {
            return Objects.hashCode(tag) * 31 + ws.hashCode();
        }
    }

    private final long width;
    private final List<TaggedLine<List<A>>> text = new ArrayList<>();
    private TaggedLine<WithWs<A>> line = new TaggedLine<>();
    private WithWs<A> spacetag;
    private final TaggedLine<WithWs<A>> word = new TaggedLine<>();
    private long wordlen;
    private long wslen;
    private boolean preWrapped;
    private final boolean padBlocks;
    private final boolean allowOverflow;
    private final List<A> defaultTag;

    /** A block which wraps to the given width. */
    public WrappedBlock(long width, boolean padBlocks, boolean allowOverflow,
            List<A> defaultTag) {
        this.width = width;
        this.padBlocks = padBlocks;
        this.allowOverflow = allowOverflow;
        this.defaultTag = defaultTag;
    }

    /** Finish the word: add it to the line, wrapping if needed. */
    private void flushWord() throws Html2TextError {
        if (!word.isEmpty()) {
            WhiteSpace wsMode = WhiteSpace.NORMAL;
            for (TaggedLine.Element<WithWs<A>> e : word.elements()) {
                if (e.str != null) {
                    wsMode = e.str.tag.ws;
                    break;
                }
            }
            preWrapped = false;
            long spaceInLine = width - line.len();
            long spaceNeeded = wslen + wordlen;
            if (USize.le(spaceNeeded, spaceInLine)) {
                if (wslen > 0) {
                    line.pushStr(new TaggedLine.TaggedString<>(" ".repeat((int) wslen),
                            takeSpacetag()));
                    wslen = 0;
                }
                line.consume(word);
            } else {
                if (spacetag != null) {
                    switch (spacetag.ws) {
                        case PRE:
                            // Not word-wrapping: output any portion that still fits.
                            if (USize.ge(wslen, spaceInLine)) {
                                wslen -= spaceInLine;
                            } else if (wslen > 0) {
                                line.pushWs(wslen, takeSpacetag());
                                wslen = 0;
                            }
                            break;
                        case NORMAL:
                            // Word-wrapping: discard any whitespace.
                            spacetag = null;
                            wslen = 0;
                            break;
                        case PRE_WRAP:
                            // Preserve whitespace except at wrap points.
                            spacetag = null;
                            wslen = 0;
                            // Remove whitespace at the start of the word, and
                            // spaces at the end of the line.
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
                while (wslen > 0) {
                    long toCopy = USize.min(wslen, width);
                    line.pushWs(toCopy, spacetag);
                    if (toCopy == width) {
                        flushLine();
                    }
                    wslen -= toCopy;
                }
                spacetag = null;

                // Either word-wrapping at the start of a line, or preformatted
                // with maybe some whitespace to keep: keep outputing the word
                // directly, hard-wrapping if needed.
                flushWordHardWrap();
            }
        }
        wordlen = 0;
    }

    /** Write the current word out, hard-wrapped. */
    private void flushWordHardWrap() throws Html2TextError {
        long lineleft = width - line.len();
        for (TaggedLine.Element<WithWs<A>> element : word.removeItems()) {
            if (element.str == null) {
                continue;
            }
            TaggedLine.TaggedString<WithWs<A>> piece = element.str;
            String s = piece.s;
            long w = piece.width();
            long wpos = 0;
            int bpos = 0;
            while (USize.gt(w - wpos, lineleft)) {
                int splitIdx = -1;
                boolean splitWhole = true;
                int i = bpos;
                while (i < s.length()) {
                    int cp = s.codePointAt(i);
                    int charCount = Character.charCount(cp);
                    Integer cwBoxed = UnicodeWidth.widthOf(cp);
                    if (cwBoxed == null) {
                        throw RustPanic.of("called `Option::unwrap()` on a `None` value");
                    }
                    long cw = cwBoxed;
                    if (USize.le(cw, lineleft)) {
                        lineleft -= cw;
                        wpos += cw;
                    } else {
                        // Check if we've made no progress, for example if the
                        // first character is 2 cells wide and we only have 1.
                        if (i == bpos && line.width() == 0) {
                            if (allowOverflow) {
                                splitIdx = charCount;
                                wpos += cw;
                                splitWhole = false;
                                break;
                            }
                            throw Html2TextError.tooNarrow();
                        }
                        splitIdx = i - bpos;
                        splitWhole = false;
                        break;
                    }
                    i += charCount;
                }
                // As in the original, if no character failed to fit, the
                // split is at zero: an empty piece, flushed and retried.
                int take = splitWhole ? 0 : splitIdx;
                line.pushStr(new TaggedLine.TaggedString<>(
                        s.substring(bpos, bpos + take), piece.tag));
                bpos += take;
                forceFlushLine();
                lineleft = width;
            }
            if (bpos == 0) {
                line.pushStr(piece);
                lineleft -= w;
            } else if (bpos < s.length()) {
                line.pushStr(new TaggedLine.TaggedString<>(
                        s.substring(bpos), piece.tag));
                lineleft -= USize.saturatingSub(w, wpos);
            }
        }
    }

    private WithWs<A> takeSpacetag() {
        WithWs<A> result = spacetag;
        spacetag = null;
        return result;
    }

    /** Flush the line if it has content. */
    private void flushLine() {
        if (!line.isEmpty()) {
            forceFlushLine();
        }
    }

    private void forceFlushLine() {
        TaggedLine<WithWs<A>> tmpLine = line;
        line = new TaggedLine<>();
        if (padBlocks) {
            tmpLine.padTo(width, new WithWs<>(new ArrayList<>(defaultTag), WhiteSpace.NORMAL));
        }
        text.add(tmpLine.mapTag(ww -> ww.tag));
    }

    /** Flush the word and the line. */
    public void flush() throws Html2TextError {
        flushWord();
        flushLine();
    }

    /** If there are any pending fragment starts, return them. */
    public List<TaggedLine.Element<List<A>>> takeTrailingFragments() {
        if (word.isEmpty()) {
            List<TaggedLine.Element<List<A>>> result = new ArrayList<>();
            for (TaggedLine.Element<WithWs<A>> e : word.removeItems()) {
                result.add(e.mapTag(ww -> ww.tag));
            }
            return result;
        }
        return new ArrayList<>();
    }

    /** Consume this block and return the lines it built. */
    public List<TaggedLine<List<A>>> intoLines() throws Html2TextError {
        flush();
        return text;
    }

    /** The number of lines of text produced so far. */
    public int textLines() {
        return text.size();
    }

    /** The length of the current word, in columns. */
    public long wordLen() {
        return wordlen;
    }

    /** The length of the current line, in columns. */
    public long lineLen() {
        return line.len();
    }

    /** Whether this block has any content at all. */
    public boolean isEmpty() {
        return text.size() + line.len() + wordlen == 0;
    }

    /**
     * Add text, wrapping it at the block's width. The whitespace mode says
     * how whitespace is treated; the tags give the annotations for normal
     * and wrapped preformatted lines.
     */
    public void addText(String text, WhiteSpace wsMode, List<A> mainTag, List<A> wrapTag)
            throws Html2TextError {
        List<A> tag = new ArrayList<>(preWrapped ? wrapTag : mainTag);
        WithWs<A> tagWs = new WithWs<>(new ArrayList<>(tag), wsMode);
        int i = 0;
        while (i < text.length()) {
            int cp = text.codePointAt(i);
            int charCount = Character.charCount(cp);
            if (Chars.isWordbreakPoint(cp) && wordlen > 0 && wsMode != WhiteSpace.PRE) {
                flushWord();
            }
            i += charCount;
            if (cp == 0x200b) {
                // A zero-width space: as we're doing the formatting, omit it.
                continue;
            }
            if (!Chars.alwaysTakesSpace(cp)) {
                if (wsMode.preserveWhitespace()) {
                    switch (cp) {
                        case '\n':
                            flushWord();
                            forceFlushLine();
                            wslen = 0;
                            spacetag = null;
                            preWrapped = false;
                            // A hard new line, so back to the main tag.
                            tag = new ArrayList<>(mainTag);
                            tagWs = new WithWs<>(new ArrayList<>(tag), wsMode);
                            break;
                        case '\t': {
                            flushWord();
                            int tabStop = 8;
                            long pos = line.len() + wordlen + wslen;
                            boolean atLeastOneSpace = false;
                            while (pos % tabStop != 0 || !atLeastOneSpace) {
                                if (USize.ge(pos, width)) {
                                    flushLine();
                                    pos = 0;
                                } else {
                                    line.pushChar(' ', tagWs);
                                    pos += 1;
                                    atLeastOneSpace = true;
                                }
                            }
                            break;
                        }
                        default:
                            Integer cwidth = UnicodeWidth.widthOf(cp);
                            if (cwidth != null) {
                                if (word.isEmpty() && Chars.isWhitespace(cp)) {
                                    wslen += cwidth;
                                    spacetag = new WithWs<>(new ArrayList<>(tag), wsMode);
                                } else {
                                    word.pushChar(cp, tagWs);
                                    wordlen += cwidth;
                                }
                            }
                            break;
                    }
                } else {
                    // Not preserving whitespace: everything is collapsed, and
                    // the line won't start with whitespace.
                    if (line.len() > 0 && wslen == 0) {
                        spacetag = new WithWs<>(new ArrayList<>(tag), wsMode);
                        wslen = 1;
                    }
                }
            } else {
                // A non-whitespace character: add to the current word.
                Integer cwidth = UnicodeWidth.widthOf(cp);
                if (cwidth != null) {
                    wordlen += cwidth;
                    // Special case: detect wrapping a preformatted line to
                    // switch the tag.
                    if (wsMode == WhiteSpace.PRE
                            && USize.gt(line.len() + wslen + wordlen, width)) {
                        preWrapped = true;
                        tag = new ArrayList<>(wrapTag);
                        tagWs = new WithWs<>(new ArrayList<>(tag), wsMode);
                    }
                    word.pushChar(cp, tagWs);
                }
            }
        }
    }

    /** Add an element (a fragment start) to the current word. */
    public void addElement(TaggedLine.Element<List<A>> elt) {
        word.push(elt.mapTag(t -> new WithWs<>(new ArrayList<>(t), WhiteSpace.NORMAL)));
    }
}
