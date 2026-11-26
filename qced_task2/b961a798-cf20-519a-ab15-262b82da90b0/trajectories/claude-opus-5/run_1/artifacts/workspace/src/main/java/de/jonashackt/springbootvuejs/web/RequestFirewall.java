package de.jonashackt.springbootvuejs.web;

import io.vertx.core.MultiMap;
import io.vertx.core.http.HttpHeaders;
import io.vertx.core.http.HttpMethod;
import io.vertx.core.http.HttpServerRequest;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/**
 * Rejects requests before they are routed, the way the API has always rejected them.
 *
 * <p>Two kinds of rejection are told apart, because the API answers them differently: a request
 * the HTTP layer refuses to accept at all - because it is larger than it reads, because its
 * method is none it implements or because its target is encoded in a way it does not allow - is
 * answered with the error page of the HTTP layer, while a path that is merely suspiciously
 * encoded or segmented is answered with the usual error response for status 400.
 */
@ApplicationScoped
public class RequestFirewall {

    private static final Set<HttpMethod> ALLOWED_METHODS = Set.of(
            HttpMethod.GET, HttpMethod.HEAD, HttpMethod.POST, HttpMethod.PUT,
            HttpMethod.PATCH, HttpMethod.DELETE, HttpMethod.OPTIONS);

    /** The size of the request line and the headers together the HTTP layer accepts. */
    private static final int MAX_HEADER_BLOCK_SIZE = 8192;

    /** The number of headers the HTTP layer accepts. */
    private static final int MAX_HEADER_COUNT = 100;

    /** The methods the HTTP layer reports when it refuses a {@code TRACE} request. */
    private static final String TRACE_ALLOWED_METHODS = "HEAD, DELETE, POST, GET, OPTIONS, PUT";

    /** Characters that may not appear in a request target. */
    private static final String FORBIDDEN_TARGET_CHARACTERS = "\"#<>\\^`{|}";

    /** Escapes a path may not contain, because they hide a separator or a control character. */
    private static final List<String> FORBIDDEN_ESCAPES = List.of("%2f", "%5c", "%00");

    /** Escapes and separators the API refuses in a path, even though they are well-formed. */
    private static final List<String> SUSPICIOUS_IN_PATH =
            List.of(";", "%3b", "%2e", "%25", "//", "%0a", "%0d");

    private final ErrorResponses errorResponses;

    @Inject
    RequestFirewall(ErrorResponses errorResponses) {
        this.errorResponses = errorResponses;
    }

    public void handle(RoutingContext context) {
        if (isTooLarge(context.request()) || hasUnnamedHeader(context.request())) {
            rejectRequestLine(context);
            return;
        }
        HttpMethod method = context.request().method();
        if (method == HttpMethod.CONNECT) {
            errorResponses.sendHttpLayerPage(context, 501);
            return;
        }
        if (method == HttpMethod.TRACE) {
            context.response().putHeader(HttpHeaders.ALLOW, TRACE_ALLOWED_METHODS);
            context.response().setStatusCode(400).end();
            return;
        }
        if (!ALLOWED_METHODS.contains(method)) {
            context.response().setStatusCode(400).end();
            return;
        }
        if (context.request().headers().getAll(HttpHeaders.HOST).size() > 1) {
            rejectRequestLine(context);
            return;
        }
        String rawPath = RequestPaths.rawPath(context);
        if (hasForbiddenCharacter(context.request().uri()) || hasForbiddenEscape(rawPath)) {
            rejectRequestLine(context);
            return;
        }
        String decodedPath;
        try {
            decodedPath = RequestPaths.normalize(RequestPaths.decode(rawPath));
        } catch (IllegalArgumentException unusable) {
            rejectRequestLine(context);
            return;
        }

        if (isSuspicious(rawPath)) {
            errorResponses.sendBeforeRouting(context, 400);
            return;
        }

        RequestPaths.storeDecodedPath(context, decodedPath);
        context.next();
    }

    /** Whether the request line and the headers together are more than the HTTP layer reads. */
    private boolean isTooLarge(HttpServerRequest request) {
        MultiMap headers = request.headers();
        if (headers.size() > MAX_HEADER_COUNT) {
            return true;
        }
        // the request line, every header and the empty line that ends them, each with its CRLF
        int size = request.method().name().length() + request.uri().length() + "HTTP/1.1".length()
                + "  \r\n".length() + "\r\n".length();
        for (Map.Entry<String, String> header : headers) {
            size += header.getKey().length() + header.getValue().length() + ": \r\n".length();
        }
        return size > MAX_HEADER_BLOCK_SIZE;
    }

    private boolean hasUnnamedHeader(HttpServerRequest request) {
        for (Map.Entry<String, String> header : request.headers()) {
            if (header.getKey().isEmpty()) {
                return true;
            }
        }
        return false;
    }

    private boolean hasForbiddenCharacter(String requestTarget) {
        for (int i = 0; i < requestTarget.length(); i++) {
            char character = requestTarget.charAt(i);
            if (character <= ' ' || character >= 127 || FORBIDDEN_TARGET_CHARACTERS.indexOf(character) != -1) {
                return true;
            }
        }
        return false;
    }

    private boolean hasForbiddenEscape(String rawPath) {
        String path = rawPath.toLowerCase(Locale.ROOT);
        for (int i = path.indexOf('%'); i != -1; i = path.indexOf('%', i + 1)) {
            if (i + 2 >= path.length()
                    || Character.digit(path.charAt(i + 1), 16) == -1
                    || Character.digit(path.charAt(i + 2), 16) == -1) {
                return true;
            }
            if (FORBIDDEN_ESCAPES.contains(path.substring(i, i + 3))) {
                return true;
            }
        }
        return false;
    }

    private boolean isSuspicious(String rawPath) {
        String path = rawPath.toLowerCase(Locale.ROOT);
        for (String forbidden : SUSPICIOUS_IN_PATH) {
            if (path.contains(forbidden)) {
                return true;
            }
        }
        for (String segment : rawPath.split("/", -1)) {
            if (segment.equals(".") || segment.equals("..")) {
                return true;
            }
        }
        return false;
    }

    private void rejectRequestLine(RoutingContext context) {
        errorResponses.sendHttpLayerPage(context, 400);
    }
}
