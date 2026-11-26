package org.html2text.render;

/**
 * An element of a line of tagged text: either a tagged string or a marker
 * appearing between the characters of the text.
 *
 * @param <T> the tag type
 */
public sealed interface TaggedLineElement<T> {
    /** A string with tag information attached. */
    record Str<T>(TaggedString<T> tagged) implements TaggedLineElement<T> {
        @Override
        public String asStr() {
            return tagged.s();
        }

        @Override
        public int width() {
            return tagged.width();
        }
    }

    /** A zero-width marker indicating the start of a named HTML fragment. */
    record FragmentStart<T>(String name) implements TaggedLineElement<T> {
        @Override
        public String asStr() {
            return "";
        }

        @Override
        public int width() {
            return 0;
        }
    }

    /** The text content of this element, empty for a fragment start. */
    String asStr();

    /** The text width of this element. */
    int width();

    /** Whether this element has text content; a fragment start does not. */
    default boolean hasContent() {
        return this instanceof Str<T>;
    }

    /** Convert to an element with a different tag type. */
    default <U> TaggedLineElement<U> mapTag(java.util.function.Function<T, U> f) {
        if (this instanceof Str<T> str) {
            return new Str<>(str.tagged().mapTag(f));
        }
        return new FragmentStart<>(((FragmentStart<T>) this).name());
    }
}
