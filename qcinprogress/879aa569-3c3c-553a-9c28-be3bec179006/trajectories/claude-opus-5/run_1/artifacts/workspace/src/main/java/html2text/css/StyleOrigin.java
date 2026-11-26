// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

/** Where a style came from, in increasing order of priority. */
public enum StyleOrigin {
    /** No origin: the value has not been set. */
    NONE,
    /** The user agent stylesheet. */
    AGENT,
    /** The user stylesheet. */
    USER,
    /** The document's own stylesheet. */
    AUTHOR,
}
