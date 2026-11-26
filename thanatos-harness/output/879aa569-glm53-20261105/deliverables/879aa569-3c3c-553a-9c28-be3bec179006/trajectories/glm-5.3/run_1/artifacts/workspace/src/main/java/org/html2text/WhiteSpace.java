package org.html2text;

/**
 * The CSS white-space property, or the effective mode for a node.
 */
public enum WhiteSpace {
    /** Text is collapsed and wrapped. */
    NORMAL,
    /** Text is preserved, never wrapped. */
    PRE,
    /** Text is preserved, but wrapped when too long. */
    PRE_WRAP;

    /** Whether whitespace in the text is preserved. */
    public boolean preserveWhitespace() {
        return this != NORMAL;
    }

    /** Whether text is wrapped when it does not fit. */
    public boolean doWrap() {
        return this != PRE;
    }
}
