// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.Locale;

/** An RGB colour value. */
public final class Colour {
    /** Red value. */
    public final int r;
    /** Green value. */
    public final int g;
    /** Blue value. */
    public final int b;

    /** A colour from its components. */
    public Colour(int r, int g, int b) {
        this.r = r;
        this.g = g;
        this.b = b;
    }

    /** The CSS style text, as the Display impl of the original. */
    public String cssText() {
        return String.format(Locale.ROOT, "#%02x%02x%02x", r, g, b);
    }

    @Override
    public String toString() {
        return cssText();
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof Colour)) {
            return false;
        }
        Colour o = (Colour) other;
        return r == o.r && g == o.g && b == o.b;
    }

    @Override
    public int hashCode() {
        return (r << 16) | (g << 8) | b;
    }
}
