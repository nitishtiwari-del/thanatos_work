package uk.gov.pay.ledger.common;

import jakarta.servlet.http.HttpServletRequest;

import java.io.ByteArrayOutputStream;
import java.net.URI;
import java.nio.charset.StandardCharsets;

/**
 * The base URL and raw path of the current request, from which the links of search pages are
 * built as the original service builds them from the request URI: the path is decoded and
 * encoded again as a path, the query parameters as a template of a URI builder whose literal
 * characters are percent-encoded as query parameters.
 */
public class RequestUriInfo {

    private final String baseUri;
    private final String path;

    public RequestUriInfo(String baseUri, String path) {
        this.baseUri = baseUri;
        this.path = path;
    }

    public static RequestUriInfo fromRequest(HttpServletRequest request) {
        String host = request.getHeader("Host");
        String authority = host != null && !host.isEmpty()
                ? host
                : request.getServerName() + ":" + request.getServerPort();
        return new RequestUriInfo(request.getScheme() + "://" + authority, request.getRequestURI());
    }

    public String getBaseUri() {
        return baseUri;
    }

    /**
     * The raw request path, as received, including any trailing slash or matrix parameters.
     */
    public String getPath() {
        return path;
    }

    /**
     * The base URL with the request path replaced and the query replaced by the given parameters,
     * as the original service's UriInfo-based link building does.
     */
    public String uriWithParams(String queryParams) {
        String uri = baseUri + UriEncoding.encode(decode(path), UriEncoding.PATH)
                + "?" + UriEncoding.encode(queryParams, UriEncoding.QUERY);
        // The URI is built from its encoded components; a character that may not appear in one
        // (a stray closing brace, for instance) fails the build of the original service too.
        return URI.create(uri).toString();
    }

    private static String decode(String value) {
        if (value.indexOf('%') < 0) {
            return value;
        }
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            if (c == '%' && i + 2 < value.length()) {
                int high = Character.digit(value.charAt(i + 1), 16);
                int low = Character.digit(value.charAt(i + 2), 16);
                if (high >= 0 && low >= 0) {
                    bytes.write((high << 4) | low);
                    i += 2;
                    continue;
                }
            }
            for (byte b : String.valueOf(c).getBytes(StandardCharsets.UTF_8)) {
                bytes.write(b);
            }
        }
        return bytes.toString(StandardCharsets.UTF_8);
    }

    static final class UriEncoding {

        static final int PATH = 0;
        static final int QUERY = 1;

        private static final boolean[] PATH_ALLOWED = new boolean[128];
        private static final boolean[] QUERY_ALLOWED = new boolean[128];

        static {
            for (boolean[] table : new boolean[][]{PATH_ALLOWED, QUERY_ALLOWED}) {
                markRange(table, 'A', 'Z');
                markRange(table, 'a', 'z');
                markRange(table, '0', '9');
                for (char c : "-._~".toCharArray()) {
                    table[c] = true;
                }
            }
            for (char c : "!$&'()*+,;=:@/".toCharArray()) {
                PATH_ALLOWED[c] = true;
            }
            for (char c : "%&+=".toCharArray()) {
                QUERY_ALLOWED[c] = true;
            }
        }

        private static void markRange(boolean[] table, char from, char to) {
            for (char c = from; c <= to; c++) {
                table[c] = true;
            }
        }

        /**
         * Encodes a component of a URI template as the original service's URI builder does: a
         * template parameter is rejected (the builder is built without values), and every other
         * character that may not appear raw in the component is percent-encoded as UTF-8. A
         * closing brace is left raw for the URI itself to reject.
         */
        static String encode(String value, int type) {
            boolean[] allowed = type == PATH ? PATH_ALLOWED : QUERY_ALLOWED;
            StringBuilder encoded = new StringBuilder();
            for (int i = 0; i < value.length(); ) {
                int codePoint = value.codePointAt(i);
                if (codePoint == '{') {
                    int end = value.indexOf('}', i);
                    if (end < 0) {
                        throw new IllegalArgumentException(
                                "Invalid syntax in the template \"" + value + "\". " +
                                        "Check if a path parameter is terminated with a \"}\".");
                    }
                    throw new IllegalArgumentException("The template variable '" +
                            value.substring(i + 1, end) + "' has no value");
                }
                if (codePoint < 128 && (allowed[codePoint] || codePoint == '}')) {
                    encoded.append((char) codePoint);
                } else {
                    appendPercentEncoded(encoded, codePoint);
                }
                i += Character.charCount(codePoint);
            }
            return encoded.toString();
        }

        private static void appendPercentEncoded(StringBuilder encoded, int codePoint) {
            for (byte b : new String(Character.toChars(codePoint)).getBytes(StandardCharsets.UTF_8)) {
                encoded.append('%')
                        .append(Character.toUpperCase(Character.forDigit((b >> 4) & 0xF, 16)))
                        .append(Character.toUpperCase(Character.forDigit(b & 0xF, 16)));
            }
        }
    }
}
