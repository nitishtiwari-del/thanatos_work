// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import html2text.Colour;
import html2text.WhiteSpace;

/** The style computed for one node of the document. */
public final class ComputedStyle {

    private WithSpec<Colour> colour = new WithSpec<>();
    private WithSpec<Colour> bgColour = new WithSpec<>();
    private WithSpec<Display> display = new WithSpec<>();
    private WithSpec<WhiteSpace> whiteSpace = new WithSpec<>();
    private WithSpec<PseudoContent> content = new WithSpec<>();
    private ComputedStyle contentBefore;
    private ComputedStyle contentAfter;
    private boolean internalPre;

    /** Creates an empty style. */
    public ComputedStyle() {
    }

    /**
     * Returns a copy of this style.
     *
     * @return the copy
     */
    public ComputedStyle copy() {
        ComputedStyle result = new ComputedStyle();
        result.colour = colour.copy();
        result.bgColour = bgColour.copy();
        result.display = display.copy();
        result.whiteSpace = whiteSpace.copy();
        result.content = content.copy();
        result.contentBefore = contentBefore == null ? null : contentBefore.copy();
        result.contentAfter = contentAfter == null ? null : contentAfter.copy();
        result.internalPre = internalPre;
        return result;
    }

    /**
     * Returns the style data inherited by children.
     *
     * @return the inherited style
     */
    public ComputedStyle inherit() {
        return copy();
    }

    /**
     * Returns the computed foreground colour.
     *
     * @return the colour property
     */
    public WithSpec<Colour> colour() {
        return colour;
    }

    /**
     * Returns the computed background colour.
     *
     * @return the background colour property
     */
    public WithSpec<Colour> bgColour() {
        return bgColour;
    }

    /**
     * Returns the computed display property.
     *
     * @return the display property
     */
    public WithSpec<Display> display() {
        return display;
    }

    /**
     * Returns the computed white-space property.
     *
     * @return the white-space property
     */
    public WithSpec<WhiteSpace> whiteSpace() {
        return whiteSpace;
    }

    /**
     * Returns the computed content property.
     *
     * @return the content property
     */
    public WithSpec<PseudoContent> content() {
        return content;
    }

    /**
     * Returns the style of the {@code ::before} pseudo element, if there is one.
     *
     * @return the style or null
     */
    public ComputedStyle contentBefore() {
        return contentBefore;
    }

    /**
     * Returns the style of the {@code ::after} pseudo element, if there is one.
     *
     * @return the style or null
     */
    public ComputedStyle contentAfter() {
        return contentAfter;
    }

    /**
     * Returns the style of the {@code ::before} pseudo element, creating it if needed.
     *
     * @return the style
     */
    ComputedStyle contentBeforeOrCreate() {
        if (contentBefore == null) {
            contentBefore = new ComputedStyle();
        }
        return contentBefore;
    }

    /**
     * Returns the style of the {@code ::after} pseudo element, creating it if needed.
     *
     * @return the style
     */
    ComputedStyle contentAfterOrCreate() {
        if (contentAfter == null) {
            contentAfter = new ComputedStyle();
        }
        return contentAfter;
    }

    /**
     * Returns whether this node is inside a {@code <pre>} element.
     *
     * @return true if inside a pre element
     */
    public boolean internalPre() {
        return internalPre;
    }

    /**
     * Records that this node is inside a {@code <pre>} element.
     *
     * @param value whether the node is inside a pre element
     */
    public void setInternalPre(boolean value) {
        internalPre = value;
    }
}
