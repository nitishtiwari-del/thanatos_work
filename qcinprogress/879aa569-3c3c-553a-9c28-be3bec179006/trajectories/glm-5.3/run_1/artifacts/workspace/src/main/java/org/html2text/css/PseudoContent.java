// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

/** The value of a CSS {@code content} property. */
public final class PseudoContent {
    /** The content text. */
    public final String text;

    /** Content with the given text. */
    public PseudoContent(String text) {
        this.text = text;
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof PseudoContent)) {
            return false;
        }
        return text.equals(((PseudoContent) other).text);
    }

    @Override
    public int hashCode() {
        return text.hashCode();
    }
}
