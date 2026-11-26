// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

/**
 * A line of output: either some rendered text or a table border.
 *
 * @param <T> the type of the metadata
 */
public sealed interface RenderLine<T> {

    /**
     * Some rendered text.
     *
     * @param <T> the type of the metadata
     * @param line the text
     */
    record Text<T>(TaggedLine<T> line) implements RenderLine<T> {
    }

    /**
     * A table border line.
     *
     * @param <T> the type of the metadata
     * @param border the border
     */
    record Line<T>(BorderHoriz<T> border) implements RenderLine<T> {
    }

    /**
     * Returns the line as a string.
     *
     * @return the text of the line
     */
    default String text() {
        if (this instanceof Text<T> text) {
            return text.line().text();
        }
        return ((Line<T>) this).border().text();
    }

    /**
     * Converts into a tagged line, squashing a border into one if necessary.
     *
     * @return the tagged line
     */
    default TaggedLine<T> intoTaggedLine() {
        if (this instanceof Text<T> text) {
            return text.line();
        }
        return ((Line<T>) this).border().intoTaggedLine();
    }

    /**
     * Returns whether this line has any text content; borders do not count as text.
     *
     * @return true if the line has content
     */
    default boolean hasContent() {
        if (this instanceof Text<T> text) {
            return !text.line().isEmpty();
        }
        return ((Line<T>) this).border().holesEmpty();
    }
}
