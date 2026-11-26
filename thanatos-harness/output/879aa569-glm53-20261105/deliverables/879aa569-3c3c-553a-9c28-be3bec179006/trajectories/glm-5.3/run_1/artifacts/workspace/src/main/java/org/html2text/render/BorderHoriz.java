package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

/**
 * A dividing line between table rows, which tracks its intersections with
 * vertical lines.
 *
 * <p>It may also have actual text on it, when cells span several rows and
 * extend through the row.
 *
 * @param <T> the tag type
 */
public final class BorderHoriz<T> {
    /** The kinds of piece a horizontal line is made of. */
    private enum Seg {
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
        /** A horizontal line separating two cells which would not fit side by side. */
        HORIZ_VERT('/'),
        /** A vertical bar with a join to the left. */
        JOIN_LEFT('┤'),
        /** A vertical bar with a join to the right. */
        JOIN_RIGHT('├'),
        /** Top left corner. */
        CORNER_TL('┌'),
        /** Top right corner. */
        CORNER_TR('┐'),
        /** Bottom left corner. */
        CORNER_BL('└'),
        /** Bottom right corner. */
        CORNER_BR('┘');

        private final char c;

        Seg(char c) {
            this.c = c;
        }
    }

    /** A piece of text on top of the line, with its position. */
    private record Hole<T>(int pos, TaggedLineElement<T> element) {
    }

    private final List<Seg> segments = new ArrayList<>();
    /** The tag associated with the lines. */
    private final T tag;
    private final List<Hole<T>> holes = new ArrayList<>();

    /** A new blank border line of the given width. */
    public static <T> BorderHoriz<T> blank(int width, T tag) {
        BorderHoriz<T> out = new BorderHoriz<>(tag);
        out.stretchTo(width);
        return out;
    }

    private BorderHoriz(T tag) {
        this.tag = tag;
    }

    /** A new border line of the given width, all of the same kind. */
    public static <T> BorderHoriz<T> ofType(int width, BorderSegType type, T tag) {
        BorderHoriz<T> out = new BorderHoriz<>(tag);
        for (int i = 0; i < width; i++) {
            out.segments.add(type == BorderSegType.HORIZ_VERT ? Seg.HORIZ_VERT : Seg.HORIZ);
        }
        return out;
    }

    /** The kinds of line a new border can be made of. */
    public enum BorderSegType {
        /** A pure horizontal line. */
        HORIZ,
        /** A horizontal line separating stacked table cells. */
        HORIZ_VERT
    }

    /** Stretch the line to at least the specified width. */
    public void stretchTo(int width) {
        while (width > segments.size()) {
            segments.add(Seg.HORIZ);
        }
    }

    /** Make a join to a line above at the given cell. */
    public void joinAbove(int x) {
        stretchTo(x + 1);
        segments.set(x, switch (segments.get(x)) {
            case HORIZ, JOIN_ABOVE -> Seg.JOIN_ABOVE;
            case JOIN_BELOW, JOIN_CROSS -> Seg.JOIN_CROSS;
            case VERT -> Seg.VERT;
            case JOIN_LEFT -> Seg.JOIN_LEFT;
            case JOIN_RIGHT -> Seg.JOIN_RIGHT;
            case CORNER_TL -> Seg.JOIN_RIGHT;
            case CORNER_TR -> Seg.JOIN_LEFT;
            case CORNER_BL -> Seg.CORNER_BL;
            case CORNER_BR -> Seg.CORNER_BR;
            case HORIZ_VERT -> Seg.HORIZ_VERT;
        });
    }

    /** Make a join to a line below at the given cell. */
    public void joinBelow(int x) {
        stretchTo(x + 1);
        segments.set(x, switch (segments.get(x)) {
            case HORIZ, JOIN_BELOW -> Seg.JOIN_BELOW;
            case JOIN_ABOVE, JOIN_CROSS -> Seg.JOIN_CROSS;
            case VERT -> Seg.VERT;
            case JOIN_LEFT -> Seg.JOIN_LEFT;
            case JOIN_RIGHT -> Seg.JOIN_RIGHT;
            case CORNER_TL -> Seg.CORNER_TL;
            case CORNER_TR -> Seg.CORNER_TR;
            case CORNER_BL -> Seg.JOIN_RIGHT;
            case CORNER_BR -> Seg.JOIN_LEFT;
            case HORIZ_VERT -> Seg.HORIZ_VERT;
        });
    }

    /** Merge a (possibly partial) border line below into this one. */
    public void mergeFromBelow(BorderHoriz<T> other, int pos) {
        for (int idx = 0; idx < other.segments.size(); idx++) {
            switch (other.segments.get(idx)) {
                case HORIZ, VERT, JOIN_LEFT, JOIN_RIGHT, CORNER_TL, CORNER_TR, HORIZ_VERT:
                    break;
                case JOIN_ABOVE, JOIN_BELOW, JOIN_CROSS, CORNER_BL, CORNER_BR:
                    joinBelow(idx + pos);
                    break;
            }
        }
    }

    /** Merge a (possibly partial) border line above into this one. */
    public void mergeFromAbove(BorderHoriz<T> other, int pos) {
        for (int idx = 0; idx < other.segments.size(); idx++) {
            switch (other.segments.get(idx)) {
                case HORIZ, VERT, JOIN_LEFT, JOIN_RIGHT, CORNER_BL, CORNER_BR, HORIZ_VERT:
                    break;
                case JOIN_ABOVE, JOIN_BELOW, JOIN_CROSS, CORNER_TL, CORNER_TR:
                    joinAbove(idx + pos);
                    break;
            }
        }
    }

    /** A string of spaces and vertical lines which would match just above this line. */
    public String toVerticalLinesAbove() {
        StringBuilder sb = new StringBuilder();
        for (Seg seg : segments) {
            sb.append(switch (seg) {
                case HORIZ, JOIN_BELOW, VERT, JOIN_LEFT, JOIN_RIGHT, CORNER_TL, CORNER_TR,
                        HORIZ_VERT -> ' ';
                case JOIN_ABOVE, JOIN_CROSS, CORNER_BL, CORNER_BR -> '│';
            });
        }
        return sb.toString();
    }

    /** Add a chunk of text on top of the line. */
    public void addTextSpan(int pos, TaggedLineElement<T> t) {
        stretchTo(pos + t.width());
        // Adjust the line pieces on either side.
        if (pos > 0 && pos - 1 < segments.size()) {
            chopRight(segments, pos - 1);
        }
        int rpos = pos + t.width();
        if (rpos < segments.size()) {
            chopLeft(segments, rpos);
        }
        holes.add(new Hole<>(pos, t));
    }

    private static void chopLeft(List<Seg> segments, int x) {
        segments.set(x, switch (segments.get(x)) {
            case HORIZ, HORIZ_VERT -> segments.get(x);
            case JOIN_BELOW -> Seg.CORNER_TL;
            case JOIN_ABOVE -> Seg.CORNER_BL;
            case JOIN_CROSS -> Seg.JOIN_RIGHT;
            case VERT -> Seg.VERT;
            case JOIN_LEFT -> Seg.VERT;
            case JOIN_RIGHT -> Seg.JOIN_RIGHT;
            case CORNER_TL -> Seg.CORNER_TL;
            case CORNER_TR -> Seg.VERT;
            case CORNER_BL -> Seg.CORNER_BL;
            case CORNER_BR -> Seg.VERT;
        });
    }

    private static void chopRight(List<Seg> segments, int x) {
        segments.set(x, switch (segments.get(x)) {
            case HORIZ, HORIZ_VERT -> segments.get(x);
            case JOIN_BELOW -> Seg.CORNER_TR;
            case JOIN_ABOVE -> Seg.CORNER_BR;
            case JOIN_CROSS -> Seg.JOIN_LEFT;
            case VERT -> Seg.VERT;
            case JOIN_LEFT -> Seg.JOIN_LEFT;
            case JOIN_RIGHT -> Seg.VERT;
            case CORNER_TL -> Seg.VERT;
            case CORNER_TR -> Seg.CORNER_TR;
            case CORNER_BL -> Seg.VERT;
            case CORNER_BR -> Seg.CORNER_BR;
        });
    }

    /** Turn into a string with drawing characters. */
    public String toPlainText() {
        StringBuilder result = new StringBuilder();
        int pos = 0;

        for (Hole<T> hole : holes) {
            for (int i = pos; i < hole.pos() && i < segments.size(); i++) {
                result.append(segments.get(i).c);
            }
            result.append(hole.element().asStr());
            pos = hole.pos() + hole.element().width();
        }
        for (int i = pos; i < segments.size(); i++) {
            result.append(segments.get(i).c);
        }
        return result.toString();
    }

    /** Stretch the line to the given width, if it is shorter. */
    public void extendTo(int len) {
        while (segments.size() < len) {
            segments.add(Seg.HORIZ);
        }
    }

    /** Whether no text has been punched through the line. */
    public boolean hasNoHoles() {
        return holes.isEmpty();
    }

    /** The tag the line's segments carry. */
    public T tag() {
        return tag;
    }

    /** Turn into a tagged line. */
    public TaggedLine<T> intoTaggedLine() {
        int pos = 0;
        TaggedLine<T> result = new TaggedLine<>();

        for (Hole<T> hole : holes) {
            if (hole.pos() > pos) {
                StringBuilder s = new StringBuilder();
                for (int i = pos; i < hole.pos(); i++) {
                    s.append(segments.get(i).c);
                }
                result.pushStr(new TaggedString<>(s.toString(), tag));
                pos = hole.pos();
            }
            pos += hole.element().width();
            result.push(hole.element());
        }
        if (pos < segments.size()) {
            StringBuilder s = new StringBuilder();
            for (int i = pos; i < segments.size(); i++) {
                s.append(segments.get(i).c);
            }
            result.pushStr(new TaggedString<>(s.toString(), tag));
        }
        return result;
    }
}
