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

import com.github.pquerna.otp.OtpException;

/**
 * A URL, parsed and printed the way Go's {@code net/url} package does it.
 *
 * <p>Every part is kept as a byte string, as described by {@link GoStrings}, because Go parses and
 * escapes a URL byte by byte.
 */
public final class GoUrl {

    private String scheme = "";
    private String opaque = "";
    private Userinfo user;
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
     * Parses a URL, as Go's {@code url.Parse} does.
     *
     * @param rawUrl the URL, as a byte string
     * @return the parsed URL
     * @throws OtpException with the text of Go's {@code url.Error} when the URL is malformed
     */
    public static GoUrl parse(String rawUrl) throws OtpException {
        int hash = rawUrl.indexOf('#');
        String withoutFragment = hash < 0 ? rawUrl : rawUrl.substring(0, hash);
        String fragment = hash < 0 ? "" : rawUrl.substring(hash + 1);

        GoUrl url;
        try {
            url = parseWithoutFragment(withoutFragment);
        } catch (GoUrlError reason) {
            throw parseError(withoutFragment, reason);
        }
        if (fragment.isEmpty()) {
            return url;
        }
        try {
            url.setFragment(fragment);
        } catch (GoUrlError reason) {
            throw parseError(rawUrl, reason);
        }
        return url;
    }

    /**
     * Builds a URL out of its parts, as Go's {@code url.URL} struct literal does.
     *
     * @param scheme the scheme of the URL, as a byte string
     * @param host the host of the URL, as a byte string
     * @param path the decoded path of the URL, as a byte string
     * @param rawQuery the query of the URL, without the leading {@code ?}, as a byte string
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
     * Returns the host of the URL: Go's {@code URL.Host}.
     *
     * @return the host, as a byte string
     */
    public String host() {
        return host;
    }

    /**
     * Returns the decoded path of the URL: Go's {@code URL.Path}.
     *
     * @return the path, as a byte string
     */
    public String path() {
        return path;
    }

    /**
     * Returns the query parameters of the URL, as Go's {@code URL.Query} does.
     *
     * @return the parameters of the query
     */
    public GoValues query() {
        return GoValues.parseQuery(rawQuery);
    }

    /**
     * Prints the URL, as Go's {@code URL.String} does.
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
            // An authority that was absent in the parsed URL stays absent.
            boolean writeAuthority = (!scheme.isEmpty() || !host.isEmpty() || user != null)
                    && !(omitHost && host.isEmpty() && user == null);
            if (writeAuthority) {
                if (!host.isEmpty() || !path.isEmpty() || user != null) {
                    buf.append("//");
                }
                if (user != null) {
                    buf.append(user.string()).append('@');
                }
                if (!host.isEmpty()) {
                    buf.append(GoEscape.escape(host, GoEscape.Mode.HOST));
                }
            }
            String escapedPath = escapedPath();
            if (!escapedPath.isEmpty() && escapedPath.charAt(0) != '/' && !host.isEmpty()) {
                buf.append('/');
            }
            if (buf.length() == 0) {
                // RFC 3986 section 4.2: a relative path whose first segment holds a colon would be
                // read as a scheme, so it has to be preceded by a dot segment.
                if (firstSegment(escapedPath).indexOf(':') >= 0) {
                    buf.append("./");
                }
            }
            if (omitHost && escapedPath.startsWith("//")) {
                // Without an authority a path starting with two slashes would be read as one, so
                // the first slash is escaped.
                buf.append("%2F");
                escapedPath = escapedPath.substring(1);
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

    private static GoUrl parseWithoutFragment(String rawUrl) throws GoUrlError {
        if (containsCtlByte(rawUrl)) {
            throw new GoUrlError("net/url: invalid control character in URL");
        }

        GoUrl url = new GoUrl();
        if (rawUrl.equals("*")) {
            url.path = "*";
            return url;
        }

        String rest = url.setScheme(rawUrl);

        if (rest.endsWith("?") && rest.substring(0, rest.length() - 1).indexOf('?') < 0) {
            url.forceQuery = true;
            rest = rest.substring(0, rest.length() - 1);
        } else {
            int question = rest.indexOf('?');
            if (question >= 0) {
                url.rawQuery = rest.substring(question + 1);
                rest = rest.substring(0, question);
            }
        }

        if (!rest.startsWith("/")) {
            if (!url.scheme.isEmpty()) {
                // A rootless path, per RFC 3986, is opaque.
                url.opaque = rest;
                return url;
            }
            // Avoid confusion with malformed schemes, like cache_object:foo/bar: per RFC 3986
            // section 3.3 the first segment of a relative path cannot hold a colon.
            if (firstSegment(rest).indexOf(':') >= 0) {
                throw new GoUrlError("first path segment in URL cannot contain colon");
            }
        }

        if ((!url.scheme.isEmpty() || !rest.startsWith("///")) && rest.startsWith("//")) {
            String authority;
            int slash = rest.indexOf('/', 2);
            if (slash < 0) {
                authority = rest.substring(2);
                rest = "";
            } else {
                authority = rest.substring(2, slash);
                rest = rest.substring(slash);
            }
            url.parseAuthority(authority);
        } else if (!url.scheme.isEmpty() && rest.startsWith("/")) {
            url.omitHost = true;
        }

        url.setPath(rest);
        return url;
    }

    /**
     * Splits off the scheme of a URL, as Go's {@code getScheme} does, stores it in lower case and
     * returns the rest of the URL.
     */
    private String setScheme(String rawUrl) throws GoUrlError {
        for (int i = 0; i < rawUrl.length(); i++) {
            char c = rawUrl.charAt(i);
            if ('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z') {
                continue;
            }
            if ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.') {
                if (i == 0) {
                    return rawUrl;
                }
                continue;
            }
            if (c == ':') {
                if (i == 0) {
                    throw new GoUrlError("missing protocol scheme");
                }
                scheme = asciiLower(rawUrl.substring(0, i));
                return rawUrl.substring(i + 1);
            }
            // Not a valid scheme character, so the URL has no scheme.
            return rawUrl;
        }
        return rawUrl;
    }

    private void parseAuthority(String authority) throws GoUrlError {
        int at = authority.lastIndexOf('@');
        host = parseHost(at < 0 ? authority : authority.substring(at + 1));
        if (at < 0) {
            return;
        }
        String userinfo = authority.substring(0, at);
        if (!validUserinfo(userinfo)) {
            throw new GoUrlError("net/url: invalid userinfo");
        }
        int colon = userinfo.indexOf(':');
        if (colon < 0) {
            user = new Userinfo(GoEscape.unescape(userinfo, GoEscape.Mode.USER_PASSWORD));
        } else {
            user = new Userinfo(
                    GoEscape.unescape(userinfo.substring(0, colon), GoEscape.Mode.USER_PASSWORD),
                    GoEscape.unescape(userinfo.substring(colon + 1), GoEscape.Mode.USER_PASSWORD));
        }
    }

    private static String parseHost(String rawHost) throws GoUrlError {
        if (rawHost.indexOf('[', 1) >= 0) {
            throw new GoUrlError("invalid IP-literal");
        }
        if (rawHost.startsWith("[")) {
            // An IP-literal of RFC 3986 and RFC 6874, such as "[fe80::1]", "[fe80::1%25en0]" or
            // "[fe80::1]:80".
            int close = rawHost.lastIndexOf(']');
            if (close < 0) {
                throw new GoUrlError("missing ']' in host");
            }
            String colonPort = rawHost.substring(close + 1);
            if (!validOptionalPort(colonPort)) {
                throw new GoUrlError("invalid port " + GoStrconv.quoteBytes(colonPort) + " after host");
            }

            String inner = rawHost.substring(1, close);
            String literal;
            int zone = inner.indexOf("%25");
            if (zone >= 0) {
                // RFC 6874 lets %25, an escaped percent sign, introduce the zone identifier, and
                // the zone may use any escaping it likes. The host itself may only escape bytes
                // that are not ASCII.
                literal = GoEscape.unescape(inner.substring(0, zone), GoEscape.Mode.HOST)
                        + GoEscape.unescape(inner.substring(zone), GoEscape.Mode.ZONE);
            } else {
                literal = GoEscape.unescape(inner, GoEscape.Mode.HOST);
            }

            boolean isIPv4;
            try {
                isIPv4 = NetipAddr.parseAddr(literal);
            } catch (GoUrlError invalidAddress) {
                throw new GoUrlError("invalid host: " + invalidAddress.getMessage());
            }
            if (isIPv4) {
                throw new GoUrlError("invalid IP-literal");
            }
            return "[" + literal + "]" + colonPort;
        }

        int colon = rawHost.lastIndexOf(':');
        if (colon != -1) {
            String colonPort = rawHost.substring(colon);
            if (!validOptionalPort(colonPort)) {
                throw new GoUrlError("invalid port " + GoStrconv.quoteBytes(colonPort) + " after host");
            }
        }
        return GoEscape.unescape(rawHost, GoEscape.Mode.HOST);
    }

    private void setPath(String rawPath) throws GoUrlError {
        path = GoEscape.unescape(rawPath, GoEscape.Mode.PATH);
        // The raw path is only kept as a hint when the default escaping differs from it.
        this.rawPath = rawPath.equals(GoEscape.escape(path, GoEscape.Mode.PATH)) ? "" : rawPath;
    }

    private void setFragment(String rawFragment) throws GoUrlError {
        fragment = GoEscape.unescape(rawFragment, GoEscape.Mode.FRAGMENT);
        this.rawFragment =
                rawFragment.equals(GoEscape.escape(fragment, GoEscape.Mode.FRAGMENT)) ? "" : rawFragment;
    }

    private String escapedPath() {
        return escaped(path, rawPath, GoEscape.Mode.PATH);
    }

    private String escapedFragment() {
        return escaped(fragment, rawFragment, GoEscape.Mode.FRAGMENT);
    }

    /**
     * Returns the escaped form of a part of the URL, as Go's {@code EscapedPath} and
     * {@code EscapedFragment} do: the text the URL was parsed from is kept when it is a valid
     * encoding of the decoded value, and the default escaping is used otherwise.
     */
    private static String escaped(String decoded, String raw, GoEscape.Mode mode) {
        if (!raw.isEmpty() && GoEscape.validEncoded(raw, mode)) {
            try {
                if (decoded.equals(GoEscape.unescape(raw, mode))) {
                    return raw;
                }
            } catch (GoUrlError notAnEncodingOfDecoded) {
                // The hint does not decode to the value, so the default escaping is used below.
            }
        }
        if (mode == GoEscape.Mode.PATH && decoded.equals("*")) {
            return "*";
        }
        return GoEscape.escape(decoded, mode);
    }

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

    /** Reports whether a userinfo holds only the bytes Go's {@code validUserinfo} allows. */
    private static boolean validUserinfo(String userinfo) {
        for (int i = 0; i < userinfo.length(); i++) {
            char c = userinfo.charAt(i);
            if ('A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9') {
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

    private static boolean containsCtlByte(String byteString) {
        for (int i = 0; i < byteString.length(); i++) {
            char c = byteString.charAt(i);
            if (c < ' ' || c == 0x7F) {
                return true;
            }
        }
        return false;
    }

    private static String firstSegment(String byteString) {
        int slash = byteString.indexOf('/');
        return slash < 0 ? byteString : byteString.substring(0, slash);
    }

    private static String asciiLower(String byteString) {
        StringBuilder out = new StringBuilder(byteString.length());
        for (int i = 0; i < byteString.length(); i++) {
            char c = byteString.charAt(i);
            out.append('A' <= c && c <= 'Z' ? (char) (c + ('a' - 'A')) : c);
        }
        return out.toString();
    }

    private static OtpException parseError(String rawUrl, GoUrlError reason) {
        return new OtpException(
                "parse " + GoStrconv.quoteBytes(rawUrl) + ": " + reason.getMessage(), reason);
    }

    /** The user name and password in front of the host of a URL: Go's {@code url.Userinfo}. */
    private static final class Userinfo {

        private final String username;
        private final String password;
        private final boolean passwordSet;

        Userinfo(String username) {
            this(username, null);
        }

        Userinfo(String username, String password) {
            this.username = username;
            this.password = password == null ? "" : password;
            this.passwordSet = password != null;
        }

        String string() {
            String out = GoEscape.escape(username, GoEscape.Mode.USER_PASSWORD);
            if (passwordSet) {
                out = out + ":" + GoEscape.escape(password, GoEscape.Mode.USER_PASSWORD);
            }
            return out;
        }
    }
}
