// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.css;

/** Attribute selector operations. */
public enum AttrOperator {
    /** An attribute presence test, as {@code foo[href]}. */
    PRESENT,
    /** An attribute equality test, as {@code foo[href="foo"]}. */
    EQUAL
}
