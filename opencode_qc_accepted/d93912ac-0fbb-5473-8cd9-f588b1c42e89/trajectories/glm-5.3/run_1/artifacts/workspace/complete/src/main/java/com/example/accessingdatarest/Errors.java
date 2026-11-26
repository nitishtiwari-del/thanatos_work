package com.example.accessingdatarest;

import java.nio.charset.StandardCharsets;
import java.time.ZonedDateTime;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.List;
import java.util.Locale;

import io.vertx.core.buffer.Buffer;
import io.vertx.ext.web.RoutingContext;

/**
 * The error responses of the original service: its JSON error document, the fallback
 * ("whitelabel") HTML page, and the pages of the underlying server for requests it never
 * routes.
 */
final class Errors {

    private static final String TOMCAT_STYLE =
            "<!doctype html><html lang=\"en\"><head><title>HTTP Status {code} – {reason}"
            + "</title><style type=\"text/css\">body {font-family:Tahoma,Arial,sans-serif;}"
            + " h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;}"
            + " h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;}"
            + " .line {height:1px;background-color:#525D76;border:none;}</style></head>"
            + "<body><h1>HTTP Status {code} – {reason}</h1></body></html>";

    static final String REASONS_400 = "Bad Request";
    static final String REASONS_404 = "Not Found";

    static final String REASONS_415 = "Unsupported Media Type";
    static final String REASONS_405 = "Method Not Allowed";
    static final String REASONS_406 = "Not Acceptable";
    static final String REASONS_409 = "Conflict";
    static final String REASONS_412 = "Precondition Failed";
    static final String REASONS_500 = "Internal Server Error";
    static final String REASONS_501 = "Not Implemented";
    static final String REASONS_505 = "HTTP Version Not Supported";

    private Errors() {
    }

    /** The JSON error document the original service's error controller produces. */
    static Buffer json(RoutingContext ctx, int status, String reason) {
        String timestamp = DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSSXXX", Locale.ENGLISH)
                .withZone(ZoneOffset.UTC).format(java.time.Instant.now().atOffset(ZoneOffset.UTC));
        timestamp = timestamp.endsWith("Z") ? timestamp.substring(0, timestamp.length() - 1) + "+00:00"
                : timestamp;
        String body = "{\"timestamp\":\"" + timestamp + "\",\"status\":" + status
                + ",\"error\":\"" + reason + "\",\"path\":\"" + pathOf(ctx) + "\"}";
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    static String pathOf(RoutingContext ctx) {
        String uri = ctx.request().uri();
        int query = uri.indexOf('?');
        return query == -1 ? uri : uri.substring(0, query);
    }

    /** The fallback HTML page the original service renders for HTML requests. */
    static Buffer whitelabel(RoutingContext ctx, int status, String reason) {
        String created = DateTimeFormatter.ofPattern("EEE MMM d HH:mm:ss 'UTC' yyyy", Locale.ENGLISH)
                .withZone(ZoneOffset.UTC).format(java.time.Instant.now());
        String body = "<html><body><h1>Whitelabel Error Page</h1>"
                + "<p>This application has no explicit mapping for /error, so you are seeing this as a fallback.</p>"
                + "<div id='created'>" + created + "</div>"
                + "<div>There was an unexpected error (type=" + reason + ", status=" + status + ").</div>"
                + "</body></html>";
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    /** The page of the underlying server for requests it never routes. */
    static Buffer tomcatPage(int code, String reason) {
        String body = TOMCAT_STYLE.replace("{code}", Integer.toString(code)).replace("{reason}", reason);
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    /** The JSON document a failure answers with: the complaint and the layer raising it. */
    static Buffer nestedCause(String innerMessage, String outerMessage) {
        String body = "{\"cause\":{\"cause\":null,\"message\":\"" + escape(innerMessage)
                + "\"},\"message\":\"" + escape(outerMessage) + "\"}";
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    /** The JSON document a failure answers with when its cause has a cause of its own. */
    static Buffer nestedCause(String deepest, String middle, String outer) {
        String body = "{\"cause\":{\"cause\":{\"cause\":null,\"message\":\"" + escape(deepest)
                + "\"},\"message\":\"" + escape(middle) + "\"},\"message\":\"" + escape(outer) + "\"}";
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    /**
     * The complaint the original's database raises when a value does not fit its column,
     * in the three wrappers the original service reports it in.
     */
    static Buffer valueTooLong(String column, String value, String sql) {
        String deepest = "Value too long for column \"" + column + " CHARACTER VARYING(255)\": \""
                + reported(quoted(value), value.length()) + "\"; SQL statement:\n" + sql + " [22001-232]";
        String middle = "could not execute statement [" + deepest + "] [" + sql + "]";
        String outer = middle + "; SQL [" + sql + "]";
        return nestedCause(deepest, middle, outer);
    }

    /**
     * The value a complaint names, as the original's database renders it: the literal is cut
     * short at eighty characters, the length follows, and each escape is then written twice.
     */
    private static String reported(String literal, int length) {
        String shown = literal.length() > 80 ? literal.substring(0, 80) + "..." : literal;
        return (shown + " (" + length + ")").replace("\\", "\\\\");
    }

    /** The value as the original's database writes it in a complaint: a string literal. */
    private static String quoted(String value) {
        boolean plain = value.codePoints().allMatch(cp -> cp >= 32 && cp <= 127);
        StringBuilder sb = new StringBuilder();
        if (plain) {
            sb.append('\'');
            for (int i = 0; i < value.length(); i++) {
                char c = value.charAt(i);
                if (c == '\'') {
                    sb.append('\'');
                }
                sb.append(c);
            }
            sb.append('\'');
            return sb.toString();
        }
        sb.append("U&'");
        for (int i = 0; i < value.length();) {
            int codePoint = value.codePointAt(i);
            i += Character.charCount(codePoint);
            if (codePoint >= 32 && codePoint <= 127) {
                char c = (char) codePoint;
                if (c == '\'' || c == '\\') {
                    sb.append(c);
                }
                sb.append(c);
            } else if (codePoint <= 0xFFFF) {
                sb.append('\\').append(String.format("%04x", codePoint));
            } else {
                sb.append("\\+").append(String.format("%06x", codePoint));
            }
        }
        sb.append('\'');
        return sb.toString();
    }

    static Buffer plain(String message) {
        String body = "{\"cause\":null,\"message\":\"" + escape(message) + "\"}";
        return Buffer.buffer(body.getBytes(StandardCharsets.UTF_8));
    }

    static String escape(String value) {
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            switch (c) {
                case '"' -> sb.append("\\\"");
                case '\\' -> sb.append("\\\\");
                case '\n' -> sb.append("\\n");
                case '\t' -> sb.append("\\t");
                case '\r' -> sb.append("\\r");
                default -> {
                    if (c < 0x20) {
                        sb.append(String.format("\\u%04x", (int) c));
                    } else {
                        sb.append(c);
                    }
                }
            }
        }
        return sb.toString();
    }

    /** The "Allow" header an OPTIONS request with an unwritable error response reports. */
    static String allowAllWithTrace() {
        return "GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH";
    }
}
