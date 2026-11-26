package org.html2text;

import java.util.Locale;

/**
 * A colour, as the library gives it to decorators and annotations.
 */
public record Colour(int r, int g, int b) {
    @Override
    public String toString() {
        return String.format(Locale.ROOT, "#%02x%02x%02x", r, g, b);
    }
}
