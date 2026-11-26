// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import org.html2text.css.PseudoContent;

/**
 * The computed style of a node: the CSS properties the library supports,
 * each with its cascade information, plus the styles for the
 * {@code ::before} and {@code ::after} pseudo-elements.
 */
public final class ComputedStyle implements Cloneable {
    /** The computed foreground colour, if any. */
    public WithSpec<Colour> colour = new WithSpec<>();
    /** The computed background colour, if any. */
    public WithSpec<Colour> bgColour = new WithSpec<>();
    /** If set to true, {@code display: none} applies. */
    public WithSpec<Boolean> display = new WithSpec<>();
    /** The CSS white-space property. */
    public WithSpec<WhiteSpace> whiteSpace = new WithSpec<>();
    /** The CSS content property. */
    public WithSpec<PseudoContent> content = new WithSpec<>();
    /** The style for the {@code ::before} pseudo-element, if any rule applies. */
    public ComputedStyle contentBefore;
    /** The style for the {@code ::after} pseudo-element, if any rule applies. */
    public ComputedStyle contentAfter;
    /** A non-CSS flag indicating that we are inside a {@code <pre>}. */
    public boolean internalPre;

    /** An empty style, as the original's Default derive produces. */
    public ComputedStyle() {
    }

    private ComputedStyle(ComputedStyle other) {
        colour = other.colour.copy();
        bgColour = other.bgColour.copy();
        display = other.display.copy();
        whiteSpace = other.whiteSpace.copy();
        content = other.content.copy();
        contentBefore = other.contentBefore == null ? null : other.contentBefore.clone();
        contentAfter = other.contentAfter == null ? null : other.contentAfter.clone();
        internalPre = other.internalPre;
    }

    @Override
    public ComputedStyle clone() {
        return new ComputedStyle(this);
    }

    /** The style data inherited by children (which, as in the original, is a copy). */
    public ComputedStyle inherit() {
        return clone();
    }
}
