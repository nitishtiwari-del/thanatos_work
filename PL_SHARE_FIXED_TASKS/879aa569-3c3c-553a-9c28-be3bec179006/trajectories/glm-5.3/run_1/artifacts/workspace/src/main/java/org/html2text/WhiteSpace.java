// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/** The CSS white-space property values used by the renderer. */
public enum WhiteSpace {
    /** Normal whitespace collapsing. */
    NORMAL,
    /** Whitespace preserved, no wrapping. */
    PRE,
    /** Whitespace preserved, with wrapping. */
    PRE_WRAP;

    /** Whether whitespace is preserved rather than collapsed. */
    public boolean preserveWhitespace() {
        return this == PRE || this == PRE_WRAP;
    }

    /** The CSS name of this value. */
    public String cssText() {
        switch (this) {
            case NORMAL:
                return "normal";
            case PRE:
                return "pre";
            case PRE_WRAP:
                return "pre-wrap";
            default:
                return "?";
        }
    }
}
