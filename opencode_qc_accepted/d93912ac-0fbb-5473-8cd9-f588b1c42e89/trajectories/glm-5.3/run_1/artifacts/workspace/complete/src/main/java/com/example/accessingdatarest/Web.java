package com.example.accessingdatarest;

import java.nio.charset.Charset;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.Locale;
import java.util.Set;

import io.vertx.core.MultiMap;
import io.vertx.core.buffer.Buffer;
import io.vertx.core.http.HttpServerResponse;
import io.vertx.core.http.HttpVersion;
import io.vertx.ext.web.RoutingContext;

/**
 * Writes responses in the exact wire format of the original service: an empty reason
 * phrase on the status line, the "Vary" headers of the application's CORS handling,
 * "Content-Length"/"Transfer-Encoding" in their proper place, and a "Date" header.
 */
final class Web {

    static final String VARY_ORIGIN = "Origin";
    static final String VARY_REQUEST_METHOD = "Access-Control-Request-Method";
    static final String VARY_REQUEST_HEADERS = "Access-Control-Request-Headers";

    /**
     * Extensions the original service considers safe; only requests whose path ends in
     * another extension see a "Content-Disposition" header.
     */
    static final Set<String> SAFE_EXTENSIONS = Set.of("txt", "text", "yml", "properties", "csv", "json",
            "xml", "atom", "rss", "png", "jpe", "jpeg", "jpg", "gif", "wbmp", "bmp");

    static final String DISPOSITION = "inline;filename=f.txt";

    /** The charsets the original service can write a body in. */
    static final Set<String> WRITABLE_CHARSETS = Set.of("UTF-8", "UTF-16BE", "UTF-16LE", "US-ASCII");

    private Web() {
    }

    static String dateHeader() {
        return DateTimeFormatter.RFC_1123_DATE_TIME.withZone(ZoneOffset.UTC).format(Instant.now());
    }

    static boolean isHead(RoutingContext ctx) {
        return ctx.request().method().name().equals("HEAD");
    }

    static boolean isHttp10(RoutingContext ctx) {
        return ctx.request().version() == HttpVersion.HTTP_1_0;
    }

    /** The request's Host header, or "localhost:{port}" when it is absent. */
    static String host(RoutingContext ctx) {
        String host = ctx.request().getHeader("Host");
        if (host == null) {
            return "localhost:" + ctx.request().localAddress().port();
        }
        return host.trim();
    }

    /** "http://{host}" — the base of every href, Location and Link the service writes. */
    static String baseUri(RoutingContext ctx) {
        return "http://" + host(ctx);
    }

    static boolean hasContentDisposition(RoutingContext ctx) {
        String uri = Service.pathOf(ctx);
        int dot = uri.lastIndexOf('.');
        if (dot == -1 || dot == uri.length() - 1) {
            return false;
        }
        if (uri.indexOf('/', dot) != -1) {
            return false;
        }
        String extension = uri.substring(dot + 1).toLowerCase(Locale.ROOT);
        return !SAFE_EXTENSIONS.contains(extension);
    }

    /** Starts a routed response: empty reason phrase plus the three "Vary" headers. */
    static void begin(RoutingContext ctx) {
        HttpServerResponse res = ctx.response();
        res.setStatusMessage("");
        // an endpoint and the error handling may both start a response; the headers stay
        if (!res.headers().contains("Vary")) {
            res.headers().add("Vary", VARY_ORIGIN);
            res.headers().add("Vary", VARY_REQUEST_METHOD);
            res.headers().add("Vary", VARY_REQUEST_HEADERS);
        }
    }

    /** Starts a response the original service writes without "Vary" headers. */
    static void beginPlain(RoutingContext ctx) {
        ctx.response().setStatusMessage("");
    }

    /** Adds "Content-Disposition" when the request path requires it. */
    static void disposition(RoutingContext ctx) {
        if (hasContentDisposition(ctx)) {
            ctx.response().headers().add("Content-Disposition", DISPOSITION);
        }
    }

    /**
     * The body the original service writes in the response type's charset, or null when it
     * cannot write in that charset at all.
     */
    static Buffer encode(byte[] body, Media.Type contentType) {
        Charset charset = StandardCharsets.UTF_8;
        if (contentType != null && contentType.parameters.containsKey("charset")) {
            Charset resolved = Charset.forName(contentType.parameters.get("charset"));
            if (!WRITABLE_CHARSETS.contains(resolved.name())) {
                return null;
            }
            charset = resolved;
        }
        return Buffer.buffer(new String(body, StandardCharsets.UTF_8).getBytes(charset));
    }

    /**
     * Sends a body the way the original service does: chunked, "Content-Length: 0" when the
     * body is empty, and no length at all for HEAD requests. The "Transfer-Encoding" header
     * sits between the "Content-Type" and the "Date" of the original responses.
     */
    static void sendBody(RoutingContext ctx, int status, String contentType, Buffer body) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        if (contentType != null) {
            res.putHeader("Content-Type", contentType);
        }
        if (body == null || body.length() == 0 || isHead(ctx)) {
            if (body != null && body.length() == 0 && !isHead(ctx)) {
                res.putHeader("Content-Length", "0");
            }
            res.putHeader("Date", dateHeader());
            res.end();
            return;
        }
        if (isHttp10(ctx)) {
            res.putHeader("Date", dateHeader());
            res.end(body);
            return;
        }
        res.setChunked(true);
        res.headers().remove("Transfer-Encoding");
        res.headers().add("Transfer-Encoding", "chunked");
        res.putHeader("Date", dateHeader());
        res.end(body);
    }

    /** Sends a response without a body: "Content-Length: 0" like the original service. */
    static void sendEmpty(RoutingContext ctx, int status) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        // a 204 carries no body and no length; every other empty response states length zero
        if (!isHead(ctx) && status != 204) {
            res.putHeader("Content-Length", "0");
        }
        res.putHeader("Date", dateHeader());
        res.end();
    }

    /** Sends a HEAD response whose headers mirror the GET response, without a body. */
    static void sendHeadOnly(RoutingContext ctx, int status) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        res.putHeader("Date", dateHeader());
        res.end();
    }

    /** Sends a body with an explicit "Content-Length" (the whitelabel and Tomcat pages). */
    static void sendWithLength(RoutingContext ctx, int status, String contentType, Buffer body) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        if (contentType != null) {
            res.putHeader("Content-Type", contentType);
        }
        res.putHeader("Content-Length", Integer.toString(body.length()));
        res.putHeader("Date", dateHeader());
        res.end(isHead(ctx) ? Buffer.buffer() : body);
    }

    /**
     * Sends a body whose content type and language the caller has already set, with the
     * "Content-Length" and "Date" of the original server's pages.
     */
    static void sendPage(RoutingContext ctx, int status, Buffer body) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        res.putHeader("Content-Length", Integer.toString(body.length()));
        res.putHeader("Date", dateHeader());
        res.end(isHead(ctx) ? Buffer.buffer() : body);
    }

    /** Sends the original service's fallback error page. */
    static void sendWhitelabel(RoutingContext ctx, int status, Buffer page) {
        HttpServerResponse res = ctx.response();
        res.setStatusCode(status);
        res.putHeader("Content-Type", "text/html;charset=UTF-8");
        res.putHeader("Content-Language", "en-US");
        res.putHeader("Content-Length", Integer.toString(page.length()));
        res.putHeader("Date", dateHeader());
        res.end(isHead(ctx) ? Buffer.buffer() : page);
    }

    /** Adds an "Allow" header with the given methods. */
    static void allow(RoutingContext ctx, String methods) {
        ctx.response().putHeader("Allow", methods);
    }

    /** Adds the three "Accept-Patch" types an item resource reports. */
    static void acceptPatch(RoutingContext ctx) {
        MultiMap headers = ctx.response().headers();
        headers.add("Accept-Patch", "application/merge-patch+json");
        headers.add("Accept-Patch", "application/json-patch+json");
        headers.add("Accept-Patch", "application/json");
    }

    /** Adds a "Location" header. */
    static void location(RoutingContext ctx, String value) {
        ctx.response().putHeader("Location", value);
    }

    /** Adds the "Link" header a collection reports, with its self, profile and search. */
    static void link(RoutingContext ctx, String self, String profile, String search) {
        String value = "<" + self + ">;rel=\"self\"";
        if (profile != null) {
            value += ",<" + profile + ">;rel=\"profile\"";
        }
        if (search != null) {
            value += ",<" + search + ">;rel=\"search\"";
        }
        ctx.response().putHeader("Link", value);
    }

    /** Adds the "Link" header an item reports, with its self and person relations. */
    static void itemLink(RoutingContext ctx, String self) {
        ctx.response().putHeader("Link", "<" + self + ">;rel=\"self\",<" + self + ">;rel=\"person\"");
    }
}
