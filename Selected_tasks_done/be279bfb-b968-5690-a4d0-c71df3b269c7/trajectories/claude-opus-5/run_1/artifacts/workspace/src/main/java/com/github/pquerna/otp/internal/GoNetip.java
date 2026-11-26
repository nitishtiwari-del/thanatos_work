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
 *
 */

package com.github.pquerna.otp.internal;

/**
 * Go's {@code net/netip.ParseAddr}, which {@code net/url} uses to check the IP literal of a
 * bracketed host.
 */
public final class GoNetip {

    private GoNetip() {
    }

    /** The outcome of parsing an address: either a family or the message Go reports. */
    public static final class Addr {

        private final boolean ipv6;
        private final String error;

        private Addr(boolean ipv6, String error) {
            this.ipv6 = ipv6;
            this.error = error;
        }

        /**
         * Reports whether the address was parsed.
         *
         * @return whether the address is a valid one
         */
        public boolean ok() {
            return error == null;
        }

        /**
         * Reports whether the address is an IPv6 address, as {@code Addr.Is6} does.
         *
         * @return whether the address is an IPv6 address
         */
        public boolean is6() {
            return ipv6;
        }

        /**
         * Returns the text of the {@code ParseAddr} error, or null if there is none.
         *
         * @return the error text, as a byte string
         */
        public String error() {
            return error;
        }
    }

    /**
     * Parses an IP address, as {@code netip.ParseAddr} does.
     *
     * @param goString the address to parse, as a byte string
     * @return the address, or the error of parsing it
     */
    public static Addr parseAddr(String goString) {
        for (int i = 0; i < goString.length(); i++) {
            char c = goString.charAt(i);
            if (c == '.') {
                return parseIPv4(goString);
            }
            if (c == ':') {
                return parseIPv6(goString);
            }
            if (c == '%') {
                // Assume that this was trying to be an IPv6 address with a zone specifier, but
                // the address is missing.
                return error(goString, "missing IPv6 address", null);
            }
        }
        return error(goString, "unable to parse IP", null);
    }

    private static Addr error(String in, String message, String at) {
        return new Addr(false, errorText(in, message, at));
    }

    /** Returns the message of a {@code netip.parseAddrError}. */
    private static String errorText(String in, String message, String at) {
        String text = "ParseAddr(" + GoQuote.quote(in) + "): " + message;
        if (at != null) {
            text += " (at " + GoQuote.quote(at) + ")";
        }
        return text;
    }

    private static Addr parseIPv4(String s) {
        String failure = parseIPv4Fields(s, 0, s.length());
        if (failure != null) {
            return new Addr(false, failure);
        }
        return new Addr(false, null);
    }

    /**
     * Parses the four fields of an IPv4 address out of {@code in[off:end]}.
     *
     * @return the text of the {@code ParseAddr} error, or null if the fields are valid
     */
    private static String parseIPv4Fields(String in, int off, int end) {
        int val = 0;
        int pos = 0;
        int digLen = 0;
        String s = in.substring(off, end);
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c >= '0' && c <= '9') {
                if (digLen == 1 && val == 0) {
                    return errorText(in, "IPv4 field has octet with leading zero", null);
                }
                val = val * 10 + c - '0';
                digLen++;
                if (val > 255) {
                    return errorText(in, "IPv4 field has value >255", null);
                }
            } else if (c == '.') {
                // .1.2.3.4 is not valid, nor is 1.2.3.4. or 1..2.3.4
                if (i == 0 || i == s.length() - 1 || s.charAt(i - 1) == '.') {
                    return errorText(in, "IPv4 field must have at least one digit",
                            s.substring(i));
                }
                // 1.2.3.4.5 is not valid
                if (pos == 3) {
                    return errorText(in, "IPv4 address too long", null);
                }
                pos++;
                val = 0;
                digLen = 0;
            } else {
                return errorText(in, "unexpected character", s.substring(i));
            }
        }
        if (pos < 3) {
            return errorText(in, "IPv4 address too short", null);
        }
        return null;
    }

    private static Addr parseIPv6(String in) {
        String s = in;

        // Split off the zone right from the start.
        String zone = "";
        int i = s.lastIndexOf('%');
        if (i != -1) {
            zone = s.substring(i + 1);
            s = s.substring(0, i);
            if (zone.isEmpty()) {
                // Not allowed to have an empty zone if explicitly specified.
                return error(in, "zone must be a non-empty string", null);
            }
        }

        int filled = 0;
        int ellipsis = -1;

        // Might have leading ellipsis
        if (s.length() >= 2 && s.charAt(0) == ':' && s.charAt(1) == ':') {
            ellipsis = 0;
            s = s.substring(2);
            // Might be only ellipsis
            if (s.isEmpty()) {
                return new Addr(true, null);
            }
        }

        // Loop, parsing hex numbers followed by colon.
        while (filled < 16) {
            int off = 0;
            long acc = 0;
            while (off < s.length()) {
                char c = s.charAt(off);
                if (c >= '0' && c <= '9') {
                    acc = (acc << 4) + (c - '0');
                } else if (c >= 'a' && c <= 'f') {
                    acc = (acc << 4) + (c - 'a' + 10);
                } else if (c >= 'A' && c <= 'F') {
                    acc = (acc << 4) + (c - 'A' + 10);
                } else {
                    break;
                }
                off++;
                if (off > 4) {
                    // more than 4 digits in group, fail.
                    return error(in, "each group must have 4 or less digits", s);
                }
                if (acc > 0xFFFF) {
                    // Overflow, fail.
                    return error(in, "IPv6 field has value >=2^16", s);
                }
            }
            if (off == 0) {
                // No digits found, fail.
                return error(in, "each colon-separated field must have at least one digit", s);
            }

            // If followed by dot, might be in trailing IPv4.
            if (off < s.length() && s.charAt(off) == '.') {
                if (ellipsis < 0 && filled != 12) {
                    // Not the right place.
                    return error(in,
                            "embedded IPv4 address must replace the final 2 fields of the address",
                            s);
                }
                if (filled + 4 > 16) {
                    // Not enough room.
                    return error(in,
                            "too many hex fields to fit an embedded IPv4 at the end of the address",
                            s);
                }
                int end = in.length();
                if (!zone.isEmpty()) {
                    end -= zone.length() + 1;
                }
                String failure = parseIPv4Fields(in, end - s.length(), end);
                if (failure != null) {
                    return new Addr(false, failure);
                }
                s = "";
                filled += 4;
                break;
            }

            // Save this 16-bit chunk.
            filled += 2;

            // Stop at end of string.
            s = s.substring(off);
            if (s.isEmpty()) {
                break;
            }

            // Otherwise must be followed by colon and more.
            if (s.charAt(0) != ':') {
                return error(in, "unexpected character, want colon", s);
            } else if (s.length() == 1) {
                return error(in, "colon must be followed by more characters", s);
            }
            s = s.substring(1);

            // Look for ellipsis.
            if (s.charAt(0) == ':') {
                if (ellipsis >= 0) {
                    // already have one
                    return error(in, "multiple :: in address", s);
                }
                ellipsis = filled;
                s = s.substring(1);
                if (s.isEmpty()) {
                    // can be at end
                    break;
                }
            }
        }

        // Must have used entire string.
        if (!s.isEmpty()) {
            return error(in, "trailing garbage after address", s);
        }

        // If didn't parse enough, expand ellipsis.
        if (filled < 16) {
            if (ellipsis < 0) {
                return error(in, "address string too short", null);
            }
        } else if (ellipsis >= 0) {
            // Ellipsis must represent at least one 0 group.
            return error(in, "the :: must expand to at least one field of zeros", null);
        }
        return new Addr(true, null);
    }
}
