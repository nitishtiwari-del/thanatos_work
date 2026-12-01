// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.Objects;

import org.html2text.Colour;

/** An annotation for "rich" text; text is associated with a list of these. */
public final class RichAnnotation {
    /** Normal text. */
    public static final RichAnnotation DEFAULT = new RichAnnotation(Kind.DEFAULT, null);

    /** An emphasised region. */
    public static final RichAnnotation EMPHASIS = new RichAnnotation(Kind.EMPHASIS, null);

    /** A strong region. */
    public static final RichAnnotation STRONG = new RichAnnotation(Kind.STRONG, null);

    /** A struck-out region. */
    public static final RichAnnotation STRIKEOUT = new RichAnnotation(Kind.STRIKEOUT, null);

    /** A code region. */
    public static final RichAnnotation CODE = new RichAnnotation(Kind.CODE, null);

    private enum Kind {
        DEFAULT, LINK, IMAGE, EMPHASIS, STRONG, STRIKEOUT, CODE, PREFORMAT, COLOUR, BG_COLOUR
    }

    /** A link with its target. */
    public static RichAnnotation link(String url) {
        return new RichAnnotation(Kind.LINK, url);
    }

    /** An image with its src; attached to the title text. */
    public static RichAnnotation image(String src) {
        return new RichAnnotation(Kind.IMAGE, src);
    }

    /** Preformatted; true for a continuation line of an overly-long line. */
    public static RichAnnotation preformat(boolean cont) {
        return new RichAnnotation(Kind.PREFORMAT, Boolean.valueOf(cont));
    }

    /** Colour information. */
    public static RichAnnotation colour(Colour colour) {
        return new RichAnnotation(Kind.COLOUR, colour);
    }

    /** Background colour information. */
    public static RichAnnotation bgColour(Colour colour) {
        return new RichAnnotation(Kind.BG_COLOUR, colour);
    }

    private final Kind kind;
    private final Object value;

    private RichAnnotation(Kind kind, Object value) {
        this.kind = kind;
        this.value = value;
    }

    /** Whether this is the default (plain) annotation. */
    public boolean isDefault() {
        return kind == Kind.DEFAULT;
    }

    /** Whether this is a link annotation. */
    public boolean isLink() {
        return kind == Kind.LINK;
    }

    /** Whether this is an image annotation. */
    public boolean isImage() {
        return kind == Kind.IMAGE;
    }

    /** Whether this is an emphasis annotation. */
    public boolean isEmphasis() {
        return kind == Kind.EMPHASIS;
    }

    /** Whether this is a strong annotation. */
    public boolean isStrong() {
        return kind == Kind.STRONG;
    }

    /** Whether this is a strikeout annotation. */
    public boolean isStrikeout() {
        return kind == Kind.STRIKEOUT;
    }

    /** Whether this is a code annotation. */
    public boolean isCode() {
        return kind == Kind.CODE;
    }

    /** Whether this is a background colour annotation. */
    public boolean isBgColour() {
        return kind == Kind.BG_COLOUR;
    }

    /** The link target, if this is a link. */
    public String link() {
        return kind == Kind.LINK ? (String) value : null;
    }

    /** The image src, if this is an image. */
    public String image() {
        return kind == Kind.IMAGE ? (String) value : null;
    }

    /** Whether this is a preformat continuation, if this is a preformat. */
    public boolean preformatContinuation() {
        return kind == Kind.PREFORMAT && (Boolean) value;
    }

    /** The colour, if this is a colour annotation. */
    public Colour colour() {
        return kind == Kind.COLOUR ? (Colour) value : null;
    }

    /** The background colour, if this is a background colour annotation. */
    public Colour bgColour() {
        return kind == Kind.BG_COLOUR ? (Colour) value : null;
    }

    /** Whether this is a preformat annotation. */
    public boolean isPreformat() {
        return kind == Kind.PREFORMAT;
    }

    /** Whether two annotations are the same. */
    @Override
    public boolean equals(Object other) {
        if (!(other instanceof RichAnnotation)) {
            return false;
        }
        RichAnnotation o = (RichAnnotation) other;
        return kind == o.kind && Objects.equals(value, o.value);
    }

    /** A hash code for the annotation. */
    @Override
    public int hashCode() {
        return kind.hashCode() * 31 + Objects.hashCode(value);
    }
}
