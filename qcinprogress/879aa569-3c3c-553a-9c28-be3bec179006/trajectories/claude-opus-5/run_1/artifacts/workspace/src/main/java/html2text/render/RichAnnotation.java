// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import html2text.Colour;

/** An annotation for "rich" text: what a span of text is, as far as the renderer knows. */
public sealed interface RichAnnotation extends Annotation {

    /** Normal text. */
    record Default() implements RichAnnotation {
        /** The single value. */
        public static final Default INSTANCE = new Default();
    }

    /**
     * A link with its target.
     *
     * @param url the target of the link
     */
    record Link(String url) implements RichAnnotation {
    }

    /**
     * An image; the annotation is attached to the title text.
     *
     * @param src the source of the image
     */
    record Image(String src) implements RichAnnotation {
    }

    /** Emphasised text, which might be rendered in bold or another colour. */
    record Emphasis() implements RichAnnotation {
        /** The single value. */
        public static final Emphasis INSTANCE = new Emphasis();
    }

    /** Strong text, which might be rendered in bold or another colour. */
    record Strong() implements RichAnnotation {
        /** The single value. */
        public static final Strong INSTANCE = new Strong();
    }

    /** Struck out text. */
    record Strikeout() implements RichAnnotation {
        /** The single value. */
        public static final Strikeout INSTANCE = new Strikeout();
    }

    /** Code. */
    record Code() implements RichAnnotation {
        /** The single value. */
        public static final Code INSTANCE = new Code();
    }

    /**
     * Preformatted text.
     *
     * @param continuation true for a continuation line of an overly long line
     */
    record Preformat(boolean continuation) implements RichAnnotation {
    }

    /**
     * A foreground colour.
     *
     * @param colour the colour
     */
    record Fg(Colour colour) implements RichAnnotation {
    }

    /**
     * A background colour.
     *
     * @param colour the colour
     */
    record Bg(Colour colour) implements RichAnnotation {
    }
}
