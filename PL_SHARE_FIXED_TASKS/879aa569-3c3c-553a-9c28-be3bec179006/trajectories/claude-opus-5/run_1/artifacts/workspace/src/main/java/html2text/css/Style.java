// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.css;

import html2text.Colour;
import html2text.WhiteSpace;

/** One style property which the library supports. */
public sealed interface Style {

    /**
     * The foreground colour.
     *
     * @param colour the colour
     */
    record Fg(Colour colour) implements Style {
        @Override
        public String toString() {
            return "color: " + colour;
        }
    }

    /**
     * The background colour.
     *
     * @param colour the colour
     */
    record Bg(Colour colour) implements Style {
        @Override
        public String toString() {
            return "background-color: " + colour;
        }
    }

    /**
     * The display property.
     *
     * @param display the value
     */
    record Disp(Display display) implements Style {
        @Override
        public String toString() {
            return "display: none";
        }
    }

    /**
     * The white-space property.
     *
     * @param whiteSpace the value
     */
    record Ws(WhiteSpace whiteSpace) implements Style {
        @Override
        public String toString() {
            return "white-space: " + whiteSpace.cssValue();
        }
    }

    /**
     * The content property of a pseudo element.
     *
     * @param content the content
     */
    record Content(PseudoContent content) implements Style {
        @Override
        public String toString() {
            return "content: \"" + content.text() + "\"";
        }
    }
}
