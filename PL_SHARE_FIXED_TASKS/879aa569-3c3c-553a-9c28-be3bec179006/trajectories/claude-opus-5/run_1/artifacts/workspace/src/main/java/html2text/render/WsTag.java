// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.List;

import html2text.WhiteSpace;

/**
 * A tag extended with the white-space mode the text was added in, used while a block of text is
 * being wrapped.
 *
 * @param tag the annotations of the text
 * @param whiteSpace the white-space mode
 */
public record WsTag(List<Annotation> tag, WhiteSpace whiteSpace) {
}
