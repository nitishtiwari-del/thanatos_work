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
import java.util.ArrayList;
import java.util.List;

/**
 * A URL, parsed and serialized exactly as Go 1.27's {@code net/url} does.
 *
 * <p>The library's keys are otpauth URLs and Go's parser accepts, rejects and
 * re-serializes them with its own, sometimes surprising, rules; this class
 * reproduces them byte for byte, including the error texts.</p>
 */
public final class GoUri {

    /** Thrown for every parse failure, carrying Go's error text. */
    public static final class ParseException extends RuntimeException {
        private static final long serialVersionUID = 1L;

        ParseException(String message) {
            super(message);
        }
    }

    public String scheme = "";
    public byte[] opaque = EMPTY;
    public boolean hasUser;
    public byte[] username = EMPTY;
    public byte[] password;
    public byte[] host = EMPTY;
    public byte[] path = EMPTY;
    public byte[] rawPath;
    public boolean omitHost;
    public boolean forceQuery;
    public byte[] rawQuery;
    public byte[] fragment = EMPTY;
    public byte[] rawFragment;
    public String trimmedURL;

    private static final byte[] EMPTY = new byte[0];

    private static final int ENCODE_PATH = 1;
    private static final int ENCODE_PATH_SEGMENT = 2;
    private static final int ENCODE_HOST = 3;
    private static final int ENCODE_ZONE = 4;
    private static final int ENCODE_USER_PASSWORD = 5;
    private static final int ENCODE_QUERY_COMPONENT = 6;
    private static final int ENCODE_FRAGMENT = 7;

    private GoUri() {
    }

    /**
     * Parses a raw URL, as Go's {@code url.Parse} does.
     *
     * @param rawURL the URL to parse
     * @return the parsed URL
     * @throws ParseException if the URL is malformed, with Go's error text
     */
    public static GoUri parse(String rawURL) {
        // The reference trims leading and trailing whitespace before parsing,
        // and the trimmed text is what a Key keeps as its original form.
        String trimmed = GoStr.trimSpace(rawURL);
        byte[] raw = trimmed.getBytes(StandardCharsets.UTF_8);
        int hash = indexOf(raw, (byte) '#');
        byte[] u = hash < 0 ? raw : slice(raw, 0, hash);
        byte[] frag = hash < 0 ? EMPTY : slice(raw, hash + 1, raw.length);
        GoUri url;
        try {
            url = parseInternal(u);
        } catch (ParseException e) {
            throw new ParseException("parse " + GoStr.quote(u) + ": " + e.getMessage());
        }
        if (frag.length != 0) {
            try {
                url.setFragment(frag);
            } catch (ParseException e) {
                throw new ParseException("parse " + GoStr.quote(raw) + ": " + e.getMessage());
            }
        }
        url.trimmedURL = trimmed;
        return url;
    }

    /**
     * Returns the URL as it was given to {@link #parse}, trimmed of leading and
     * trailing whitespace, which is what a Key reports as its original text.
     *
     * @return the trimmed URL text
     */
    public String trimmedURL() {
        return trimmedURL;
    }

    private static GoUri parseInternal(byte[] rawURL) {
        if (containsCTLByte(rawURL)) {
            throw new ParseException("net/url: invalid control character in URL");
        }

        GoUri url = new GoUri();

        if (equalsBytes(rawURL, "*")) {
            url.path = rawURL;
            return url;
        }

        byte[] rest;
        String scheme;
        int colon = getSchemeEnd(rawURL);
        if (colon == -2) {
            throw new ParseException("missing protocol scheme");
        }
        if (colon >= 0) {
            scheme = decode(slice(rawURL, 0, colon)).toLowerCase(java.util.Locale.ROOT);
            rest = slice(rawURL, colon + 1, rawURL.length);
        } else {
            scheme = "";
            rest = rawURL;
        }
        url.scheme = scheme;

        if (rest.length > 0 && rest[rest.length - 1] == '?'
                && indexOf(rest, 0, rest.length - 1, (byte) '?') < 0) {
            url.forceQuery = true;
            rest = slice(rest, 0, rest.length - 1);
        } else {
            int q = indexOf(rest, (byte) '?');
            if (q >= 0) {
                url.rawQuery = slice(rest, q + 1, rest.length);
                rest = slice(rest, 0, q);
            }
        }

        if (!startsWith(rest, "/")) {
            if (!scheme.isEmpty()) {
                // Rootless paths are opaque.
                url.opaque = rest;
                rest = EMPTY;
            } else {
                // RFC 3986, section 3.3: the first path segment of a relative
                // reference cannot contain a colon.
                int slash = indexOf(rest, (byte) '/');
                byte[] segment = slash < 0 ? rest : slice(rest, 0, slash);
                if (indexOf(segment, (byte) ':') >= 0) {
                    throw new ParseException("first path segment in URL cannot contain colon");
                }
            }
        }

        boolean hasAuthority = startsWith(rest, "//")
                && (url.scheme.length() > 0 || !startsWith(rest, "///"));
        if (hasAuthority) {
            byte[] authority = slice(rest, 2, rest.length);
            byte[] after = EMPTY;
            int slash = indexOf(authority, (byte) '/');
            if (slash >= 0) {
                after = slice(authority, slash, authority.length);
                authority = slice(authority, 0, slash);
            }
            parseAuthority(url, authority);
            rest = after;
        } else if (!scheme.isEmpty() && startsWith(rest, "/")) {
            // An absolute path with no authority: the empty host is omitted.
            url.omitHost = true;
        }

        url.setPath(rest);
        return url;
    }

    /**
     * Returns the index of the scheme's colon, -1 when there is no scheme and
     * -2 when the colon would be the first character.
     */
    private static int getSchemeEnd(byte[] raw) {
        for (int i = 0; i < raw.length; i++) {
            byte c = raw[i];
            if (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
                continue;
            }
            if (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.') {
                if (i == 0) {
                    return -1;
                }
                continue;
            }
            if (c == ':') {
                if (i == 0) {
                    return -2;
                }
                return i;
            }
            return -1;
        }
        return -1;
    }

    private static void parseAuthority(GoUri url, byte[] authority) {
        int at = lastIndexOf(authority, (byte) '@');
        byte[] hostPart = at < 0 ? authority : slice(authority, at + 1, authority.length);
        url.host = parseHost(hostPart);
        if (at < 0) {
            return;
        }
        byte[] userinfo = slice(authority, 0, at);
        if (!validUserinfo(userinfo)) {
            throw new ParseException("net/url: invalid userinfo");
        }
        url.hasUser = true;
        int colon = indexOf(userinfo, (byte) ':');
        if (colon < 0) {
            url.username = unescape(userinfo, ENCODE_USER_PASSWORD);
            url.password = null;
        } else {
            url.username = unescape(slice(userinfo, 0, colon), ENCODE_USER_PASSWORD);
            url.password = unescape(slice(userinfo, colon + 1, userinfo.length), ENCODE_USER_PASSWORD);
        }
    }

    private static byte[] parseHost(byte[] host) {
        if (startsWith(host, "[")) {
            // An IP-Literal in RFC 3986 and RFC 6874: "[fe80::1]",
            // "[fe80::1%25en0]" or "[fe80::1]:80".
            int i = lastIndexOf(host, (byte) ']');
            if (i < 0) {
                throw new ParseException("missing ']' in host");
            }
            byte[] content = slice(host, 1, i);
            if (indexOf(content, (byte) '[') >= 0) {
                throw new ParseException("invalid IP-literal");
            }
            byte[] colonPort = slice(host, i + 1, host.length);
            if (!validOptionalPort(colonPort)) {
                throw new ParseException("invalid port " + GoStr.quote(colonPort) + " after host");
            }
            byte[] unescapedContent;
            // RFC 6874: %25 introduces the zone identifier, which may use any
            // escaping the host itself may not.
            int zone = indexOf(content, "%25".getBytes(StandardCharsets.UTF_8));
            if (zone >= 0) {
                byte[] h1 = unescape(slice(content, 0, zone), ENCODE_HOST);
                byte[] h2 = unescape(slice(content, zone, content.length), ENCODE_ZONE);
                unescapedContent = concat(h1, h2, EMPTY);
            } else {
                unescapedContent = unescape(content, ENCODE_HOST);
            }
            try {
                Netip.Addr parsed = Netip.parseAddr(unescapedContent);
                if (parsed.is4()) {
                    throw new ParseException("invalid IP-literal");
                }
            } catch (Netip.ParseAddrError e) {
                throw new ParseException("invalid host: " + e.getMessage());
            }
            byte[] tail = slice(host, i, host.length);
            byte[] out = new byte[1 + unescapedContent.length + tail.length];
            out[0] = '[';
            System.arraycopy(unescapedContent, 0, out, 1, unescapedContent.length);
            System.arraycopy(tail, 0, out, 1 + unescapedContent.length, tail.length);
            return out;
        }
        int colon = lastIndexOf(host, (byte) ':');
        if (colon != -1 && !validOptionalPort(slice(host, colon, host.length))) {
            throw new ParseException("invalid port "
                    + GoStr.quote(slice(host, colon, host.length)) + " after host");
        }
        return unescape(host, ENCODE_HOST);
    }

    private static boolean validOptionalPort(byte[] port) {
        if (port.length == 0) {
            return true;
        }
        if (port[0] != ':') {
            return false;
        }
        for (int i = 1; i < port.length; i++) {
            if (port[i] < '0' || port[i] > '9') {
                return false;
            }
        }
        return true;
    }

    private static boolean validUserinfo(byte[] s) {
        for (int i = 0; i < s.length; i++) {
            byte c = s[i];
            if (c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
                continue;
            }
            switch (c) {
                case '-':
                case '.':
                case '_':
                case ':':
                case '~':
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
                case '%':
                case '@':
                    continue;
                default:
                    return false;
            }
        }
        return true;
    }

    private void setPath(byte[] p) {
        byte[] path = unescape(p, ENCODE_PATH);
        this.path = path;
        if (equalsBytes(p, escape(path, ENCODE_PATH))) {
            this.rawPath = null;
        } else {
            this.rawPath = p;
        }
    }

    private void setFragment(byte[] f) {
        byte[] frag = unescape(f, ENCODE_FRAGMENT);
        this.fragment = frag;
        if (equalsBytes(f, escape(frag, ENCODE_FRAGMENT))) {
            this.rawFragment = null;
        } else {
            this.rawFragment = f;
        }
    }

    /**
     * Returns the escaped form of the path, as Go's {@code URL.EscapedPath}.
     */
    byte[] escapedPath() {
        byte[] p = rawPath;
        if (p == null || !validEncoded(p, ENCODE_PATH)) {
            p = escape(path, ENCODE_PATH);
        }
        return p;
    }

    private byte[] escapedFragment() {
        byte[] f = rawFragment;
        if (f == null || !validEncoded(f, ENCODE_FRAGMENT)) {
            f = escape(fragment, ENCODE_FRAGMENT);
        }
        return f;
    }

    /**
     * Reports whether the string holds only characters that may appear as they
     * are in an escaped path or fragment, as Go's {@code validEncoded} does.
     */
    private static boolean validEncoded(byte[] s, int mode) {
        for (int i = 0; i < s.length; i++) {
            byte c = s[i];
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
                    continue;
                default:
                    if (shouldEscape(c, mode)) {
                        return false;
                    }
                    break;
            }
        }
        return true;
    }

    /**
     * Returns the decoded query values, as Go's {@code URL.Query}: the query is
     * split on {@code &}, pairs with an empty key, a key containing a semicolon
     * or an invalid escape are skipped, and a repeated key keeps every value in
     * order.
     *
     * @return the values of the query, in order
     */
    public List<String[]> query() {
        List<String[]> out = new ArrayList<>();
        if (rawQuery == null) {
            return out;
        }
        int start = 0;
        while (start <= rawQuery.length) {
            int amp = indexOf(rawQuery, start, rawQuery.length, (byte) '&');
            int end = amp < 0 ? rawQuery.length : amp;
            byte[] pair = slice(rawQuery, start, end);
            if (amp < 0) {
                start = rawQuery.length + 1;
            } else {
                start = end + 1;
            }
            if (indexOf(pair, (byte) ';') >= 0) {
                // Go reports "invalid semicolon separator in query" and drops the pair.
                continue;
            }
            if (pair.length == 0) {
                continue;
            }
            int eq = indexOf(pair, (byte) '=');
            byte[] keyBytes = eq < 0 ? pair : slice(pair, 0, eq);
            byte[] valueBytes = eq < 0 ? EMPTY : slice(pair, eq + 1, pair.length);
            String key = queryUnescape(keyBytes);
            String value = queryUnescape(valueBytes);
            if (key == null || value == null) {
                continue;
            }
            out.add(new String[] {key, value});
        }
        return out;
    }

    /**
     * Returns the first value of the given query key, or an empty string.
     *
     * @param key the query key
     * @return the first value, or an empty string when the key is absent
     */
    public String queryGet(String key) {
        for (String[] pair : query()) {
            if (pair[0].equals(key)) {
                return pair[1];
            }
        }
        return "";
    }

    /**
     * Returns the host, decoded, as Go's {@code URL.Host} holds it.
     *
     * @return the host
     */
    public String hostString() {
        return decode(host);
    }

    /**
     * Returns the decoded path, as Go's {@code URL.Path} holds it.
     *
     * @return the path
     */
    public String pathString() {
        return decode(path);
    }

    /**
     * Returns the serialized URL, as Go's {@code URL.String}.
     *
     * @return the URL
     */
    public String string() {
        return stringInternal();
    }

    private static String queryUnescape(byte[] s) {
        try {
            return decode(unescape(s, ENCODE_QUERY_COMPONENT));
        } catch (ParseException e) {
            return null;
        }
    }

    /**
     * Returns the serialized URL, as Go's {@code URL.String}.
     */
    private String stringInternal() {
        StringBuilder buf = new StringBuilder();
        if (!scheme.isEmpty()) {
            buf.append(scheme).append(':');
        }
        if (opaque.length != 0) {
            buf.append(decode(opaque));
        } else {
            if (!scheme.isEmpty() || host.length != 0 || hasUser) {
                if (omitHost && host.length == 0 && !hasUser) {
                    // omit empty host
                } else {
                    if (host.length != 0 || path.length != 0 || hasUser) {
                        buf.append("//");
                    }
                    if (hasUser) {
                        buf.append(userString());
                        buf.append('@');
                    }
                    if (host.length != 0) {
                        buf.append(decode(escape(host, ENCODE_HOST)));
                    }
                }
            }
            byte[] path = escapedPath();
            String pathStr = decode(path);
            if (pathStr.length() != 0 && pathStr.charAt(0) != '/' && host.length != 0) {
                buf.append('/');
            }
            if (buf.length() == 0) {
                // RFC 3986 section 4.2: a path segment containing a colon
                // cannot start a relative reference.
                int slash = pathStr.indexOf('/');
                String segment = slash < 0 ? pathStr : pathStr.substring(0, slash);
                if (segment.indexOf(':') >= 0) {
                    buf.append("./");
                }
            }
            buf.append(pathStr);
        }
        if (forceQuery || rawQuery != null) {
            buf.append('?');
            if (rawQuery != null) {
                buf.append(decode(rawQuery));
            }
        }
        if (fragment.length != 0) {
            buf.append('#').append(decode(escapedFragment()));
        }
        return buf.toString();
    }

    private String userString() {
        byte[] u = escape(username, ENCODE_USER_PASSWORD);
        if (password != null) {
            return decode(u) + ":" + decode(escape(password, ENCODE_USER_PASSWORD));
        }
        return decode(u);
    }

    private static boolean containsCTLByte(byte[] s) {
        for (byte b : s) {
            if (b >= 0 && (b < ' ' || b == 0x7f)) {
                return true;
            }
        }
        return false;
    }

    static byte[] unescape(byte[] s, int mode) {
        int n = 0;
        boolean hasPlus = false;
        for (int i = 0; i < s.length; ) {
            byte c = s[i];
            if (c == '%') {
                n++;
                if (i + 2 >= s.length || !isHex(s[i + 1]) || !isHex(s[i + 2])) {
                    int end = Math.min(i + 3, s.length);
                    throw new ParseException("invalid URL escape " + GoStr.quote(slice(s, i, end)));
                }
                if (mode == ENCODE_HOST && unhex(s[i + 1]) < 8 && !equalsBytes(slice(s, i, i + 3), "%25".getBytes(StandardCharsets.UTF_8))) {
                    throw new ParseException("invalid URL escape "
                            + GoStr.quote(slice(s, i, i + 3)));
                }
                if (mode == ENCODE_ZONE) {
                    int v = unhex(s[i + 1]) << 4 | unhex(s[i + 2]);
                    if (!equalsBytes(slice(s, i, i + 3), "%25".getBytes(StandardCharsets.UTF_8))
                            && v != ' ' && v != '/') {
                        throw new ParseException("invalid URL escape "
                                + GoStr.quote(slice(s, i, i + 3)));
                    }
                }
                i += 3;
            } else if (c == '+') {
                hasPlus = mode == ENCODE_QUERY_COMPONENT;
                i++;
            } else {
                if ((mode == ENCODE_HOST || mode == ENCODE_ZONE) && (c & 0xFF) < 0x80 && shouldEscape(c, mode)) {
                    throw new ParseException("invalid character "
                            + GoStr.quote(slice(s, i, i + 1)) + " in host name");
                }
                i++;
            }
        }
        if (n == 0 && !hasPlus) {
            return s;
        }
        byte[] out = new byte[s.length - 2 * n];
        int j = 0;
        for (int i = 0; i < s.length; ) {
            byte c = s[i];
            if (c == '%') {
                out[j++] = (byte) (unhex(s[i + 1]) << 4 | unhex(s[i + 2]));
                i += 3;
            } else if (c == '+' && mode == ENCODE_QUERY_COMPONENT) {
                out[j++] = ' ';
                i++;
            } else {
                out[j++] = c;
                i++;
            }
        }
        return out;
    }

    /**
     * Escapes a string as a URL path, as Go's {@code url.PathEscape} does for a
     * whole path.
     *
     * @param s the text to escape
     * @return the escaped text
     */
    public static String escapePath(String s) {
        return new String(escape(s.getBytes(StandardCharsets.UTF_8), ENCODE_PATH), StandardCharsets.UTF_8);
    }

    /**
     * Escapes a string as a single path segment, as Go's {@code url.PathEscape}
     * does.
     *
     * @param s the text to escape
     * @return the escaped text
     */
    public static String escapePathSegment(String s) {
        return new String(escape(s.getBytes(StandardCharsets.UTF_8), ENCODE_PATH_SEGMENT),
                StandardCharsets.UTF_8);
    }

    static byte[] escape(byte[] s, int mode) {
        int spaceCount = 0;
        int hexCount = 0;
        for (byte c : s) {
            if (shouldEscape(c, mode)) {
                if (c == ' ' && mode == ENCODE_QUERY_COMPONENT) {
                    spaceCount++;
                } else {
                    hexCount++;
                }
            }
        }
        if (spaceCount == 0 && hexCount == 0) {
            return s;
        }
        byte[] upperHex = "0123456789ABCDEF".getBytes(StandardCharsets.UTF_8);
        byte[] out = new byte[s.length + 2 * hexCount];
        int j = 0;
        for (byte c : s) {
            if (c == ' ' && mode == ENCODE_QUERY_COMPONENT) {
                out[j++] = '+';
            } else if (shouldEscape(c, mode)) {
                out[j++] = '%';
                out[j++] = upperHex[(c >> 4) & 0xF];
                out[j++] = upperHex[c & 0xF];
            } else {
                out[j++] = c;
            }
        }
        return out;
    }

    private static boolean shouldEscape(byte c, int mode) {
        if (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
            return false;
        }
        if (mode == ENCODE_HOST || mode == ENCODE_ZONE) {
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
                    case ENCODE_PATH:
                        return c == '?';
                    case ENCODE_PATH_SEGMENT:
                        return c == '/' || c == ';' || c == ',' || c == '?';
                    case ENCODE_USER_PASSWORD:
                        return c == '@' || c == '/' || c == ':' || c == '?' || c == '#';
                    case ENCODE_QUERY_COMPONENT:
                        return true;
                    case ENCODE_FRAGMENT:
                        return false;
                    default:
                        return true;
                }
            default:
                break;
        }
        if (mode == ENCODE_FRAGMENT) {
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

    private static boolean isHex(byte c) {
        return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F';
    }

    private static int unhex(byte c) {
        if (c >= '0' && c <= '9') {
            return c - '0';
        }
        if (c >= 'a' && c <= 'f') {
            return c - 'a' + 10;
        }
        return c - 'A' + 10;
    }

    static String decode(byte[] b) {
        return new String(b, StandardCharsets.UTF_8);
    }

    static byte[] slice(byte[] b, int from, int to) {
        if (from >= to) {
            return EMPTY;
        }
        return java.util.Arrays.copyOfRange(b, from, to);
    }

    static byte[] concat(byte[] a, byte[] b, byte[] c) {
        byte[] out = new byte[a.length + b.length + c.length];
        System.arraycopy(a, 0, out, 0, a.length);
        System.arraycopy(b, 0, out, a.length, b.length);
        System.arraycopy(c, 0, out, a.length + b.length, c.length);
        return out;
    }

    static int indexOf(byte[] b, byte c) {
        return indexOf(b, 0, b.length, c);
    }

    static int indexOf(byte[] b, int from, int to, byte c) {
        for (int i = from; i < to; i++) {
            if (b[i] == c) {
                return i;
            }
        }
        return -1;
    }

    static int lastIndexOf(byte[] b, byte c) {
        for (int i = b.length - 1; i >= 0; i--) {
            if (b[i] == c) {
                return i;
            }
        }
        return -1;
    }

    static int indexOf(byte[] b, byte[] needle) {
        outer:
        for (int i = 0; i + needle.length <= b.length; i++) {
            for (int j = 0; j < needle.length; j++) {
                if (b[i + j] != needle[j]) {
                    continue outer;
                }
            }
            return i;
        }
        return -1;
    }

    static boolean startsWith(byte[] b, String prefix) {
        byte[] p = prefix.getBytes(StandardCharsets.UTF_8);
        if (b.length < p.length) {
            return false;
        }
        for (int i = 0; i < p.length; i++) {
            if (b[i] != p[i]) {
                return false;
            }
        }
        return true;
    }

    static boolean equalsBytes(byte[] a, String b) {
        return equalsBytes(a, b.getBytes(StandardCharsets.UTF_8));
    }

    static boolean equalsBytes(byte[] a, byte[] b) {
        return java.util.Arrays.equals(a, b);
    }
}
