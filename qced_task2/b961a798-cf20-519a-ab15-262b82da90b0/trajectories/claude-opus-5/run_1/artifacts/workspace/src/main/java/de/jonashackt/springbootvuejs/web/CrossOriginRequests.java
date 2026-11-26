package de.jonashackt.springbootvuejs.web;

import io.vertx.core.buffer.Buffer;
import io.vertx.core.http.HttpMethod;
import io.vertx.core.http.HttpServerRequest;
import io.vertx.core.http.HttpServerResponse;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Answers cross-origin requests the way the API has always answered them: the API endpoints
 * accept any origin for the methods they serve, preflights are answered without ever reaching
 * an endpoint, and anything else is an invalid CORS request.
 *
 * <p>Requests from the API's own origin are no cross-origin requests at all, but a preflight
 * is still answered right away - that is what makes a preflight from the own origin an empty
 * {@code 200} on every path.
 */
@ApplicationScoped
public class CrossOriginRequests {

    private static final String ORIGIN = "Origin";
    private static final String REQUEST_METHOD = "Access-Control-Request-Method";
    private static final String REQUEST_HEADERS = "Access-Control-Request-Headers";
    private static final String ALLOW_ORIGIN = "Access-Control-Allow-Origin";
    private static final String ALLOW_METHODS = "Access-Control-Allow-Methods";
    private static final String ALLOW_HEADERS = "Access-Control-Allow-Headers";
    private static final String MAX_AGE = "Access-Control-Max-Age";

    private static final String INVALID_REQUEST = "Invalid CORS request";
    private static final String PREFLIGHT_MAX_AGE = "1800";

    private final ApiRoutes routes;

    @Inject
    CrossOriginRequests(ApiRoutes routes) {
        this.routes = routes;
    }

    public void handle(RoutingContext context) {
        HttpServerRequest request = context.request();
        HttpServerResponse response = context.response();
        response.headers().add("Vary", ORIGIN).add("Vary", REQUEST_METHOD).add("Vary", REQUEST_HEADERS);

        String origin = request.getHeader(ORIGIN);
        if (origin == null) {
            context.next();
            return;
        }
        boolean preflight = request.method() == HttpMethod.OPTIONS && request.getHeader(REQUEST_METHOD) != null;
        Origin requestOrigin;
        try {
            requestOrigin = Origin.parse(origin);
        } catch (IllegalArgumentException malformed) {
            reject(context);
            return;
        }
        if (requestOrigin.isOwnOriginOf(request)) {
            if (preflight) {
                response.setStatusCode(200).end();
            } else {
                context.next();
            }
            return;
        }

        String method = preflight ? request.getHeader(REQUEST_METHOD) : request.method().name();
        List<String> allowedMethods = routes.crossOriginMethods(RequestPaths.decodedPath(context), method, preflight);
        if (allowedMethods == null) {
            if (preflight) {
                reject(context);
            } else {
                context.next();
            }
            return;
        }
        if (origin.isBlank() || !allowedMethods.contains(method)) {
            reject(context);
            return;
        }

        response.putHeader(ALLOW_ORIGIN, "*");
        if (!preflight) {
            context.next();
            return;
        }
        response.putHeader(ALLOW_METHODS, String.join(",", allowedMethods));
        List<String> requestedHeaders = requestedHeaders(request.headers().getAll(REQUEST_HEADERS));
        if (!requestedHeaders.isEmpty()) {
            response.putHeader(ALLOW_HEADERS, String.join(", ", requestedHeaders));
        }
        response.putHeader(MAX_AGE, PREFLIGHT_MAX_AGE);
        response.setStatusCode(200).end();
    }

    private void reject(RoutingContext context) {
        HttpServerResponse response = context.response().setStatusCode(403);
        if (context.request().method() == HttpMethod.HEAD) {
            response.end();
        } else {
            response.end(Buffer.buffer(INVALID_REQUEST.getBytes(StandardCharsets.UTF_8)));
        }
    }

    private List<String> requestedHeaders(List<String> headerValues) {
        List<String> headers = new ArrayList<>();
        for (String headerValue : headerValues) {
            for (String requested : headerValue.split(",")) {
                String name = requested.trim();
                if (!name.isEmpty()) {
                    headers.add(name);
                }
            }
        }
        return headers;
    }

    /** The scheme, host and port of an {@code Origin} header. */
    private record Origin(String scheme, String host, int port) {

        private static final Pattern SCHEME = Pattern.compile("([a-zA-Z][a-zA-Z0-9+\\-.]*):(.*)", Pattern.DOTALL);
        private static final Pattern AUTHORITY =
                Pattern.compile("(?:[^@/?#]*@)?(\\[[0-9A-Fa-f:.]+]|[A-Za-z0-9\\-._~%!$&'()*+,;=]*)(?::(\\d*))?");

        /**
         * @throws IllegalArgumentException if the origin has an authority that is not a host
         */
        static Origin parse(String origin) {
            String scheme = null;
            String rest = origin;
            Matcher withScheme = SCHEME.matcher(origin);
            if (withScheme.matches()) {
                scheme = withScheme.group(1).toLowerCase(Locale.ROOT);
                rest = withScheme.group(2);
            }
            if (!rest.startsWith("//")) {
                return new Origin(scheme, null, -1);
            }
            String authority = rest.substring(2);
            int end = indexOfAny(authority, "/?#");
            if (end != -1) {
                authority = authority.substring(0, end);
            }
            Matcher host = AUTHORITY.matcher(authority);
            if (!host.matches()) {
                throw new IllegalArgumentException("Bad authority in origin " + origin);
            }
            String port = host.group(2);
            return new Origin(scheme, host.group(1), port == null || port.isEmpty() ? -1 : Integer.parseInt(port));
        }

        /** Whether this origin is the origin the request itself was sent to. */
        boolean isOwnOriginOf(HttpServerRequest request) {
            String requestScheme = request.isSSL() ? "https" : "http";
            String authority = request.getHeader("Host");
            String requestHost = authority;
            int requestPort = -1;
            int colon = authority == null ? -1 : authority.lastIndexOf(':');
            if (colon != -1 && authority.indexOf(']') < colon) {
                requestHost = authority.substring(0, colon);
                try {
                    requestPort = Integer.parseInt(authority.substring(colon + 1));
                } catch (NumberFormatException notAPort) {
                    requestPort = -1;
                }
            }
            return requestScheme.equals(scheme)
                    && requestHost != null && requestHost.equals(host)
                    && effectivePort(requestScheme, requestPort) == effectivePort(scheme, port);
        }

        private static int effectivePort(String scheme, int port) {
            if (port != -1) {
                return port;
            }
            return switch (scheme == null ? "" : scheme) {
                case "http", "ws" -> 80;
                case "https", "wss" -> 443;
                default -> -1;
            };
        }

        private static int indexOfAny(String value, String characters) {
            for (int i = 0; i < value.length(); i++) {
                if (characters.indexOf(value.charAt(i)) != -1) {
                    return i;
                }
            }
            return -1;
        }
    }
}
