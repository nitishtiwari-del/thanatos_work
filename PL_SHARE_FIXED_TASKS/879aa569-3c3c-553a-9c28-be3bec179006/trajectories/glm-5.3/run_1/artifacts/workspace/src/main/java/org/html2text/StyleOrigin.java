// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/** Where a style declaration came from; the declaration order is the priority order. */
public enum StyleOrigin {
    /** Not from any stylesheet. */
    NONE,
    /** The user agent's stylesheet. */
    AGENT,
    /** The user's stylesheet. */
    USER,
    /** The document's stylesheet. */
    AUTHOR
}
