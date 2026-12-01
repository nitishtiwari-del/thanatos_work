// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/** The CSS {@code white-space} property, as far as the renderer uses it. */
public enum WhiteSpace {
    /** {@code white-space: normal}: whitespace is collapsed and text is wrapped. */
    NORMAL("normal"),
    /** {@code white-space: pre}: whitespace is preserved and text is not wrapped. */
    PRE("pre"),
    /** {@code white-space: pre-wrap}: whitespace is preserved and text is wrapped. */
    PRE_WRAP("pre-wrap");

    private final String cssValue;

    WhiteSpace(String cssValue) {
        this.cssValue = cssValue;
    }

    /**
     * Returns the CSS keyword for this value.
     *
     * @return the keyword
     */
    public String cssValue() {
        return cssValue;
    }

    /**
     * Returns whether whitespace is significant in this mode.
     *
     * @return true if whitespace is preserved
     */
    public boolean preserveWhitespace() {
        return this != NORMAL;
    }

    /**
     * Returns whether text is wrapped in this mode.
     *
     * @return true if text is wrapped
     */
    public boolean doWrap() {
        return this != PRE;
    }
}
