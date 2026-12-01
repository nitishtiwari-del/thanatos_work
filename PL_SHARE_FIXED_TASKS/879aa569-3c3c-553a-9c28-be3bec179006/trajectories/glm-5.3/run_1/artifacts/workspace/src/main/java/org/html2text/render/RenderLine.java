// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

/** A rendered line: either text, or a table border line. */
public final class RenderLine<T> {
    /** The text of the line, or null for a border. */
    public final TaggedLine<T> text;
    /** The border line, or null for text. */
    public final BorderHoriz<T> border;

    private RenderLine(TaggedLine<T> text, BorderHoriz<T> border) {
        this.text = text;
        this.border = border;
    }

    /** A line of text. */
    public static <T> RenderLine<T> ofText(TaggedLine<T> text) {
        return new RenderLine<>(text, null);
    }

    /** A table border line. */
    public static <T> RenderLine<T> ofBorder(BorderHoriz<T> border) {
        return new RenderLine<>(null, border);
    }

    /** Whether this line is a border line. */
    public boolean isBorder() {
        return border != null;
    }

    /** Turn the rendered line into a string. */
    public String toString() {
        return text != null ? text.toString() : border.toString();
    }

    /** Convert into a tagged line, squashing a border into one if needed. */
    public TaggedLine<T> intoTaggedLine() {
        return text != null ? text : border.intoTaggedLine();
    }

    /** Whether this line has any text content; borders do not count. */
    public boolean hasContent() {
        if (text != null) {
            return !text.isEmpty();
        }
        return border.hasHoles();
    }
}
