// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

import java.util.List;

/** A selector together with the styles applying to the elements it matches. */
public final class Ruleset {
    /** The selector. */
    public final Selector selector;
    /** The styles. */
    public final List<StyleDecl> styles;

    /** A ruleset from its selector and styles. */
    public Ruleset(Selector selector, List<StyleDecl> styles) {
        this.selector = selector;
        this.styles = styles;
    }

    /** The Display text, as the original's. */
    public String display() {
        StringBuilder sb = new StringBuilder();
        sb.append("  ").append(selector.display()).append(" {\n");
        for (StyleDecl decl : styles) {
            sb.append("    ").append(decl.display()).append('\n');
        }
        sb.append("  }\n");
        return sb.toString();
    }

    @Override
    public String toString() {
        return display();
    }
}
