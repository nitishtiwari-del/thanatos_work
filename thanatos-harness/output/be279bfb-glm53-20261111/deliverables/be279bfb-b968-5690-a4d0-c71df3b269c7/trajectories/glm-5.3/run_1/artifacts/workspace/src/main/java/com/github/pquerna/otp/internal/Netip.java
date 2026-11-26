/*
 * Copyright 2014 Paul Querna
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.github.pquerna.otp.internal;

import java.nio.charset.StandardCharsets;

/**
 * IP address parsing, reproducing Go 1.27's {@code net/netip} error texts.
 *
 * <p>The URL parser uses it to accept or reject bracketed IP-literal hosts; the
 * parsed address itself is only needed to tell an IPv4 from an IPv6 result, so
 * the bytes are not kept.</p>
 */
public final class Netip {

    private Netip() {
    }

    /**
     * The result of parsing an address: only its kind matters here.
     */
    public static final class Addr {
        private final boolean is4;

        Addr(boolean is4) {
            this.is4 = is4;
        }

        public boolean is4() {
            return is4;
        }
    }

    /**
     * An address parsing failure, with Go's {@code netip.parseAddrError} text.
     */
    static final class ParseAddrError extends RuntimeException {
        private static final long serialVersionUID = 1L;

        private final byte[] in;
        private final String msg;
        private final byte[] at;

        ParseAddrError(byte[] in, String msg, byte[] at) {
            super(null, null, false, false);
            this.in = in;
            this.msg = msg;
            this.at = at;
        }

        @Override
        public String getMessage() {
            StringBuilder sb = new StringBuilder();
            sb.append("ParseAddr(").append(GoStr.quote(in)).append("): ");
            sb.append(msg);
            if (at != null && at.length != 0) {
                sb.append(" (at ").append(GoStr.quote(at)).append(')');
            }
            return sb.toString();
        }
    }

    /**
     * Parses an IPv4 or IPv6 address as Go's {@code netip.ParseAddr} does.
     *
     * @param s the address, as bytes
     * @return the parsed address
     * @throws ParseAddrError with Go's error text when the address is invalid
     */
    public static Addr parseAddr(byte[] s) {
        for (int i = 0; i < s.length; i++) {
            byte c = s[i];
            if (c == '.') {
                return parseIPv4(s);
            }
            if (c == ':') {
                return parseIPv6(s);
            }
            if (c == '%') {
                throw new ParseAddrError(s, "missing IPv6 address", null);
            }
        }
        throw new ParseAddrError(s, "unable to parse IP", null);
    }

    private static Addr parseIPv4(byte[] in) {
        return parseIPv4(in, in);
    }

    /**
     * Parses an IPv4 address; {@code errIn} is the whole address the error
     * texts quote, which for an IPv6 address is the IPv6 text itself.
     */
    private static Addr parseIPv4(byte[] in, byte[] errIn) {
        int off = 0;
        for (int i = 0; i < 4; i++) {
            int start = off;
            if (i > 0) {
                if (off >= in.length) {
                    throw new ParseAddrError(errIn, "IPv4 address too short", null);
                }
                if (in[off] != '.') {
                    throw new ParseAddrError(errIn, "unexpected character", slice(in, off));
                }
                off++;
            }
            long val = 0;
            int digits = 0;
            while (off < in.length && in[off] >= '0' && in[off] <= '9') {
                val = val * 10 + (in[off] - '0');
                if (val > 255) {
                    val = 256;
                }
                digits++;
                off++;
            }
            if (digits == 0) {
                if (off < in.length && in[off] != '.') {
                    throw new ParseAddrError(errIn, "unexpected character", slice(in, off));
                }
                // An empty field is reported at the dot that introduces it, or at
                // whatever character took the digits' place.
                if (off >= in.length) {
                    throw new ParseAddrError(errIn, "IPv4 field must have at least one digit", slice(in, start));
                }
                throw new ParseAddrError(errIn, "IPv4 field must have at least one digit", slice(in, off));
            }
            if (digits > 1 && in[off - digits] == (byte) '0') {
                throw new ParseAddrError(errIn, "IPv4 field has octet with leading zero", null);
            }
            if (val > 255) {
                throw new ParseAddrError(errIn, "IPv4 field has value >255", null);
            }
        }
        if (off != in.length) {
            if (in[off] != '.') {
                throw new ParseAddrError(errIn, "unexpected character", slice(in, off));
            }
            // A fifth field is one too many; an empty one at the very end is
            // reported as a field with no digits.
            if (off + 1 == in.length) {
                throw new ParseAddrError(errIn, "IPv4 field must have at least one digit", slice(in, off));
            }
            throw new ParseAddrError(errIn, "IPv4 address too long", null);
        }
        return new Addr(true);
    }

    private static Addr parseIPv6(byte[] in) {
        byte[] s = in;
        // Split off the zone right from the start.
        int zoneAt = indexOfByte(s, (byte) '%');
        if (zoneAt >= 0) {
            if (zoneAt + 1 >= s.length) {
                throw new ParseAddrError(in, "zone must be a non-empty string", null);
            }
            s = slice(s, 0, zoneAt);
        }

        int pi = 0;
        int ellipsis = -1;
        int hexEnd = 16;
        boolean sawV4 = false;
        int si = 0;
        loop:
        while (pi < 16) {
            int nHex = 0;
            int acc = 0;
            int groupStart = si;
            while (si < s.length) {
                byte c = s[si];
                if (c >= '0' && c <= '9') {
                    acc = (acc << 4) | (c - '0');
                } else if (c >= 'a' && c <= 'f') {
                    acc = (acc << 4) | (c - 'a' + 10);
                } else if (c >= 'A' && c <= 'F') {
                    acc = (acc << 4) | (c - 'A' + 10);
                } else {
                    break;
                }
                si++;
                nHex++;
                if (nHex > 4) {
                    throw new ParseAddrError(in, "each group must have 4 or less digits", slice(s, groupStart));
                }
            }
            if (nHex == 0) {
                // No digits: only an ellipsis may follow.
                if (si + 1 < s.length && s[si] == ':' && s[si + 1] == ':') {
                    if (ellipsis >= 0) {
                        throw new ParseAddrError(in, "multiple :: in address", slice(s, si + 1));
                    }
                    ellipsis = pi;
                    si += 2;
                    if (si >= s.length) {
                        break loop;
                    }
                    continue;
                }
                throw new ParseAddrError(in, "each colon-separated field must have at least one digit",
                        slice(s, si));
            }

            // An embedded IPv4 address may replace the final two fields.
            if (si < s.length && s[si] == '.') {
                if (ellipsis < 0 && pi != 12) {
                    throw new ParseAddrError(in,
                            "embedded IPv4 address must replace the final 2 fields of the address",
                            slice(s, groupStart));
                }
                if (ellipsis >= 0 && pi > 12) {
                    throw new ParseAddrError(in,
                            "too many hex fields to fit an embedded IPv4 at the end of the address",
                            slice(s, groupStart));
                }
                sawV4 = true;
                hexEnd = 12;
                parseIPv4(slice(s, groupStart), in);
                si = s.length;
                break loop;
            }

            pi += 2;

            if (si >= s.length) {
                break loop;
            }
            if (s[si] != ':') {
                throw new ParseAddrError(in, "unexpected character, want colon", slice(s, si));
            }
            si++;
            if (si >= s.length) {
                throw new ParseAddrError(in, "colon must be followed by more characters", slice(s, si - 1));
            }
            if (s[si] == ':') {
                if (ellipsis >= 0) {
                    throw new ParseAddrError(in, "multiple :: in address", slice(s, si));
                }
                ellipsis = pi;
                si++;
                if (si >= s.length) {
                    break loop;
                }
            }
        }

        if (si < s.length) {
            throw new ParseAddrError(in, "trailing garbage after address", slice(s, si));
        }
        if (sawV4) {
            // The IPv4 part fills the final four bytes; the hex fields may not
            // overlap it.
            if (pi > 12) {
                throw new ParseAddrError(in,
                        "too many hex fields to fit an embedded IPv4 at the end of the address", null);
            }
            if (ellipsis >= 0 && 12 - pi < 2) {
                throw new ParseAddrError(in, "the :: must expand to at least one field of zeros", null);
            }
        } else if (ellipsis < 0) {
            if (pi != 16) {
                throw new ParseAddrError(in, "address string too short", null);
            }
        } else if (16 - pi < 2) {
            throw new ParseAddrError(in, "the :: must expand to at least one field of zeros", null);
        }
        return new Addr(false);
    }

    private static int indexOfByte(byte[] b, byte c) {
        for (int i = 0; i < b.length; i++) {
            if (b[i] == c) {
                return i;
            }
        }
        return -1;
    }

    private static int lastIndexOfByte(byte[] b, byte c) {
        for (int i = b.length - 1; i >= 0; i--) {
            if (b[i] == c) {
                return i;
            }
        }
        return -1;
    }

    private static byte[] slice(byte[] b, int from, int to) {
        if (from >= to) {
            return new byte[0];
        }
        return java.util.Arrays.copyOfRange(b, from, to);
    }

    private static byte[] slice(byte[] b, int from) {
        if (from >= b.length) {
            return new byte[0];
        }
        return java.util.Arrays.copyOfRange(b, from, b.length);
    }
}
