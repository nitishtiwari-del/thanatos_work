// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayList;
import java.util.List;

import html2text.Usize;

/**
 * A dividing line between table rows which tracks its intersections with vertical lines.
 *
 * <p>It may also carry text, when cells span several rows and extend through the row.
 *
 * @param <T> the type of the metadata
 */
public final class BorderHoriz<T> {

    /** A space on a horizontal row. */
    enum Seg {
        /** Pure horizontal line. */
        HORIZ('─'),
        /** Joined with a line above. */
        JOIN_ABOVE('┴'),
        /** Joins with a line below. */
        JOIN_BELOW('┬'),
        /** Joins both ways. */
        JOIN_CROSS('┼'),
        /** Vertical bar. */
        VERT('│'),
        /** Horizontal line separating two cells of a row which would not fit side by side. */
        HORIZ_VERT('/'),
        /** Vertical bar with a join to the left. */
        JOIN_LEFT('┤'),
        /** Vertical bar with a join to the right. */
        JOIN_RIGHT('├'),
        /** Top left corner. */
        CORNER_TL('┌'),
        /** Top right corner. */
        CORNER_TR('┐'),
        /** Bottom left corner. */
        CORNER_BL('└'),
        /** Bottom right corner. */
        CORNER_BR('┘');

        private final char character;

        Seg(char character) {
            this.character = character;
        }

        char character() {
            return character;
        }

        /** Returns this segment with any join to its left chopped off. */
        Seg chopLeft() {
            return switch (this) {
                case JOIN_BELOW -> CORNER_TL;
                case JOIN_ABOVE -> CORNER_BL;
                case JOIN_CROSS -> JOIN_RIGHT;
                case JOIN_LEFT -> VERT;
                case CORNER_TR, CORNER_BR -> VERT;
                default -> this;
            };
        }

        /** Returns this segment with any join to its right chopped off. */
        Seg chopRight() {
            return switch (this) {
                case JOIN_BELOW -> CORNER_TR;
                case JOIN_ABOVE -> CORNER_BR;
                case JOIN_CROSS -> JOIN_LEFT;
                case JOIN_RIGHT -> VERT;
                case CORNER_TL, CORNER_BL -> VERT;
                default -> this;
            };
        }
    }

    private final List<Seg> segments = new ArrayList<>();
    private final T tag;
    /** Parts of text which punch a hole through the line, with their positions. */
    private final List<Hole<T>> holes = new ArrayList<>();

    /**
     * A piece of text on top of the line.
     *
     * @param <T> the type of the metadata
     * @param position where the text starts
     * @param element the text
     */
    private record Hole<T>(long position, TaggedLineElement<T> element) {
    }

    /**
     * Creates a new blank border line.
     *
     * @param width the width of the line
     * @param tag the metadata of the line
     */
    public BorderHoriz(long width, T tag) {
        this(width, Seg.HORIZ, tag);
    }

    /**
     * Creates a new blank border line of a given type.
     *
     * @param width the width of the line
     * @param type the segment the line is made of
     * @param tag the metadata of the line
     */
    BorderHoriz(long width, Seg type, T tag) {
        this.tag = tag;
        int count = Usize.toIndex(width);
        for (int i = 0; i < count; i++) {
            segments.add(type);
        }
    }

    /**
     * Returns the metadata of this line.
     *
     * @return the tag
     */
    T tag() {
        return tag;
    }

    /**
     * Returns whether this line carries any text.
     *
     * @return true if there are no holes
     */
    boolean holesEmpty() {
        return holes.isEmpty();
    }

    /**
     * Stretches the line to at least the given width.
     *
     * @param width the width to stretch to
     */
    public void stretchTo(long width) {
        while (Usize.gt(width, segments.size())) {
            segments.add(Seg.HORIZ);
        }
    }

    /**
     * Makes a join to a line above at the given cell.
     *
     * @param position the cell to join at
     */
    void joinAbove(long position) {
        stretchTo(position + 1);
        int index = Usize.toIndex(position);
        Seg previous = segments.get(index);
        Seg next = switch (previous) {
            case HORIZ, JOIN_ABOVE -> Seg.JOIN_ABOVE;
            case JOIN_BELOW, JOIN_CROSS -> Seg.JOIN_CROSS;
            case CORNER_TL -> Seg.JOIN_RIGHT;
            case CORNER_TR -> Seg.JOIN_LEFT;
            default -> previous;
        };
        segments.set(index, next);
    }

    /**
     * Makes a join to a line below at the given cell.
     *
     * @param position the cell to join at
     */
    void joinBelow(long position) {
        stretchTo(position + 1);
        int index = Usize.toIndex(position);
        Seg previous = segments.get(index);
        Seg next = switch (previous) {
            case HORIZ, JOIN_BELOW -> Seg.JOIN_BELOW;
            case JOIN_ABOVE, JOIN_CROSS -> Seg.JOIN_CROSS;
            case CORNER_BL -> Seg.JOIN_RIGHT;
            case CORNER_BR -> Seg.JOIN_LEFT;
            default -> previous;
        };
        segments.set(index, next);
    }

    /**
     * Merges a (possibly partial) border line below into this one.
     *
     * @param other the line below
     * @param position where the other line starts
     */
    void mergeFromBelow(BorderHoriz<T> other, long position) {
        for (int index = 0; index < other.segments.size(); index++) {
            switch (other.segments.get(index)) {
                case JOIN_ABOVE, JOIN_BELOW, JOIN_CROSS, CORNER_BL, CORNER_BR:
                    joinBelow(index + position);
                    break;
                default:
                    break;
            }
        }
    }

    /**
     * Merges a (possibly partial) border line above into this one.
     *
     * @param other the line above
     * @param position where the other line starts
     */
    void mergeFromAbove(BorderHoriz<T> other, long position) {
        for (int index = 0; index < other.segments.size(); index++) {
            switch (other.segments.get(index)) {
                case JOIN_ABOVE, JOIN_BELOW, JOIN_CROSS, CORNER_TL, CORNER_TR:
                    joinAbove(index + position);
                    break;
                default:
                    break;
            }
        }
    }

    /**
     * Returns a string of spaces and vertical lines which matches just above this line.
     *
     * @return the line of padding
     */
    String toVerticalLinesAbove() {
        StringBuilder result = new StringBuilder();
        for (Seg segment : segments) {
            result.append(switch (segment) {
                case JOIN_ABOVE, JOIN_CROSS, CORNER_BL, CORNER_BR -> '│';
                default -> ' ';
            });
        }
        return result.toString();
    }

    /**
     * Adds a chunk of text on top of the line.
     *
     * @param position where the text starts
     * @param element the text
     */
    void addTextSpan(long position, TaggedLineElement<T> element) {
        stretchTo(position + element.width());
        // Adjust the line pieces on either side.
        if (Usize.gt(position, 0)) {
            int left = Usize.toIndex(position - 1);
            if (left < segments.size()) {
                segments.set(left, segments.get(left).chopRight());
            }
        }
        long right = position + element.width();
        if (Usize.lt(right, segments.size())) {
            int index = Usize.toIndex(right);
            segments.set(index, segments.get(index).chopLeft());
        }
        holes.add(new Hole<>(position, element));
    }

    /**
     * Turns the line into a string with drawing characters.
     *
     * @return the rendered line
     */
    public String text() {
        StringBuilder result = new StringBuilder();
        long position = 0;
        for (Hole<T> hole : holes) {
            for (long index = position; Usize.lt(index, hole.position()); index++) {
                result.append(segments.get(Usize.toIndex(index)).character());
            }
            position = hole.position();
            result.append(hole.element().asString());
            position += hole.element().width();
        }
        if (Usize.lt(position, segments.size())) {
            for (long index = position; Usize.lt(index, segments.size()); index++) {
                result.append(segments.get(Usize.toIndex(index)).character());
            }
        }
        return result.toString();
    }

    /**
     * Extends the line to the given length.
     *
     * @param length the length to extend to
     */
    void extendTo(long length) {
        while (Usize.lt(segments.size(), length)) {
            segments.add(Seg.HORIZ);
        }
    }

    /**
     * Converts the border into a line of tagged text.
     *
     * @return the tagged line
     */
    public TaggedLine<T> intoTaggedLine() {
        long position = 0;
        TaggedLine<T> result = new TaggedLine<>();
        for (Hole<T> hole : holes) {
            if (Usize.gt(hole.position(), position)) {
                StringBuilder text = new StringBuilder();
                for (long index = position; Usize.lt(index, hole.position()); index++) {
                    text.append(segments.get(Usize.toIndex(index)).character());
                }
                result.push(new TaggedLineElement.Str<>(new TaggedString<>(text.toString(), tag)));
                position = hole.position();
            }
            position += hole.element().width();
            result.push(hole.element());
        }
        if (Usize.lt(position, segments.size())) {
            StringBuilder text = new StringBuilder();
            for (long index = position; Usize.lt(index, segments.size()); index++) {
                text.append(segments.get(Usize.toIndex(index)).character());
            }
            result.push(new TaggedLineElement.Str<>(new TaggedString<>(text.toString(), tag)));
        }
        return result;
    }
}
