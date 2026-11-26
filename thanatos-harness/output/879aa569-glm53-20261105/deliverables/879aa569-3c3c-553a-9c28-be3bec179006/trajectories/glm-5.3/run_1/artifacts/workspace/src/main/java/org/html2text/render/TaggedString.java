package org.html2text.render;

import org.html2text.util.UnicodeWidth;

/**
 * A string with a tag attached: the annotations of a span of text.
 *
 * @param <T> the tag type
 */
public record TaggedString<T>(String s, T tag) {
    /** The string's display width in columns. */
    public int width() {
        return UnicodeWidth.strWidth(s);
    }

    /** Convert to a tagged string with a different tag type. */
    public <U> TaggedString<U> mapTag(java.util.function.Function<T, U> f) {
        return new TaggedString<>(s, f.apply(tag));
    }
}
