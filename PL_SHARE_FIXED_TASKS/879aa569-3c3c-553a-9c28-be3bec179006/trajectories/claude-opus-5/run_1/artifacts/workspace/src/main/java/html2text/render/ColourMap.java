// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.List;

/**
 * Turns a span of text and its annotations into the text to output.
 *
 * <p>This is how coloured output is produced: the map is given the annotations of a span and
 * returns the text with whatever terminal escapes indicate those annotations.
 */
@FunctionalInterface
public interface ColourMap {

    /**
     * Returns the text to output for a span.
     *
     * @param annotations the annotations of the span, outermost first
     * @param text the text of the span
     * @return the text to output
     */
    String apply(List<Annotation> annotations, String text);
}
