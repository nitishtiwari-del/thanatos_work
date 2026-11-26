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
 * The address parser of Go's {@code net/netip} package, which {@code net/url} uses to check the
 * IP literal of a bracketed host.
 *
 * <p>Only the checks and the error texts matter here, not the address itself, so the parser reports
 * no more than whether the address was written in the dotted decimal form of IPv4.
 */
final class NetipAddr {

    private static final int MAX_UINT16 = 0xFFFF;

    private NetipAddr() {
    }

    /**
     * Parses an IP address, as Go's {@code netip.ParseAddr} does.
     *
     * @param in the address, as a byte string
     * @return whether the address is an IPv4 address in dotted decimal form
     * @throws GoUrlError with the text of Go's {@code parseAddrError} when the address is invalid
     */
    static boolean parseAddr(String in) throws GoUrlError {
        for (int i = 0; i < in.length(); i++) {
            char c = in.charAt(i);
            if (c == '.') {
                parseIPv4Fields(in, 0, in.length());
                return true;
            }
            if (c == ':') {
                parseIPv6(in);
                return false;
            }
            if (c == '%') {
                throw error(in, "missing IPv6 address", null);
            }
        }
        throw error(in, "unable to parse IP", null);
    }

    /** Parses the four dotted decimal fields of an IPv4 address in {@code in[off:end]}. */
    private static void parseIPv4Fields(String in, int off, int end) throws GoUrlError {
        int val = 0;
        int pos = 0;
        int digLen = 0;
        String s = in.substring(off, end);
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c >= '0' && c <= '9') {
                if (digLen == 1 && val == 0) {
                    throw error(in, "IPv4 field has octet with leading zero", null);
                }
                val = val * 10 + c - '0';
                digLen++;
                if (val > 255) {
                    throw error(in, "IPv4 field has value >255", null);
                }
            } else if (c == '.') {
                if (i == 0 || i == s.length() - 1 || s.charAt(i - 1) == '.') {
                    throw error(in, "IPv4 field must have at least one digit", s.substring(i));
                }
                if (pos == 3) {
                    throw error(in, "IPv4 address too long", null);
                }
                pos++;
                val = 0;
                digLen = 0;
            } else {
                throw error(in, "unexpected character", s.substring(i));
            }
        }
        if (pos != 3) {
            throw error(in, "IPv4 address too short", null);
        }
    }

    private static void parseIPv6(String in) throws GoUrlError {
        String s = in;

        int percent = s.lastIndexOf('%');
        String zone = "";
        if (percent != -1) {
            zone = s.substring(percent + 1);
            s = s.substring(0, percent);
            if (zone.isEmpty()) {
                throw error(in, "zone must be a non-empty string", null);
            }
        }

        int ellipsis = -1;
        if (s.length() >= 2 && s.charAt(0) == ':' && s.charAt(1) == ':') {
            ellipsis = 0;
            s = s.substring(2);
            if (s.isEmpty()) {
                return;
            }
        }

        int i = 0;
        while (i < 16) {
            int off = 0;
            int acc = 0;
            while (off < s.length()) {
                int digit = hexDigit(s.charAt(off));
                if (digit < 0) {
                    break;
                }
                acc = (acc << 4) + digit;
                off++;
                if (off > 4) {
                    throw error(in, "each group must have 4 or less digits", s);
                }
                if (acc > MAX_UINT16) {
                    throw error(in, "IPv6 field has value >=2^16", s);
                }
            }
            if (off == 0) {
                throw error(in, "each colon-separated field must have at least one digit", s);
            }

            if (off < s.length() && s.charAt(off) == '.') {
                if (ellipsis < 0 && i != 12) {
                    throw error(in, "embedded IPv4 address must replace the final 2 fields of the address", s);
                }
                if (i + 4 > 16) {
                    throw error(in, "too many hex fields to fit an embedded IPv4 at the end of the address", s);
                }
                int end = in.length();
                if (!zone.isEmpty()) {
                    end -= zone.length() + 1;
                }
                parseIPv4Fields(in, end - s.length(), end);
                s = "";
                i += 4;
                break;
            }

            i += 2;

            s = s.substring(off);
            if (s.isEmpty()) {
                break;
            }

            if (s.charAt(0) != ':') {
                throw error(in, "unexpected character, want colon", s);
            } else if (s.length() == 1) {
                throw error(in, "colon must be followed by more characters", s);
            }
            s = s.substring(1);

            if (s.charAt(0) == ':') {
                if (ellipsis >= 0) {
                    throw error(in, "multiple :: in address", s);
                }
                ellipsis = i;
                s = s.substring(1);
                if (s.isEmpty()) {
                    break;
                }
            }
        }

        if (!s.isEmpty()) {
            throw error(in, "trailing garbage after address", s);
        }
        if (i < 16) {
            if (ellipsis < 0) {
                throw error(in, "address string too short", null);
            }
        } else if (ellipsis >= 0) {
            throw error(in, "the :: must expand to at least one field of zeros", null);
        }
    }

    private static int hexDigit(char c) {
        if (c >= '0' && c <= '9') {
            return c - '0';
        }
        if (c >= 'a' && c <= 'f') {
            return c - 'a' + 10;
        }
        if (c >= 'A' && c <= 'F') {
            return c - 'A' + 10;
        }
        return -1;
    }

    private static GoUrlError error(String in, String msg, String at) {
        StringBuilder text = new StringBuilder("ParseAddr(")
                .append(GoStrconv.quoteBytes(in))
                .append("): ")
                .append(msg);
        if (at != null && !at.isEmpty()) {
            text.append(" (at ").append(GoStrconv.quoteBytes(at)).append(')');
        }
        return new GoUrlError(text.toString());
    }
}
