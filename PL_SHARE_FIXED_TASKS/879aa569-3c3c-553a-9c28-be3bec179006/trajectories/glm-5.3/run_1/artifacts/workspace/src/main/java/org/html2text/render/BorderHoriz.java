// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

/** A space on a horizontal border line, and the characters which draw it. */
enum BorderSegHoriz {
    /** A pure horizontal line. */
    HORIZ('─'),
    /** Joined with a line above. */
    JOIN_ABOVE('┴'),
    /** Joins with a line below. */
    JOIN_BELOW('┬'),
    /** Joins both ways. */
    JOIN_CROSS('┼'),
    /** A vertical bar. */
    VERT('│'),
    /** A horizontal line separating two cells of a row which did not fit. */
    HORIZ_VERT('/'),
    /** A vertical bar with a join to the left. */
    JOIN_LEFT('┤'),
    /** A vertical bar with a join to the right. */
    JOIN_RIGHT('├'),
    /** A top left corner. */
    CORNER_TL('┌'),
    /** A top right corner. */
    CORNER_TR('┐'),
    /** A bottom left corner. */
    CORNER_BL('└'),
    /** A bottom right corner. */
    CORNER_BR('┘');

    private final char c;

    BorderSegHoriz(char c) {
        this.c = c;
    }

    /** The character which draws this segment. */
    char asChar() {
        return c;
    }

    /** Chop any join to the left of this cell. */
    BorderSegHoriz chopLeft() {
        switch (this) {
            case JOIN_BELOW:
                return CORNER_TL;
            case JOIN_ABOVE:
                return CORNER_BL;
            case JOIN_CROSS:
                return JOIN_RIGHT;
            case JOIN_LEFT:
                return VERT;
            case CORNER_TR:
            case CORNER_BR:
                return VERT;
            default:
                return this;
        }
    }

    /** Chop any join to the right of this cell. */
    BorderSegHoriz chopRight() {
        switch (this) {
            case JOIN_BELOW:
                return CORNER_TR;
            case JOIN_ABOVE:
                return CORNER_BR;
            case JOIN_CROSS:
                return JOIN_LEFT;
            case JOIN_RIGHT:
                return VERT;
            case CORNER_TL:
            case CORNER_BL:
                return VERT;
            default:
                return this;
        }
    }
}

/**
 * A dividing line between table rows which tracks intersections with
 * vertical lines. It may also have actual text, when cells span multiple
 * rows and extend through the row.
 */
public final class BorderHoriz<T> {
    private List<BorderSegHoriz> segments = new ArrayList<>();
    private final T tag;
    private final List<Long> holePositions = new ArrayList<>();
    private final List<TaggedLine.Element<T>> holes = new ArrayList<>();

    /** Create a new blank border line. */
    public static <T> BorderHoriz<T> blank(long width, T tag) {
        BorderHoriz<T> line = new BorderHoriz<>(tag);
        for (long i = 0; i < width; i++) {
            line.segments.add(BorderSegHoriz.HORIZ);
        }
        return line;
    }

    /** Create a new border line of the given type. */
    public static <T> BorderHoriz<T> ofType(long width, BorderSegHoriz type, T tag) {
        BorderHoriz<T> line = new BorderHoriz<>(tag);
        for (long i = 0; i < width; i++) {
            line.segments.add(type);
        }
        return line;
    }

    private BorderHoriz(T tag) {
        this.tag = tag;
    }

    /** Stretch the line to at least the specified width. */
    void stretchTo(long width) {
        while (org.html2text.USize.gt(width, segments.size())) {
            segments.add(BorderSegHoriz.HORIZ);
        }
    }

    private void set(long x, BorderSegHoriz seg) {
        while (segments.size() <= x) {
            segments.add(BorderSegHoriz.HORIZ);
        }
        segments.set((int) x, seg);
    }

    /** Make a join to a line above at the xth cell. */
    void joinAbove(long x) {
        stretchTo(x + 1);
        BorderSegHoriz prev = segments.get((int) x);
        BorderSegHoriz next;
        switch (prev) {
            case HORIZ:
            case JOIN_ABOVE:
                next = BorderSegHoriz.JOIN_ABOVE;
                break;
            case JOIN_BELOW:
            case JOIN_CROSS:
                next = BorderSegHoriz.JOIN_CROSS;
                break;
            case VERT:
                next = BorderSegHoriz.VERT;
                break;
            case JOIN_LEFT:
                next = BorderSegHoriz.JOIN_LEFT;
                break;
            case JOIN_RIGHT:
                next = BorderSegHoriz.JOIN_RIGHT;
                break;
            case CORNER_TL:
                next = BorderSegHoriz.JOIN_RIGHT;
                break;
            case CORNER_TR:
                next = BorderSegHoriz.JOIN_LEFT;
                break;
            case CORNER_BL:
                next = BorderSegHoriz.CORNER_BL;
                break;
            case CORNER_BR:
                next = BorderSegHoriz.CORNER_BR;
                break;
            case HORIZ_VERT:
            default:
                next = BorderSegHoriz.HORIZ_VERT;
                break;
        }
        set(x, next);
    }

    /** Make a join to a line below at the xth cell. */
    void joinBelow(long x) {
        stretchTo(x + 1);
        BorderSegHoriz prev = segments.get((int) x);
        BorderSegHoriz next;
        switch (prev) {
            case HORIZ:
            case JOIN_BELOW:
                next = BorderSegHoriz.JOIN_BELOW;
                break;
            case JOIN_ABOVE:
            case JOIN_CROSS:
                next = BorderSegHoriz.JOIN_CROSS;
                break;
            case VERT:
                next = BorderSegHoriz.VERT;
                break;
            case JOIN_LEFT:
                next = BorderSegHoriz.JOIN_LEFT;
                break;
            case JOIN_RIGHT:
                next = BorderSegHoriz.JOIN_RIGHT;
                break;
            case CORNER_TL:
                next = BorderSegHoriz.CORNER_TL;
                break;
            case CORNER_TR:
                next = BorderSegHoriz.CORNER_TR;
                break;
            case CORNER_BL:
                next = BorderSegHoriz.JOIN_RIGHT;
                break;
            case CORNER_BR:
                next = BorderSegHoriz.JOIN_LEFT;
                break;
            case HORIZ_VERT:
            default:
                next = BorderSegHoriz.HORIZ_VERT;
                break;
        }
        set(x, next);
    }

    /** Merge a (possibly partial) border line below into this one. */
    void mergeFromBelow(BorderHoriz<T> other, long pos) {
        for (int idx = 0; idx < other.segments.size(); idx++) {
            BorderSegHoriz seg = other.segments.get(idx);
            switch (seg) {
                case JOIN_ABOVE:
                case JOIN_BELOW:
                case JOIN_CROSS:
                case CORNER_BL:
                case CORNER_BR:
                    joinBelow(idx + pos);
                    break;
                default:
                    break;
            }
        }
    }

    /** Merge a (possibly partial) border line above into this one. */
    void mergeFromAbove(BorderHoriz<T> other, long pos) {
        for (int idx = 0; idx < other.segments.size(); idx++) {
            BorderSegHoriz seg = other.segments.get(idx);
            switch (seg) {
                case JOIN_ABOVE:
                case JOIN_BELOW:
                case JOIN_CROSS:
                case CORNER_TL:
                case CORNER_TR:
                    joinAbove(idx + pos);
                    break;
                default:
                    break;
            }
        }
    }

    /** A string of spaces and vertical lines which would match just above this line. */
    String toVerticalLinesAbove() {
        StringBuilder result = new StringBuilder();
        for (BorderSegHoriz seg : segments) {
            switch (seg) {
                case JOIN_ABOVE:
                case JOIN_CROSS:
                case CORNER_BL:
                case CORNER_BR:
                    result.append('│');
                    break;
                default:
                    result.append(' ');
                    break;
            }
        }
        return result.toString();
    }

    /** Add a chunk of text on top of the line. */
    void addTextSpan(long pos, TaggedLine.Element<T> t) {
        stretchTo(pos + t.width());
        // Adjust the line pieces on either side.
        if (pos > 0 && pos - 1 < segments.size()) {
            segments.set((int) (pos - 1), segments.get((int) (pos - 1)).chopRight());
        }
        long rpos = pos + t.width();
        if (rpos < segments.size()) {
            segments.set((int) rpos, segments.get((int) rpos).chopLeft());
        }
        holePositions.add(pos);
        holes.add(t);
    }

    /** The number of segments. */
    long width() {
        return segments.size();
    }

    /** Whether the line has any text punched through it. */
    boolean hasHoles() {
        return !holes.isEmpty();
    }

    /** Turn into a string with drawing characters. */
    public String toString() {
        StringBuilder result = new StringBuilder();
        long pos = 0;
        for (int i = 0; i < holes.size(); i++) {
            long holepos = holePositions.get(i);
            TaggedLine.Element<T> hole = holes.get(i);
            for (long j = pos; j < holepos; j++) {
                result.append(segments.get((int) j).asChar());
            }
            pos = holepos;
            result.append(hole.asString());
            pos += hole.width();
        }
        for (long j = pos; j < segments.size(); j++) {
            result.append(segments.get((int) j).asChar());
        }
        return result.toString();
    }

    /** Extend the line to at least the given length. */
    void extendTo(long len) {
        while (segments.size() < len) {
            segments.add(BorderSegHoriz.HORIZ);
        }
    }

    /** Convert into a tagged line, squashing the border into a string. */
    TaggedLine<T> intoTaggedLine() {
        long pos = 0;
        TaggedLine<T> result = new TaggedLine<>();
        for (int i = 0; i < holes.size(); i++) {
            long holepos = holePositions.get(i);
            TaggedLine.Element<T> hole = holes.get(i);
            if (holepos > pos) {
                StringBuilder s = new StringBuilder();
                for (long j = pos; j < holepos; j++) {
                    s.append(segments.get((int) j).asChar());
                }
                result.pushStr(new TaggedLine.TaggedString<>(s.toString(), tag));
                pos = holepos;
            }
            pos += hole.width();
            result.push(hole);
        }
        if (pos < segments.size()) {
            StringBuilder s = new StringBuilder();
            for (long j = pos; j < segments.size(); j++) {
                s.append(segments.get((int) j).asChar());
            }
            result.pushStr(new TaggedLine.TaggedString<>(s.toString(), tag));
        }
        return result;
    }

    /** The tag of the line. */
    T tag() {
        return tag;
    }
}
