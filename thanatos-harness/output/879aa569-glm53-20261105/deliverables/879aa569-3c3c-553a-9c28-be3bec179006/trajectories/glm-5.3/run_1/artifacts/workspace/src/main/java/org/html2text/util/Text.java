package org.html2text.util;

/**
 * Character and string helpers which follow the Rust standard library's
 * definitions, which differ from Java's in a few places.
 */
public final class Text {
    private Text() {
    }

    /**
     * Whether the character is whitespace, as Rust's {@code char::is_whitespace}
     * does it: the Unicode {@code White_Space} property.
     */
    public static boolean isWhitespace(char c) {
        switch (c) {
            case '\t':
            case '\n':
            case '\u000B':
            case '\u000C':
            case '\r':
            case ' ':
            case '\u0085':
            case '\u00A0':
            case '\u1680':
                return true;
            default:
                return (c >= '\u2000' && c <= '\u200A') || c == '\u2028' || c == '\u2029'
                        || c == '\u202F' || c == '\u205F' || c == '\u3000';
        }
    }

    /**
     * Whether the code point is whitespace, as Rust's
     * {@code char::is_whitespace} does it.
     */
    public static boolean isWhitespace(int codePoint) {
        if (codePoint >= 0x10000) {
            // Supplementary code points are never White_Space.
            return false;
        }
        return isWhitespace((char) codePoint);
    }

    /**
     * The string with leading and trailing whitespace removed, as Rust's
     * {@code str::trim} does it.
     */
    public static String trim(String s) {
        int start = 0;
        int end = s.length();
        while (start < end && isWhitespace(s.charAt(start))) {
            start++;
        }
        while (end > start && isWhitespace(s.charAt(end - 1))) {
            end--;
        }
        return s.substring(start, end);
    }

    /**
     * The string with leading whitespace removed, as Rust's
     * {@code str::trim_start} does it.
     */
    public static String trimStart(String s) {
        int start = 0;
        while (start < s.length() && isWhitespace(s.charAt(start))) {
            start++;
        }
        return s.substring(start);
    }

    /**
     * The string with trailing whitespace removed, as Rust's
     * {@code str::trim_end} does it.
     */
    public static String trimEnd(String s) {
        int end = s.length();
        while (end > 0 && isWhitespace(s.charAt(end - 1))) {
            end--;
        }
        return s.substring(0, end);
    }

    /**
     * The string with leading and trailing spaces removed, as Rust's
     * {@code str::trim_end_matches(' ')} does it.
     */
    public static String trimEndSpaces(String s) {
        int end = s.length();
        while (end > 0 && s.charAt(end - 1) == ' ') {
            end--;
        }
        return s.substring(0, end);
    }

    /**
     * Split the string around whitespace, as Rust's
     * {@code str::split_whitespace} does it.
     */
    public static String[] splitWhitespace(String s) {
        java.util.List<String> out = new java.util.ArrayList<>();
        int i = 0;
        int n = s.length();
        while (i < n) {
            while (i < n && isWhitespace(s.charAt(i))) {
                i++;
            }
            int start = i;
            while (i < n && !isWhitespace(s.charAt(i))) {
                i++;
            }
            if (i > start) {
                out.add(s.substring(start, i));
            }
        }
        return out.toArray(new String[0]);
    }

    /**
     * Parse an integer as Rust's {@code i32::from_str} does it: an optional
     * sign and decimal digits.
     *
     * @throws RustPanic with the message an unwrap of the error would give
     */
    public static int parseInt32(String s) {
        if (s.isEmpty()) {
            throw new org.html2text.RustPanic(
                    "called `Result::unwrap()` on an `Err` value: ParseIntError { kind: Empty }");
        }
        int i = 0;
        boolean negative = false;
        if (s.charAt(0) == '+' || s.charAt(0) == '-') {
            negative = s.charAt(0) == '-';
            i = 1;
            if (s.length() == 1) {
                throw new org.html2text.RustPanic(
                        "called `Result::unwrap()` on an `Err` value: ParseIntError { kind: Empty }");
            }
        }
        long value = 0;
        boolean overflow = false;
        for (; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                throw new org.html2text.RustPanic(
                        "called `Result::unwrap()` on an `Err` value: "
                                + "ParseIntError { kind: InvalidDigit }");
            }
            if (!overflow) {
                value = value * 10 + (c - '0');
                if (value > 0x80000000L) {
                    overflow = true;
                }
            }
        }
        long limit = negative ? 0x80000000L : 0x7FFFFFFFL;
        if (value > limit) {
            throw new org.html2text.RustPanic(
                    "called `Result::unwrap()` on an `Err` value: "
                            + (negative ? "ParseIntError { kind: NegOverflow }"
                                    : "ParseIntError { kind: PosOverflow }"));
        }
        return (int) (negative ? -value : value);
    }

    /**
     * Parse an integer as Rust's {@code usize::from_str} does it: an optional
     * plus and decimal digits, or null if it is not a number.  Values larger
     * than an {@code int} can hold are clamped, as they are only used as
     * column positions.
     */
    public static Integer parseUsize(String s) {
        if (s.isEmpty()) {
            return null;
        }
        int i = 0;
        if (s.charAt(0) == '+') {
            i = 1;
            if (s.length() == 1) {
                return null;
            }
        }
        long value = 0;
        boolean tooBig = false;
        for (; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            if (!tooBig) {
                value = value * 10 + (c - '0');
                if (value > Integer.MAX_VALUE) {
                    tooBig = true;
                }
            }
        }
        return tooBig ? Integer.MAX_VALUE : (int) value;
    }
}
