// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/** The pseudo elements which can carry generated content. */
public enum PseudoElement {
    /** {@code ::before} */
    BEFORE("::before"),
    /** {@code ::after} */
    AFTER("::after");

    private final String text;

    PseudoElement(String text) {
        this.text = text;
    }

    @Override
    public String toString() {
        return text;
    }
}
