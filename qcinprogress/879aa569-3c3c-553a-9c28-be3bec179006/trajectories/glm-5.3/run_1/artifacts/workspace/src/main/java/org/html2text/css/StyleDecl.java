// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

import org.html2text.Colour;
import org.html2text.WhiteSpace;

/** A single CSS style declaration. */
public final class StyleDecl {
    /** The kinds of style the library supports. */
    public enum Style {
        /** A foreground colour. */
        COLOUR,
        /** A background colour. */
        BG_COLOUR,
        /** display: none. */
        DISPLAY_NONE,
        /** A white-space value. */
        WHITE_SPACE,
        /** A content value. */
        CONTENT
    }

    /** Which style this is. */
    public final Style style;
    /** The colour, for COLOUR and BG_COLOUR. */
    public final Colour colour;
    /** The white-space value, for WHITE_SPACE. */
    public final WhiteSpace whiteSpace;
    /** The content value, for CONTENT. */
    public final PseudoContent content;
    /** Whether the declaration is marked !important. */
    public final Importance importance;

    private StyleDecl(Style style, Colour colour, WhiteSpace whiteSpace, PseudoContent content,
            Importance importance) {
        this.style = style;
        this.colour = colour;
        this.whiteSpace = whiteSpace;
        this.content = content;
        this.importance = importance;
    }

    /** A colour declaration. */
    public static StyleDecl colour(Colour colour, Importance importance) {
        return new StyleDecl(Style.COLOUR, colour, null, null, importance);
    }

    /** A background colour declaration. */
    public static StyleDecl bgColour(Colour colour, Importance importance) {
        return new StyleDecl(Style.BG_COLOUR, colour, null, null, importance);
    }

    /** A display: none declaration. */
    public static StyleDecl displayNone(Importance importance) {
        return new StyleDecl(Style.DISPLAY_NONE, null, null, null, importance);
    }

    /** A white-space declaration. */
    public static StyleDecl whiteSpace(WhiteSpace ws, Importance importance) {
        return new StyleDecl(Style.WHITE_SPACE, null, ws, null, importance);
    }

    /** A content declaration. */
    public static StyleDecl content(PseudoContent content, Importance importance) {
        return new StyleDecl(Style.CONTENT, null, null, content, importance);
    }

    /** The Display text, as the original's. */
    public String display() {
        StringBuilder sb = new StringBuilder();
        switch (style) {
            case COLOUR:
                sb.append("color: ").append(colour);
                break;
            case BG_COLOUR:
                sb.append("background-color: ").append(colour);
                break;
            case DISPLAY_NONE:
                sb.append("display: none");
                break;
            case WHITE_SPACE:
                sb.append("white-space: ").append(whiteSpace.cssText());
                break;
            case CONTENT:
                sb.append("content: \"").append(content.text).append('"');
                break;
            default:
                break;
        }
        if (importance == Importance.IMPORTANT) {
            sb.append(" !important");
        }
        return sb.toString();
    }

    @Override
    public String toString() {
        return display();
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof StyleDecl)) {
            return false;
        }
        StyleDecl o = (StyleDecl) other;
        if (style != o.style || importance != o.importance) {
            return false;
        }
        switch (style) {
            case COLOUR:
            case BG_COLOUR:
                return colour.equals(o.colour);
            case WHITE_SPACE:
                return whiteSpace == o.whiteSpace;
            case CONTENT:
                return content.equals(o.content);
            default:
                return true;
        }
    }

    @Override
    public int hashCode() {
        int result = style.hashCode();
        result = 31 * result + importance.hashCode();
        if (colour != null) {
            result = 31 * result + colour.hashCode();
        }
        return result;
    }
}
