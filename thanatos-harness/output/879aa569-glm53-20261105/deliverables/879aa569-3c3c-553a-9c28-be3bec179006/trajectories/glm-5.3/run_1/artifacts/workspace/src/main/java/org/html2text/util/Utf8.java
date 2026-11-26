package org.html2text.util;

import java.nio.charset.StandardCharsets;

/**
 * Decoding of UTF-8, as Rust's {@code String::from_utf8_lossy} and the WHATWG
 * decoder do it: each maximal ill-formed part of the input becomes one
 * U+FFFD.
 */
public final class Utf8 {
    private Utf8() {
    }

    /**
     * Decode the bytes as UTF-8, replacing each maximal ill-formed sequence
     * with U+FFFD.
     */
    public static String decodeLossy(byte[] bytes) {
        int n = bytes.length;
        // Fast path: pure ASCII.
        int ascii = 0;
        while (ascii < n && bytes[ascii] >= 0) {
            ascii++;
        }
        if (ascii == n) {
            return new String(bytes, StandardCharsets.US_ASCII);
        }
        StringBuilder sb = new StringBuilder(n + 16);
        sb.append(new String(bytes, 0, ascii, StandardCharsets.US_ASCII));
        int i = ascii;
        while (i < n) {
            byte b = bytes[i];
            if (b >= 0) {
                sb.append((char) b);
                i++;
                continue;
            }
            int b1 = b & 0xFF;
            int cp;
            int need;
            int lower;
            int upper;
            if (b1 < 0x80) {
                cp = -1;
                need = 0;
                lower = 0;
                upper = 0;
            } else if (b1 < 0xC2) {
                // Continuation byte out of place, or an overlong sequence.
                sb.append('\uFFFD');
                i++;
                continue;
            } else if (b1 < 0xE0) {
                cp = b1 & 0x1F;
                need = 1;
                lower = 0x80;
                upper = 0xBF;
            } else if (b1 < 0xF0) {
                cp = b1 & 0x0F;
                if (b1 == 0xE0) {
                    need = 2;
                    lower = 0xA0;
                    upper = 0xBF;
                } else if (b1 == 0xED) {
                    need = 2;
                    lower = 0x80;
                    upper = 0x9F;
                } else {
                    need = 2;
                    lower = 0x80;
                    upper = 0xBF;
                }
            } else if (b1 < 0xF5) {
                cp = b1 & 0x07;
                if (b1 == 0xF0) {
                    need = 3;
                    lower = 0x90;
                    upper = 0xBF;
                } else if (b1 == 0xF4) {
                    need = 3;
                    lower = 0x80;
                    upper = 0x8F;
                } else {
                    need = 3;
                    lower = 0x80;
                    upper = 0xBF;
                }
            } else {
                sb.append('\uFFFD');
                i++;
                continue;
            }
            i++;
            int seen = 0;
            int nextLower = 0x80;
            int nextUpper = 0xBF;
            while (seen < need) {
                if (i >= n) {
                    // Truncated at the end of the input.
                    sb.append('\uFFFD');
                    seen = -1;
                    break;
                }
                int c = bytes[i] & 0xFF;
                int lo = seen == 0 ? lower : nextLower;
                int hi = seen == 0 ? upper : nextUpper;
                if (c < lo || c > hi) {
                    break;
                }
                cp = (cp << 6) | (c & 0x3F);
                i++;
                seen++;
            }
            if (seen == need) {
                sb.appendCodePoint(cp);
            } else if (seen >= 0) {
                // A valid prefix followed by an invalid byte: the maximal
                // ill-formed part is what we consumed.
                sb.append('\uFFFD');
            }
        }
        return sb.toString();
    }
}
