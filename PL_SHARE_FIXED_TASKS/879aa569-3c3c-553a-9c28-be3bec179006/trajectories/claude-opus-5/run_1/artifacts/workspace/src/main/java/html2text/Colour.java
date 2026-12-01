// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/**
 * An RGB colour value.
 *
 * @param r the red value
 * @param g the green value
 * @param b the blue value
 */
public record Colour(int r, int g, int b) {

    /**
     * Returns the colour as {@code #rrggbb}.
     *
     * @return the colour in hexadecimal notation
     */
    @Override
    public String toString() {
        return String.format(java.util.Locale.ROOT, "#%02x%02x%02x", r, g, b);
    }
}
