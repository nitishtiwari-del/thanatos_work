package org.html2text.render;

/**
 * A line of the rendered output: either text or a table border.
 *
 * @param <T> the tag type
 */
public sealed interface RenderLine<T> {
    /** Some rendered text. */
    record Text<T>(TaggedLine<T> line) implements RenderLine<T> {
        @Override
        public String toPlainText() {
            return line.toPlainText();
        }

        @Override
        public boolean hasContent() {
            return !line.isEmpty();
        }

        @Override
        public TaggedLine<T> intoTaggedLine() {
            return line;
        }
    }

    /** A table border line. */
    record Line<T>(BorderHoriz<T> border) implements RenderLine<T> {
        @Override
        public String toPlainText() {
            return border.toPlainText();
        }

        @Override
        public boolean hasContent() {
            return border.hasNoHoles();
        }

        @Override
        public TaggedLine<T> intoTaggedLine() {
            return border.intoTaggedLine();
        }
    }

    /** Turn the rendered line into a string. */
    String toPlainText();

    /** Whether this line has any text content; borders do not count. */
    boolean hasContent();

    /** Convert into a tagged line, squashing the border if needed. */
    TaggedLine<T> intoTaggedLine();
}
