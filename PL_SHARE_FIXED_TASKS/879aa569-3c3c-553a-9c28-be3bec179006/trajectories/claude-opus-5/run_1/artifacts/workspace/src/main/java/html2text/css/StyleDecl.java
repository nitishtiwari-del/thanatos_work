// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/**
 * A style property with its importance.
 *
 * @param style the property and its value
 * @param importance whether the declaration is important
 */
public record StyleDecl(Style style, Importance importance) {

    @Override
    public String toString() {
        return style + (importance == Importance.IMPORTANT ? " !important" : "");
    }
}
