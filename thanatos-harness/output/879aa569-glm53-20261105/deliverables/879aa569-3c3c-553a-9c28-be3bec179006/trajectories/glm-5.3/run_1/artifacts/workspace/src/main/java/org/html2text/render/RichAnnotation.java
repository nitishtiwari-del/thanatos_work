package org.html2text.render;

import org.html2text.Colour;

/**
 * An annotation for "rich" text: a span of text is associated with a set of
 * these, outermost first.
 */
public sealed interface RichAnnotation {
    /** Normal text. */
    record Default() implements RichAnnotation {
    }

    /** A link with its target. */
    record Link(String url) implements RichAnnotation {
    }

    /** An image with its source, attached to the title text. */
    record Image(String src) implements RichAnnotation {
    }

    /** Emphasised text, which might be rendered in bold or another colour. */
    record Emphasis() implements RichAnnotation {
    }

    /** Strong text, which might be rendered in bold or another colour. */
    record Strong() implements RichAnnotation {
    }

    /** Struck out text. */
    record Strikeout() implements RichAnnotation {
    }

    /** Code. */
    record Code() implements RichAnnotation {
    }

    /** Preformatted text; true for a continuation line of an over-long line. */
    record Preformat(boolean continuation) implements RichAnnotation {
    }

    /** Colour information. */
    record Colour(org.html2text.Colour colour) implements RichAnnotation {
    }

    /** Background colour information. */
    record BgColour(org.html2text.Colour colour) implements RichAnnotation {
    }
}
