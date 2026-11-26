// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import java.util.List;

/**
 * A selector with the styles it sets.
 *
 * @param selector the selector
 * @param styles the styles
 */
public record Ruleset(Selector selector, List<StyleDecl> styles) {

    @Override
    public String toString() {
        StringBuilder result = new StringBuilder();
        result.append("  ").append(selector).append(" {\n");
        for (StyleDecl style : styles) {
            result.append("    ").append(style).append('\n');
        }
        result.append("  }\n");
        return result.toString();
    }
}
