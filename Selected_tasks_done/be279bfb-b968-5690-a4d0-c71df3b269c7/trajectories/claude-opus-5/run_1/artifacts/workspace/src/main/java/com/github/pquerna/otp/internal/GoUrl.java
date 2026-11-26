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

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Go's {@code net/url.URL}: a URL parsed the way {@code url.Parse} parses it, serialised the way
 * {@code URL.String} serialises it, with the query read the way {@code URL.Query} reads it.
 *
 * <p>All strings here are byte strings in the sense of {@link GoString}, because Go parses and
 * escapes URLs byte by byte.</p>
 */
public final class GoUrl {

    /** The escaping rules of {@code url.shouldEscape}, one per part of a URL. */
    private enum Encoding {
        PATH,
        PATH_SEGMENT,
        HOST,
        ZONE,
        USER_PASSWORD,
        QUERY_COMPONENT,
        FRAGMENT,
    }

    private static final String UPPER_HEX = "0123456789ABCDEF";

    private String scheme = "";
    private String opaque = "";
    private String user;
    private String password;
    private boolean passwordSet;
    private String host = "";
    private String path = "";
    private String rawPath = "";
    private boolean omitHost;
    private boolean forceQuery;
    private String rawQuery = "";
    private String fragment = "";
    private String rawFragment = "";

    private GoUrl() {
    }

    /**
     * Builds a URL out of its parts, as Go code does when it fills a {@code url.URL} in itself.
     *
     * @param scheme the scheme of the URL, as a byte string
     * @param host the host of the URL, as a byte string
     * @param path the decoded path of the URL, as a byte string
     * @param rawQuery the query of the URL, already encoded, as a byte string
     * @return the URL
     */
    public static GoUrl of(String scheme, String host, String path, String rawQuery) {
        GoUrl url = new GoUrl();
        url.scheme = scheme;
        url.host = host;
        url.path = path;
        url.rawQuery = rawQuery;
        return url;
    }

    /**
     * Returns the host of the URL, including any port, as {@code URL.Host} holds it.
     *
     * @return the host, as a byte string
     */
    public String host() {
        return host;
    }

    /**
     * Returns the decoded path of the URL, as {@code URL.Path} holds it.
     *
     * @return the path, as a byte string
     */
    public String path() {
        return path;
    }

    /**
     * Parses a raw URL, as {@code url.Parse} does, splitting off a fragment first and wrapping any
     * failure in the message {@code url.Error} builds.
     *
     * @param rawUrl the raw URL, as a byte string
     * @return the parsed URL
     * @throws GoException where Go returns an error
     */
    public static GoUrl parse(String rawUrl) throws GoException {
        int cut = rawUrl.indexOf('#');
        String withoutFragment = cut < 0 ? rawUrl : rawUrl.substring(0, cut);
        String fragment = cut < 0 ? "" : rawUrl.substring(cut + 1);
        GoUrl url;
        try {
            url = parseUrl(withoutFragment);
        } catch (GoException e) {
            throw new GoException(wrap(withoutFragment, e));
        }
        if (fragment.isEmpty()) {
            return url;
        }
        try {
            url.setFragment(fragment);
        } catch (GoException e) {
            throw new GoException(wrap(rawUrl, e));
        }
        return url;
    }

    private static String wrap(String rawUrl, GoException cause) {
        return "parse " + GoQuote.quote(rawUrl) + ": " + cause.getMessage();
    }

    /** Parses a URL that has had its fragment removed, as {@code url.parse} does. */
    private static GoUrl parseUrl(String rawUrl) throws GoException {
        if (containsControlByte(rawUrl)) {
            throw new GoException("net/url: invalid control character in URL");
        }
        GoUrl url = new GoUrl();
        if (rawUrl.equals("*")) {
            url.path = "*";
            return url;
        }

        // Split off possible leading "http:", "mailto:", etc. Cannot contain escaped characters.
        String rest = url.getScheme(rawUrl);
        url.scheme = asciiToLower(url.scheme);

        if (rest.endsWith("?") && rest.indexOf('?') == rest.length() - 1) {
            url.forceQuery = true;
            rest = rest.substring(0, rest.length() - 1);
        } else {
            int cut = rest.indexOf('?');
            if (cut >= 0) {
                url.rawQuery = rest.substring(cut + 1);
                rest = rest.substring(0, cut);
            }
        }

        if (!rest.startsWith("/")) {
            if (!url.scheme.isEmpty()) {
                // We consider rootless paths per RFC 3986 as opaque.
                url.opaque = rest;
                return url;
            }

            // Avoid confusion with malformed schemes, like cache_object:foo/bar.
            //
            // RFC 3986, §3.3:
            // In addition, a URI reference (Section 4.1) may be a relative-path reference, in
            // which case the first path segment cannot contain a colon (":") character.
            int slash = rest.indexOf('/');
            String segment = slash < 0 ? rest : rest.substring(0, slash);
            if (segment.indexOf(':') >= 0) {
                // First path segment has colon. Not allowed in relative URL.
                throw new GoException("first path segment in URL cannot contain colon");
            }
        }

        if ((!url.scheme.isEmpty() || !rest.startsWith("///")) && rest.startsWith("//")) {
            int slash = rest.indexOf('/', 2);
            String authority = slash < 0 ? rest.substring(2) : rest.substring(2, slash);
            rest = slash < 0 ? "" : rest.substring(slash);
            url.parseAuthority(authority);
        } else if (!url.scheme.isEmpty() && rest.startsWith("/")) {
            // OmitHost is set to true when rawURL has an empty host (authority).
            url.omitHost = true;
        }

        // Set Path and, optionally, RawPath. RawPath is a hint of the encoding of Path. We don't
        // want to set it if the default escaping of Path is equivalent, to help make sure that
        // people don't rely on it in general.
        url.setPath(rest);
        return url;
    }

    /** Reports whether a string holds an ASCII control character, as {@code stringContainsCTLByte}. */
    private static boolean containsControlByte(String goString) {
        for (int i = 0; i < goString.length(); i++) {
            char c = goString.charAt(i);
            if (c < ' ' || c == 0x7F) {
                return true;
            }
        }
        return false;
    }

    /**
     * Takes the scheme off the front of a raw URL, as {@code url.getScheme} does, storing it in
     * {@link #scheme}.
     *
     * @return the rest of the raw URL
     */
    private String getScheme(String rawUrl) throws GoException {
        for (int i = 0; i < rawUrl.length(); i++) {
            char c = rawUrl.charAt(i);
            if (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
                // do nothing
                continue;
            }
            if (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.') {
                if (i == 0) {
                    return rawUrl;
                }
                continue;
            }
            if (c == ':') {
                if (i == 0) {
                    throw new GoException("missing protocol scheme");
                }
                scheme = rawUrl.substring(0, i);
                return rawUrl.substring(i + 1);
            }
            // we have encountered an invalid character, so there is no valid scheme
            return rawUrl;
        }
        return rawUrl;
    }

    /** Parses the userinfo and host of an authority, as {@code url.parseAuthority} does. */
    private void parseAuthority(String authority) throws GoException {
        int at = authority.lastIndexOf('@');
        host = parseHost(at < 0 ? authority : authority.substring(at + 1));
        if (at < 0) {
            return;
        }
        String userinfo = authority.substring(0, at);
        if (!validUserinfo(userinfo)) {
            throw new GoException("net/url: invalid userinfo");
        }
        int colon = userinfo.indexOf(':');
        if (colon < 0) {
            user = unescape(userinfo, Encoding.USER_PASSWORD);
        } else {
            user = unescape(userinfo.substring(0, colon), Encoding.USER_PASSWORD);
            password = unescape(userinfo.substring(colon + 1), Encoding.USER_PASSWORD);
            passwordSet = true;
        }
    }

    /** Parses and checks a host, as {@code url.parseHost} does. */
    private static String parseHost(String host) throws GoException {
        if (host.startsWith("[")) {
            // Parse an IP-Literal in RFC 3986 and RFC 6874. E.g., "[fe80::1]", "[fe80::1%25en0]",
            // "[fe80::1]:80".
            if (host.indexOf('[', 1) >= 0) {
                throw new GoException("invalid IP-literal");
            }
            int end = host.lastIndexOf(']');
            if (end < 0) {
                throw new GoException("missing ']' in host");
            }
            String colonPort = host.substring(end + 1);
            if (!validOptionalPort(colonPort)) {
                throw new GoException("invalid port " + GoQuote.quote(colonPort) + " after host");
            }

            // RFC 6874 defines that %25 (%-encoded percent) introduces the zone identifier, and
            // the zone identifier can use basically any %-encoding it likes. That's different from
            // the host, which can only %-encode non-ASCII bytes.
            String unescaped;
            int zone = host.substring(0, end).indexOf("%25");
            if (zone >= 0) {
                unescaped = unescape(host.substring(0, zone), Encoding.HOST)
                        + unescape(host.substring(zone, end), Encoding.ZONE)
                        + unescape(host.substring(end), Encoding.HOST);
            } else {
                unescaped = unescape(host.substring(0, end), Encoding.HOST)
                        + unescape(host.substring(end), Encoding.HOST);
            }

            // The literal has to be an IPv6 address: an IPv4 address or a name does not belong in
            // brackets.
            String literal = unescaped.substring(1, unescaped.lastIndexOf(']'));
            GoNetip.Addr addr = GoNetip.parseAddr(literal);
            if (!addr.ok()) {
                throw new GoException("invalid host: " + addr.error());
            }
            if (!addr.is6()) {
                throw new GoException("invalid IP-literal");
            }
            return unescaped;
        }
        if (host.indexOf('[') >= 0) {
            throw new GoException("invalid IP-literal");
        }
        int colon = host.lastIndexOf(':');
        if (colon != -1) {
            String colonPort = host.substring(colon);
            if (!validOptionalPort(colonPort)) {
                throw new GoException("invalid port " + GoQuote.quote(colonPort) + " after host");
            }
        }
        return unescape(host, Encoding.HOST);
    }

    /** Reports whether a port is empty or a colon followed by digits, as {@code validOptionalPort}. */
    private static boolean validOptionalPort(String port) {
        if (port.isEmpty()) {
            return true;
        }
        if (port.charAt(0) != ':') {
            return false;
        }
        for (int i = 1; i < port.length(); i++) {
            char c = port.charAt(i);
            if (c < '0' || c > '9') {
                return false;
            }
        }
        return true;
    }

    /** Reports whether a userinfo holds only the characters RFC 3986 allows there. */
    private static boolean validUserinfo(String userinfo) {
        int i = 0;
        while (i < userinfo.length()) {
            long decoded = GoString.decodeRune(userinfo, i);
            int rune = GoString.rune(decoded);
            i += GoString.width(decoded);
            if (rune >= 'A' && rune <= 'Z' || rune >= 'a' && rune <= 'z'
                    || rune >= '0' && rune <= '9') {
                continue;
            }
            switch (rune) {
                case '-', '.', '_', ':', '~', '!', '$', '&', '\'',
                        '(', ')', '*', '+', ',', ';', '=', '%', '@' -> {
                    continue;
                }
                default -> {
                    return false;
                }
            }
        }
        return true;
    }

    /** Sets the path and, where the escaping is not the default one, the raw path. */
    private void setPath(String p) throws GoException {
        path = unescape(p, Encoding.PATH);
        rawPath = p.equals(escape(path, Encoding.PATH)) ? "" : p;
    }

    /** Sets the fragment and, where the escaping is not the default one, the raw fragment. */
    private void setFragment(String f) throws GoException {
        fragment = unescape(f, Encoding.FRAGMENT);
        rawFragment = f.equals(escape(fragment, Encoding.FRAGMENT)) ? "" : f;
    }

    /** Returns the escaped path, as {@code URL.EscapedPath} does. */
    private String escapedPath() {
        if (!rawPath.isEmpty() && validEncoded(rawPath, Encoding.PATH)) {
            String decoded = unescapeOrNull(rawPath, Encoding.PATH);
            if (decoded != null && decoded.equals(path)) {
                return rawPath;
            }
        }
        if (path.equals("*")) {
            // don't escape
            return "*";
        }
        return escape(path, Encoding.PATH);
    }

    /** Returns the escaped fragment, as {@code URL.EscapedFragment} does. */
    private String escapedFragment() {
        if (!rawFragment.isEmpty() && validEncoded(rawFragment, Encoding.FRAGMENT)) {
            String decoded = unescapeOrNull(rawFragment, Encoding.FRAGMENT);
            if (decoded != null && decoded.equals(fragment)) {
                return rawFragment;
            }
        }
        return escape(fragment, Encoding.FRAGMENT);
    }

    /**
     * Undoes the percent-escaping of a raw path or fragment, which {@code URL.EscapedPath} and
     * {@code URL.EscapedFragment} only use as a hint and so may discard.
     *
     * @return the unescaped string, or null where Go returns an error
     */
    private static String unescapeOrNull(String s, Encoding mode) {
        try {
            return unescape(s, mode);
        } catch (GoException e) {
            return null;
        }
    }

    /**
     * Reports whether a raw string is a valid encoding of its part of a URL, as
     * {@code url.validEncoded} does.
     */
    private static boolean validEncoded(String s, Encoding mode) {
        for (int i = 0; i < s.length(); i++) {
            // RFC 3986, Appendix A.
            // pchar = unreserved / pct-encoded / sub-delims / ":" / "@"
            // shouldEscape is not quite compliant with the RFC, so we check the sub-delims
            // ourselves and let shouldEscape handle the others.
            switch (s.charAt(i)) {
                case '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '@':
                    // ok
                    break;
                case '[', ']':
                    // ok - not specified in RFC 3986 but left alone by modern browsers
                    break;
                case '%':
                    // ok - percent encoded, will decode
                    break;
                default:
                    if (shouldEscape(s.charAt(i), mode)) {
                        return false;
                    }
                    break;
            }
        }
        return true;
    }

    /**
     * Returns the URL as a string, as {@code URL.String} does.
     *
     * @return the URL, as a byte string
     */
    public String string() {
        StringBuilder buf = new StringBuilder();
        if (!scheme.isEmpty()) {
            buf.append(scheme).append(':');
        }
        if (!opaque.isEmpty()) {
            buf.append(opaque);
        } else {
            if (!scheme.isEmpty() || !host.isEmpty() || user != null) {
                if (omitHost && host.isEmpty() && user == null) {
                    // omit empty host
                } else {
                    if (!host.isEmpty() || !path.isEmpty() || user != null) {
                        buf.append("//");
                    }
                    if (user != null) {
                        buf.append(userinfoString()).append('@');
                    }
                    if (!host.isEmpty()) {
                        buf.append(escape(host, Encoding.HOST));
                    }
                }
            }
            String escapedPath = escapedPath();
            if (!escapedPath.isEmpty() && escapedPath.charAt(0) != '/' && !host.isEmpty()) {
                buf.append('/');
            }
            if (buf.length() == 0) {
                // RFC 3986 §4.2
                // A path segment that contains a colon character (e.g., "this:that") cannot be
                // used as the first segment of a relative-path reference, as it would be mistaken
                // for a scheme name. Such a segment must be preceded by a dot-segment (e.g.,
                // "./this:that") to make a relative-path reference.
                int slash = escapedPath.indexOf('/');
                String segment = slash < 0 ? escapedPath : escapedPath.substring(0, slash);
                if (segment.indexOf(':') >= 0) {
                    buf.append("./");
                }
            }
            buf.append(escapedPath);
        }
        if (forceQuery || !rawQuery.isEmpty()) {
            buf.append('?').append(rawQuery);
        }
        if (!fragment.isEmpty()) {
            buf.append('#').append(escapedFragment());
        }
        return buf.toString();
    }

    /** Returns the userinfo as a string, as {@code Userinfo.String} does. */
    private String userinfoString() {
        String s = escape(user, Encoding.USER_PASSWORD);
        if (passwordSet) {
            s += ":" + escape(password, Encoding.USER_PASSWORD);
        }
        return s;
    }

    /**
     * Parses the query of the URL, as {@code URL.Query} does: the values of a query Go cannot
     * fully parse are the ones it did parse.
     *
     * @return the values of the query
     */
    public Values query() {
        Values values = new Values();
        String query = rawQuery;
        while (!query.isEmpty()) {
            String key;
            int amp = query.indexOf('&');
            if (amp < 0) {
                key = query;
                query = "";
            } else {
                key = query.substring(0, amp);
                query = query.substring(amp + 1);
            }
            if (key.indexOf(';') >= 0) {
                continue;
            }
            if (key.isEmpty()) {
                continue;
            }
            String value = "";
            int equals = key.indexOf('=');
            if (equals >= 0) {
                value = key.substring(equals + 1);
                key = key.substring(0, equals);
            }
            try {
                key = unescape(key, Encoding.QUERY_COMPONENT);
                value = unescape(value, Encoding.QUERY_COMPONENT);
            } catch (GoException e) {
                // ParseQuery keeps the pairs it could decode and reports the first failure, which
                // URL.Query discards.
                continue;
            }
            values.add(key, value);
        }
        return values;
    }

    /** The values of a URL query, as {@code url.Values} holds them. */
    public static final class Values {

        private final Map<String, List<String>> values = new LinkedHashMap<>();

        private Values() {
        }

        private void add(String key, String value) {
            values.computeIfAbsent(key, unused -> new ArrayList<>()).add(value);
        }

        /**
         * Returns the first value of a key, as {@code Values.Get} does, or the empty string if
         * the key is not there.
         *
         * @param key the key to look up, as a byte string
         * @return the first value of the key, as a byte string
         */
        public String get(String key) {
            List<String> found = values.get(key);
            return found == null ? "" : found.get(0);
        }
    }

    /** Lower cases the ASCII letters of a string, as {@code url.parse} does for a scheme. */
    private static String asciiToLower(String s) {
        StringBuilder out = new StringBuilder(s.length());
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            out.append(c >= 'A' && c <= 'Z' ? (char) (c + ('a' - 'A')) : c);
        }
        return out.toString();
    }

    /** Reports whether a byte has to be escaped in a part of a URL, as {@code shouldEscape} does. */
    private static boolean shouldEscape(char c, Encoding mode) {
        // §2.3 Unreserved characters (alphanumerics)
        if (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
            return false;
        }

        if (mode == Encoding.HOST || mode == Encoding.ZONE) {
            // §3.2.2 Host allows
            //	sub-delims = "!" / "$" / "&" / "'" / "(" / ")" / "*" / "+" / "," / ";" / "="
            // as part of reg-name. We add : because we include :port as part of host. We add [ ]
            // because we include [ipv6]:port as part of host. We add < > because they're the only
            // characters left that we could possibly allow, and Parse will reject them if we
            // escape them (because hosts can't use %-encoding for ASCII bytes).
            switch (c) {
                case '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '[', ']',
                        '<', '>', '"':
                    return false;
                default:
                    break;
            }
        }

        switch (c) {
            case '-', '_', '.', '~':
                // §2.3 Unreserved characters (mark)
                return false;
            case '$', '&', '+', ',', '/', ':', ';', '=', '?', '@':
                // §2.2 Reserved characters (reserved)
                // Different sections of the URL allow a few of the reserved characters to appear
                // unescaped.
                switch (mode) {
                    case PATH:
                        // §3.3
                        // The RFC allows : @ & = + $ but saves / ; , for assigning meaning to
                        // individual path segments. This package only manipulates the path as a
                        // whole, so we allow those last three as well. That leaves only ? to
                        // escape.
                        return c == '?';
                    case PATH_SEGMENT:
                        // §3.3
                        // The RFC allows : @ & = + $ but saves / ; , for assigning meaning to
                        // individual path segments.
                        return c == '/' || c == ';' || c == ',' || c == '?';
                    case USER_PASSWORD:
                        // §3.2.1
                        // The RFC allows ';', ':', '&', '=', '+', '$', and ',' in userinfo, so we
                        // must escape only '@', '/', and '?'. The parsing of userinfo treats ':'
                        // as special so we must escape that too.
                        return c == '@' || c == '/' || c == '?' || c == ':';
                    case QUERY_COMPONENT:
                        // §3.4
                        // The RFC reserves (so we must escape) everything.
                        return true;
                    case FRAGMENT:
                        // §4.1
                        // The RFC text is silent but the grammar allows everything, so escape
                        // nothing.
                        return false;
                    default:
                        break;
                }
                break;
            default:
                break;
        }

        if (mode == Encoding.FRAGMENT) {
            // The RFC text is silent but the grammar allows everything, so escape nothing but
            // the characters that would be ambiguous.
            switch (c) {
                case '!', '(', ')', '*':
                    return false;
                default:
                    break;
            }
        }

        // Everything else must be escaped.
        return true;
    }

    /** Percent-escapes a byte string for a part of a URL, as {@code url.escape} does. */
    private static String escape(String s, Encoding mode) {
        int spaceCount = 0;
        int hexCount = 0;
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (shouldEscape(c, mode)) {
                if (c == ' ' && mode == Encoding.QUERY_COMPONENT) {
                    spaceCount++;
                } else {
                    hexCount++;
                }
            }
        }
        if (spaceCount == 0 && hexCount == 0) {
            return s;
        }
        StringBuilder out = new StringBuilder(s.length() + 2 * hexCount);
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == ' ' && mode == Encoding.QUERY_COMPONENT) {
                out.append('+');
            } else if (shouldEscape(c, mode)) {
                out.append('%').append(UPPER_HEX.charAt(c >> 4)).append(UPPER_HEX.charAt(c & 0xF));
            } else {
                out.append(c);
            }
        }
        return out.toString();
    }

    /**
     * Percent-escapes a byte string as a path segment, as {@code url.PathEscape} does.
     *
     * @param s the byte string to escape
     * @return the escaped byte string
     */
    public static String pathEscape(String s) {
        return escape(s, Encoding.PATH_SEGMENT);
    }

    /**
     * Undoes the percent-escaping of a part of a URL, as {@code url.unescape} does, checking the
     * escapes and the characters that part allows along the way.
     */
    private static String unescape(String s, Encoding mode) throws GoException {
        // Count %, check that they're well-formed.
        int n = 0;
        boolean hasPlus = false;
        int i = 0;
        while (i < s.length()) {
            char c = s.charAt(i);
            if (c == '%') {
                n++;
                if (i + 2 >= s.length() || !isHex(s.charAt(i + 1)) || !isHex(s.charAt(i + 2))) {
                    String bad = s.substring(i);
                    if (bad.length() > 3) {
                        bad = bad.substring(0, 3);
                    }
                    throw escapeError(bad);
                }
                // Per https://tools.ietf.org/html/rfc3986#page-21 in the host component
                // %-encoding can only be used for non-ASCII bytes. But
                // https://tools.ietf.org/html/rfc6874#section-2 introduces %25 being allowed to
                // escape a percent sign in IPv6 scoped-address literals. Yay.
                String escape = s.substring(i, i + 3);
                if (mode == Encoding.HOST && unhex(s.charAt(i + 1)) < 8
                        && !escape.equals("%25")) {
                    throw escapeError(escape);
                }
                if (mode == Encoding.ZONE) {
                    // RFC 6874 says basically "anything goes" for zone identifiers and that even
                    // non-ASCII can be redundantly escaped, but it seems prudent to restrict
                    // %-escaped bytes here to those that are valid host name bytes in their
                    // unescaped form. That is, you can use escaping in the zone identifier but
                    // not to introduce bytes you couldn't just write directly. But Windows puts
                    // spaces here! Yay.
                    char v = (char) (unhex(s.charAt(i + 1)) << 4 | unhex(s.charAt(i + 2)));
                    if (!escape.equals("%25") && v != ' ' && shouldEscape(v, Encoding.HOST)) {
                        throw escapeError(escape);
                    }
                }
                i += 3;
                continue;
            }
            if (c == '+') {
                hasPlus = mode == Encoding.QUERY_COMPONENT;
                i++;
                continue;
            }
            if ((mode == Encoding.HOST || mode == Encoding.ZONE) && c < 0x80
                    && shouldEscape(c, mode)) {
                throw new GoException("invalid character " + GoQuote.quote(String.valueOf(c))
                        + " in host name");
            }
            i++;
        }

        if (n == 0 && !hasPlus) {
            return s;
        }

        StringBuilder out = new StringBuilder(s.length() - 2 * n);
        for (i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '%') {
                out.append((char) (unhex(s.charAt(i + 1)) << 4 | unhex(s.charAt(i + 2))));
                i += 2;
            } else if (c == '+') {
                out.append(mode == Encoding.QUERY_COMPONENT ? ' ' : '+');
            } else {
                out.append(c);
            }
        }
        return out.toString();
    }

    private static GoException escapeError(String escape) {
        return new GoException("invalid URL escape " + GoQuote.quote(escape));
    }

    private static boolean isHex(char c) {
        return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F';
    }

    private static int unhex(char c) {
        if (c >= '0' && c <= '9') {
            return c - '0';
        }
        if (c >= 'a' && c <= 'f') {
            return c - 'a' + 10;
        }
        if (c >= 'A' && c <= 'F') {
            return c - 'A' + 10;
        }
        return 0;
    }
}
