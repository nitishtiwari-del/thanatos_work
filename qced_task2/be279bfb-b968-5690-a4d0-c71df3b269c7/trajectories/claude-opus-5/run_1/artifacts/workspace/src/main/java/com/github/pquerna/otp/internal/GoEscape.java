/*
 *  Copyright 2014 Paul Querna
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package com.github.pquerna.otp.internal;

/**
 * Percent escaping and unescaping of URL parts, as Go's {@code net/url} package does it.
 *
 * <p>Which bytes have to be escaped depends on the part of the URL they appear in, so every
 * operation takes the {@link Mode} of that part.
 */
final class GoEscape {

    private static final char[] UPPER_HEX = "0123456789ABCDEF".toCharArray();

    private GoEscape() {
    }

    /** The part of a URL a byte appears in, as Go's {@code encoding} constants name them. */
    enum Mode {
        PATH,
        PATH_SEGMENT,
        HOST,
        ZONE,
        USER_PASSWORD,
        QUERY_COMPONENT,
        FRAGMENT
    }

    /** Reports whether a byte has to be escaped in the given part of a URL. */
    static boolean shouldEscape(int c, Mode mode) {
        if ('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9') {
            return false;
        }

        if (mode == Mode.HOST || mode == Mode.ZONE) {
            switch (c) {
                case '!':
                case '$':
                case '&':
                case '\'':
                case '(':
                case ')':
                case '*':
                case '+':
                case ',':
                case ';':
                case '=':
                case ':':
                case '[':
                case ']':
                case '<':
                case '>':
                case '"':
                    return false;
                default:
                    break;
            }
        }

        switch (c) {
            case '-':
            case '_':
            case '.':
            case '~':
                return false;
            case '$':
            case '&':
            case '+':
            case ',':
            case '/':
            case ':':
            case ';':
            case '=':
            case '?':
            case '@':
                switch (mode) {
                    case PATH:
                        return c == '?';
                    case PATH_SEGMENT:
                        return c == '/' || c == ';' || c == ',' || c == '?';
                    case USER_PASSWORD:
                        return c == '@' || c == '/' || c == '?' || c == ':';
                    case QUERY_COMPONENT:
                        return true;
                    case FRAGMENT:
                        return false;
                    default:
                        break;
                }
                break;
            default:
                break;
        }

        if (mode == Mode.FRAGMENT) {
            switch (c) {
                case '!':
                case '(':
                case ')':
                case '*':
                    return false;
                default:
                    break;
            }
        }

        return true;
    }

    /**
     * Escapes the bytes that cannot appear unescaped in the given part of a URL, as Go's
     * {@code escape} does. Query components write a space as {@code +}; every other escape is a
     * {@code %} followed by two upper case hex digits.
     *
     * @param byteString the bytes to escape, one character per byte
     * @param mode the part of the URL the bytes appear in
     * @return the escaped text
     */
    static String escape(String byteString, Mode mode) {
        StringBuilder out = new StringBuilder(byteString.length());
        for (int i = 0; i < byteString.length(); i++) {
            char c = byteString.charAt(i);
            if (!shouldEscape(c, mode)) {
                out.append(c);
            } else if (c == ' ' && mode == Mode.QUERY_COMPONENT) {
                out.append('+');
            } else {
                out.append('%').append(UPPER_HEX[(c >> 4) & 0xF]).append(UPPER_HEX[c & 0xF]);
            }
        }
        return out.toString();
    }

    /**
     * Resolves the percent escapes of a URL part, as Go's {@code unescape} does.
     *
     * @param byteString the bytes to unescape, one character per byte
     * @param mode the part of the URL the bytes appear in
     * @return the unescaped bytes
     * @throws GoUrlError where Go reports an invalid escape or an invalid byte in a host
     */
    static String unescape(String byteString, Mode mode) throws GoUrlError {
        int n = 0;
        boolean hasPlus = false;
        int i = 0;
        while (i < byteString.length()) {
            char c = byteString.charAt(i);
            if (c == '%') {
                n++;
                if (i + 2 >= byteString.length()
                        || !isHex(byteString.charAt(i + 1))
                        || !isHex(byteString.charAt(i + 2))) {
                    String bad = byteString.substring(i);
                    if (bad.length() > 3) {
                        bad = bad.substring(0, 3);
                    }
                    throw escapeError(bad);
                }
                if (mode == Mode.HOST && unhex(byteString.charAt(i + 1)) < 8
                        && !byteString.startsWith("%25", i)) {
                    throw escapeError(byteString.substring(i, i + 3));
                }
                if (mode == Mode.ZONE) {
                    int v = unhex(byteString.charAt(i + 1)) << 4 | unhex(byteString.charAt(i + 2));
                    if (!byteString.startsWith("%25", i) && v != ' ' && shouldEscape(v, Mode.HOST)) {
                        throw escapeError(byteString.substring(i, i + 3));
                    }
                }
                i += 3;
            } else if (c == '+') {
                hasPlus = mode == Mode.QUERY_COMPONENT;
                i++;
            } else {
                if ((mode == Mode.HOST || mode == Mode.ZONE) && c < 0x80 && shouldEscape(c, mode)) {
                    throw new GoUrlError("invalid character "
                            + GoStrconv.quoteBytes(byteString.substring(i, i + 1))
                            + " in host name");
                }
                i++;
            }
        }

        if (n == 0 && !hasPlus) {
            return byteString;
        }

        StringBuilder out = new StringBuilder(byteString.length() - 2 * n);
        for (int k = 0; k < byteString.length(); k++) {
            char c = byteString.charAt(k);
            if (c == '%') {
                out.append((char) (unhex(byteString.charAt(k + 1)) << 4
                        | unhex(byteString.charAt(k + 2))));
                k += 2;
            } else if (c == '+' && mode == Mode.QUERY_COMPONENT) {
                out.append(' ');
            } else {
                out.append(c);
            }
        }
        return out.toString();
    }

    /**
     * Reports whether text is a valid encoding of the given part of a URL, as Go's
     * {@code validEncoded} does.
     */
    static boolean validEncoded(String byteString, Mode mode) {
        for (int i = 0; i < byteString.length(); i++) {
            char c = byteString.charAt(i);
            switch (c) {
                case '!':
                case '$':
                case '&':
                case '\'':
                case '(':
                case ')':
                case '*':
                case '+':
                case ',':
                case ';':
                case '=':
                case ':':
                case '@':
                case '[':
                case ']':
                case '%':
                    break;
                default:
                    if (shouldEscape(c, mode)) {
                        return false;
                    }
                    break;
            }
        }
        return true;
    }

    private static GoUrlError escapeError(String badEscape) {
        return new GoUrlError("invalid URL escape " + GoStrconv.quoteBytes(badEscape));
    }

    private static boolean isHex(char c) {
        return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F';
    }

    private static int unhex(char c) {
        if ('0' <= c && c <= '9') {
            return c - '0';
        }
        if ('a' <= c && c <= 'f') {
            return c - 'a' + 10;
        }
        if ('A' <= c && c <= 'F') {
            return c - 'A' + 10;
        }
        return 0;
    }
}
