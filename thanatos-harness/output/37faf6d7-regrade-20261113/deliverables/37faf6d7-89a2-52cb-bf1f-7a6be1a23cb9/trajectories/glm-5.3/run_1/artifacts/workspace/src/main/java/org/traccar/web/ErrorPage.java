/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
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
package org.traccar.web;

import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * Error page served for failures that are not handled by the API itself. The page follows the
 * media types the client accepts, in the order the client lists them, and reports the request
 * that failed the way the original server reported it.
 */
public final class ErrorPage {

    private static final String CACHE_CONTROL = "must-revalidate,no-cache,no-store";

    private ErrorPage() {
    }

    /**
     * Writes the error page for the given status, or an empty response when the client accepts
     * none of the formats the page is available in.
     */
    public static void send(
            ServerRequest request, ServerResponse response, String method, String requestUrl,
            String accept, Status status) {
        send(request, response, method, requestUrl, accept, status, status.reasonPhrase());
    }

    /**
     * Writes the error page for the given status and message, or an empty response when the client
     * accepts none of the formats the page is available in. Only requests of the methods the
     * original server reported a page for are answered with a page.
     */
    public static void send(
            ServerRequest request, ServerResponse response, String method, String requestUrl,
            String accept, Status status, String message) {
        if (!method.equals("GET") && !method.equals("HEAD") && !method.equals("POST")) {
            response.status(status);
            response.header("Cache-Control", CACHE_CONTROL);
            WebRequests.send(request, response, new byte[0]);
            return;
        }
        boolean head = method.equals("HEAD");
        for (Entry entry : entries(accept)) {
            byte[] body = null;
            String mediaType = null;
            switch (entry.mediaType()) {
                case "html" -> {
                    mediaType = "text/html;charset=iso-8859-1";
                    body = html(requestUrl, status, message).getBytes(StandardCharsets.ISO_8859_1);
                }
                case "json" -> {
                    mediaType = entry.value();
                    body = ("{\n\"message\":" + quote(message) + ",\n\"url\":" + quote(requestUrl)
                            + ",\n\"status\":\"" + status.code() + "\"\n}")
                            .getBytes(StandardCharsets.ISO_8859_1);
                }
                case "plain" -> {
                    mediaType = "text/plain;charset=iso-8859-1";
                    body = ("HTTP ERROR " + status.code() + " " + message + "\nURI: " + requestUrl
                            + "\nSTATUS: " + status.code() + "\nMESSAGE: " + message + "\n")
                            .getBytes(StandardCharsets.ISO_8859_1);
                }
                default -> {
                }
            }
            if (body != null) {
                write(request, response, status, mediaType, head ? new byte[0] : body, body.length);
                return;
            }
        }
        response.status(status);
        response.header("Cache-Control", CACHE_CONTROL);
        WebRequests.send(request, response, new byte[0]);
    }

    private record Entry(int quality, int order, String mediaType, String value) {
    }

    /**
     * Media types the client accepts, ordered by quality and then by the order the client listed
     * them in. The original server picked the first entry it could serve.
     */
    private static List<Entry> entries(String accept) {
        List<Entry> result = new ArrayList<>();
        if (accept == null) {
            result.add(new Entry(1000, 0, "html", "text/html"));
            return result;
        }
        int order = 0;
        for (String part : accept.split(",")) {
            String entry = part.trim();
            if (!entry.isEmpty()) {
                result.add(new Entry(quality(entry), order++, format(entry), entry));
            }
        }
        result.sort((first, second) -> {
            int comparison = Integer.compare(second.quality(), first.quality());
            return comparison != 0 ? comparison : Integer.compare(first.order(), second.order());
        });
        return result;
    }

    private static int quality(String value) {
        int semicolon = value.indexOf(';');
        if (semicolon < 0) {
            return 1000;
        }
        String[] parameters = value.substring(semicolon + 1).split(";");
        for (String parameter : parameters) {
            int equals = parameter.indexOf('=');
            if (equals > 0 && parameter.substring(0, equals).trim().equals("q")) {
                try {
                    return (int) (Double.parseDouble(parameter.substring(equals + 1).trim()) * 1000);
                } catch (NumberFormatException e) {
                    return 1000;
                }
            }
        }
        return 1000;
    }

    /**
     * Format the entry maps to: the HTML page, the JSON document, the plain text line, or none
     * when the client does not accept any of them.
     */
    private static String format(String value) {
        String type = value;
        int semicolon = value.indexOf(';');
        if (semicolon >= 0) {
            type = value.substring(0, semicolon);
        }
        int slash = type.indexOf('/');
        String main = slash >= 0 ? type.substring(0, slash).trim() : type.trim();
        String sub = slash >= 0 ? type.substring(slash + 1).trim() : "*";
        return switch (main) {
            case "text" -> switch (sub) {
                case "html", "*" -> "html";
                case "json" -> "json";
                case "plain" -> "plain";
                default -> "none";
            };
            case "*" -> "html";
            case "application" -> switch (sub) {
                case "json" -> "json";
                default -> "none";
            };
            default -> "none";
        };
    }

    private static String quote(String value) {
        StringBuilder builder = new StringBuilder(value.length() + 2);
        builder.append('"');
        for (int i = 0; i < value.length(); i++) {
            char character = value.charAt(i);
            if (character == '"' || character == '\\') {
                builder.append('\\');
            }
            builder.append(character);
        }
        builder.append('"');
        return builder.toString();
    }

    private static String html(String requestUrl, Status status, String message) {
        return "<html>\n<head>\n<meta http-equiv=\"Content-Type\" content=\"text/html;charset=ISO-8859-1\"/>\n"
                + "<title>Error " + status.code() + " " + message + "</title>\n</head>\n<body>\n"
                + "<h2>HTTP ERROR " + status.code() + " " + message + "</h2>\n<table>\n"
                + "<tr><th>URI:</th><td>" + requestUrl + "</td></tr>\n"
                + "<tr><th>STATUS:</th><td>" + status.code() + "</td></tr>\n"
                + "<tr><th>MESSAGE:</th><td>" + message + "</td></tr>\n</table>\n"
                + "<hr/>\n\n</body>\n</html>\n";
    }

    private static void write(
            ServerRequest request, ServerResponse response, Status status, String mediaType,
            byte[] body, int length) {
        response.status(status);
        response.header("Cache-Control", CACHE_CONTROL);
        response.header("Content-Type", mediaType);
        response.header("Content-Length", String.valueOf(length));
        WebRequests.send(request, response, body);
    }

}
