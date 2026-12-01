// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.function.Function;

/**
 * An element of a line of tagged text: either a tagged string or a marker appearing between
 * document characters.
 *
 * @param <T> the type of the metadata
 */
public sealed interface TaggedLineElement<T> {

    /**
     * A string with tag information attached.
     *
     * @param <T> the type of the metadata
     * @param value the tagged string
     */
    record Str<T>(TaggedString<T> value) implements TaggedLineElement<T> {
    }

    /**
     * A zero width marker indicating the start of a named HTML fragment.
     *
     * @param <T> the type of the metadata
     * @param name the fragment name
     */
    record FragmentStart<T>(String name) implements TaggedLineElement<T> {
    }

    /**
     * Returns whether this element has content; a fragment start is considered empty.
     *
     * @return true if the element has content
     */
    default boolean hasContent() {
        return this instanceof Str;
    }

    /**
     * Returns the text width of this element.
     *
     * @return the width in cells
     */
    default long width() {
        return this instanceof Str<T> str ? str.value().width() : 0;
    }

    /**
     * Returns the text content of this element.
     *
     * @return the text, empty for a fragment start
     */
    default String asString() {
        return this instanceof Str<T> str ? str.value().text() : "";
    }

    /**
     * Converts to an element with a different tag type.
     *
     * @param <U> the new tag type
     * @param function how to convert the tag
     * @return the converted element
     */
    default <U> TaggedLineElement<U> mapTag(Function<T, U> function) {
        if (this instanceof Str<T> str) {
            return new Str<>(str.value().mapTag(function));
        }
        return new FragmentStart<>(((FragmentStart<T>) this).name());
    }
}
