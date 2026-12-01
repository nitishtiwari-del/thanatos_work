// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.cli;

import html2text.Colour;

/**
 * The terminal escape sequences the command uses, as the termion crate writes them.
 *
 * <p>Named colours are written as the 256 colour codes and explicit colours as 24 bit codes.
 */
final class Termion {

    /** The control sequence introducer. */
    private static final String CSI = "\u001b[";

    /** Underlined text. */
    static final String UNDERLINE = CSI + "4m";
    /** Bold text. */
    static final String BOLD = CSI + "1m";
    /** Resets all text styles. */
    static final String STYLE_RESET = CSI + "m";
    /** Blue foreground. */
    static final String FG_BLUE = CSI + "38;5;4m";
    /** Light yellow foreground. */
    static final String FG_LIGHT_YELLOW = CSI + "38;5;11m";
    /** Light black (grey) foreground. */
    static final String FG_LIGHT_BLACK = CSI + "38;5;8m";
    /** Resets the foreground colour. */
    static final String FG_RESET = CSI + "39m";
    /** Resets the background colour. */
    static final String BG_RESET = CSI + "49m";

    private Termion() {
    }

    /**
     * Returns the sequence which sets the foreground to a colour.
     *
     * @param colour the colour
     * @return the escape sequence
     */
    static String foreground(Colour colour) {
        return CSI + "38;2;" + colour.r() + ";" + colour.g() + ";" + colour.b() + "m";
    }

    /**
     * Returns the sequence which sets the background to a colour.
     *
     * @param colour the colour
     * @return the escape sequence
     */
    static String background(Colour colour) {
        return CSI + "48;2;" + colour.r() + ";" + colour.g() + ";" + colour.b() + "m";
    }
}
