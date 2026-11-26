package de.jonashackt.springbootvuejs.web;

import io.vertx.core.http.HttpHeaders;
import io.vertx.core.http.HttpMethod;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Renders the error responses of the API: a JSON error document, the error page or no body at
 * all, depending on what the request accepts.
 *
 * <p>The error page is preferred over the JSON document as soon as {@code text/html} is asked
 * for by name or by a {@code text/*} range, while a request that accepts anything is answered
 * with the JSON document.
 */
@ApplicationScoped
public class ErrorResponses {

    /** The error page of the HTTP layer, which answers a request it refuses to hand on. */
    private static final String HTTP_LAYER_PAGE = "<!doctype html><html lang=\"en\"><head>"
            + "<title>HTTP Status %1$d \u2013 %2$s</title>"
            + "<style type=\"text/css\">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b "
            + "{color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} "
            + "h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line "
            + "{height:1px;background-color:#525D76;border:none;}</style></head><body>"
            + "<h1>HTTP Status %1$d \u2013 %2$s</h1></body></html>";

    private static final String ERROR_PAGE = "<html><body><h1>Whitelabel Error Page</h1>"
            + "<p>This application has no explicit mapping for /error, so you are seeing this as a fallback.</p>"
            + "<div id='created'>%s</div><div>There was an unexpected error (type=%s, status=%d).</div>"
            + "</body></html>";

    private static final DateTimeFormatter TIMESTAMP =
            DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS'+00:00'").withZone(ZoneOffset.UTC);

    private static final DateTimeFormatter PAGE_DATE =
            DateTimeFormatter.ofPattern("EEE MMM dd HH:mm:ss 'UTC' yyyy", Locale.US).withZone(ZoneOffset.UTC);

    /** The status of a request that was dispatched to the error endpoint without an error. */
    private static final int NO_ERROR_STATUS = 999;

    /**
     * The methods reported for an {@code OPTIONS} request that ends in an error instead of in an
     * endpoint - the error page and the empty answer leave room for the header, the JSON document
     * does not.
     */
    private static final String METHODS_OF_THE_HTTP_LAYER = "GET, HEAD, POST, PUT, DELETE, OPTIONS, TRACE, PATCH";

    private final Json json;

    @Inject
    ErrorResponses(Json json) {
        this.json = json;
    }

    /** Answers an error status with the error document, the error page or no body. */
    public void send(RoutingContext context, int status) {
        Map<String, Object> document = new LinkedHashMap<>();
        document.put("timestamp", TIMESTAMP.format(Instant.now()));
        document.put("status", status);
        document.put("error", Statuses.reason(status));
        document.put("path", context.request().path());
        send(context, status, document, Statuses.reason(status), status);
    }

    /** Answers the error endpoint itself, which has no error information to report. */
    void sendNoError(RoutingContext context) {
        Map<String, Object> document = new LinkedHashMap<>();
        document.put("timestamp", TIMESTAMP.format(Instant.now()));
        document.put("status", NO_ERROR_STATUS);
        document.put("error", "None");
        send(context, 500, document, "None", NO_ERROR_STATUS);
    }

    /**
     * Answers an error status of a request that never reaches an endpoint. Such an answer cannot
     * be rendered when the request announces a body that cannot be read, so those requests are
     * answered with the error page of the HTTP layer.
     */
    void sendBeforeRouting(RoutingContext context, int status) {
        if (RequestBodies.announcesUnreadableMultipart(context.request())) {
            sendHttpLayerPage(context, status);
        } else {
            send(context, status);
        }
    }

    /**
     * Answers with the error page of the HTTP layer, which negotiates nothing - the answer to a
     * request the HTTP layer refuses to hand on to the application.
     */
    void sendHttpLayerPage(RoutingContext context, int status) {
        context.response().putHeader(HttpHeaders.CONTENT_LANGUAGE, "en");
        Responses.write(context, status, MediaRange.parse("text/html;charset=utf-8"),
                HTTP_LAYER_PAGE.formatted(status, Statuses.reason(status)).getBytes(StandardCharsets.UTF_8));
    }

    /** Answers a status without any body, as the health endpoint does for unknown components. */
    void sendEmpty(RoutingContext context, int status) {
        Responses.write(context, status, null, new byte[0]);
    }

    private void reportMethodsOfAnOptionsRequest(RoutingContext context) {
        if (context.request().method() == HttpMethod.OPTIONS
                && !context.response().headers().contains(HttpHeaders.ALLOW)) {
            context.response().putHeader(HttpHeaders.ALLOW, METHODS_OF_THE_HTTP_LAYER);
        }
    }

    /** Answers {@code 405} and reports the methods the endpoint does accept. */
    void sendMethodNotAllowed(RoutingContext context, String allowedMethods) {
        context.response().putHeader(HttpHeaders.ALLOW, allowedMethods);
        send(context, 405);
    }

    private void send(RoutingContext context, int status, Map<String, Object> document, String reason,
            int reportedStatus) {
        List<MediaRange> accepted = ContentNegotiation.accepted(context);
        if (accepted == null) {
            reportMethodsOfAnOptionsRequest(context);
            sendEmpty(context, status);
            return;
        }
        if (prefersErrorPage(accepted)) {
            String page = ERROR_PAGE.formatted(PAGE_DATE.format(Instant.now()), reason, reportedStatus);
            reportMethodsOfAnOptionsRequest(context);
            context.response().putHeader(HttpHeaders.CONTENT_LANGUAGE, "en-US");
            Responses.write(context, status, MediaRange.TEXT_HTML.withCharsetIfAbsent("UTF-8"),
                    page.getBytes(StandardCharsets.UTF_8));
            return;
        }
        MediaRange contentType = ContentNegotiation.select(accepted, ContentNegotiation.JSON);
        if (contentType == null || !contentType.hasWritableJsonCharset()) {
            reportMethodsOfAnOptionsRequest(context);
            sendEmpty(context, status);
            return;
        }
        Responses.write(context, status, contentType,
                json.write(document, contentType.charsetOrDefault(StandardCharsets.UTF_8)));
    }

    /**
     * Whether the error page is preferred over the JSON error document: it is, as soon as a media
     * type that covers {@code text/html} is at least as acceptable as a media type that covers
     * everything.
     */
    private boolean prefersErrorPage(List<MediaRange> accepted) {
        if (accepted.stream().noneMatch(acceptable -> acceptable.isCompatibleWith(MediaRange.TEXT_HTML))) {
            return false;
        }
        for (MediaRange acceptable : MediaRange.byQuality(accepted)) {
            if (acceptable.equalsTypeAndSubtype(MediaRange.ALL)) {
                return false;
            }
            if (acceptable.includes(MediaRange.TEXT_HTML)) {
                return true;
            }
        }
        return false;
    }
}
