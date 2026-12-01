// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.function.Function;

import html2text.UnicodeWidth;

/**
 * A string with some metadata attached.
 *
 * @param <T> the type of the metadata
 */
public final class TaggedString<T> {

    private String text;
    private final T tag;

    /**
     * Creates a tagged string.
     *
     * @param text the text
     * @param tag the metadata
     */
    public TaggedString(String text, T tag) {
        this.text = text;
        this.tag = tag;
    }

    /**
     * Returns the text.
     *
     * @return the text
     */
    public String text() {
        return text;
    }

    /**
     * Replaces the text.
     *
     * @param newText the new text
     */
    void setText(String newText) {
        text = newText;
    }

    /**
     * Returns the metadata.
     *
     * @return the tag
     */
    public T tag() {
        return tag;
    }

    /**
     * Returns the display width of the text in cells.
     *
     * @return the width
     */
    public long width() {
        return UnicodeWidth.strWidth(text);
    }

    /**
     * Converts to a tagged string with a different tag type.
     *
     * @param <U> the new tag type
     * @param function how to convert the tag
     * @return the converted string
     */
    public <U> TaggedString<U> mapTag(Function<T, U> function) {
        return new TaggedString<>(text, function.apply(tag));
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof TaggedString<?> taggedString
                && text.equals(taggedString.text)
                && tag.equals(taggedString.tag);
    }

    @Override
    public int hashCode() {
        return text.hashCode() * 31 + tag.hashCode();
    }

    @Override
    public String toString() {
        return "TaggedString{" + text + ", " + tag + "}";
    }
}
