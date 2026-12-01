// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/** The comparisons an attribute selector can make. */
public enum AttrOperator {
    /** The attribute is present, as in {@code foo[href]}. */
    PRESENT,
    /** The attribute has a given value, as in {@code foo[href="foo"]}. */
    EQUAL,
}
