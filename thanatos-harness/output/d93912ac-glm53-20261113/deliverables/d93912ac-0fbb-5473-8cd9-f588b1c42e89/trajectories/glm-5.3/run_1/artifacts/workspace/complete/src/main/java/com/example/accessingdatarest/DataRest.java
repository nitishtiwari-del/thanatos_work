package com.example.accessingdatarest;

import java.util.List;

import io.vertx.core.buffer.Buffer;
import io.vertx.core.http.HttpVersion;
import io.vertx.ext.web.Router;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.enterprise.event.Observes;

/**
 * The entry point of the service: it accepts every request the original server routes,
 * refuses the ones it never routes, and hands the rest to the endpoints.
 */
@ApplicationScoped
public class DataRest {

    private static final String ALLOWED_TRACE_METHODS = "HEAD, DELETE, POST, GET, OPTIONS, PUT";
    private static final String OPTIONS_ALL = "GET, HEAD, POST, PUT, DELETE, OPTIONS";

    @jakarta.inject.Inject
    Service service;

    void init(@Observes Router router) {
        // a failure handler reached before the ones the platform registers: the requests
        // the router refuses to route are failures, and this handler answers them first
        router.route().failureHandler(this::unrouted);
        // the body limit the original server has: none, whatever a request declares it carries
        io.vertx.ext.web.handler.BodyHandler bodies = io.vertx.ext.web.handler.BodyHandler.create(false);
        bodies.setBodyLimit(-1);
        router.route().handler(bodies);
        router.route().blockingHandler(this::handle, false);
    }

    /**
     * Answers the requests the router refuses to route the way the original server's
     * HTTP layer does; every other failure continues to the platform's handlers.
     */
    private void unrouted(RoutingContext ctx) {
        String method = ctx.request().method().name();
        String uri = ctx.request().uri();
        boolean missingHost = ctx.request().version() == HttpVersion.HTTP_1_1
                && ctx.request().getHeader("Host") == null;
        boolean asterisk = uri != null && uri.equals("*");
        if (!method.equals("CONNECT") && !asterisk && !missingHost && ctx.statusCode() != 400) {
            ctx.next();
            return;
        }
        Web.beginPlain(ctx);
        if (method.equals("CONNECT")) {
            tomcatPage(ctx, 501, Errors.REASONS_501);
            return;
        }
        if (asterisk && method.equals("OPTIONS")) {
            Web.allow(ctx, OPTIONS_ALL);
            Web.sendEmpty(ctx, 200);
            return;
        }
        // the original server reads the asterisk form and the addresses it cannot parse
        // as plain bad requests
        tomcatPage(ctx, 400, Errors.REASONS_400);
    }

    /**
     * True when the request's head is larger than the original server reads, or carries
     * more headers than it accepts.
     */
    private static boolean headTooLarge(RoutingContext ctx) {
        io.vertx.core.http.HttpServerRequest request = ctx.request();
        int head = request.method().name().length() + 1 + request.uri().length() + 11;
        int headers = 0;
        for (java.util.Map.Entry<String, String> header : request.headers()) {
            headers++;
            head += header.getKey().length() + header.getValue().length() + 4;
        }
        return headers > 100 || head > 8192;
    }

    private void tomcatPage(RoutingContext ctx, int status, String reason) {
        ctx.response().putHeader("Content-Type", "text/html;charset=utf-8");
        ctx.response().putHeader("Content-Language", "en");
        Web.sendPage(ctx, status, Errors.tomcatPage(status, reason));
    }

    private void handle(RoutingContext ctx) {
        try {
            dispatch(ctx);
        } catch (Exception ex) {
            ex.printStackTrace();
            Web.begin(ctx);
            Web.sendEmpty(ctx, 500);
        }
    }

    private void dispatch(RoutingContext ctx) {
        String method = ctx.request().method().name();
        if (ctx.request().version() == null) {
            // the original server answers a protocol version it does not speak itself
            Web.beginPlain(ctx);
            tomcatPage(ctx, 505, Errors.REASONS_505);
            return;
        }
        if (headTooLarge(ctx)) {
            // the original server reads a head of at most eight kilobytes and a
            // hundred headers, and refuses one that carries more
            Web.beginPlain(ctx);
            tomcatPage(ctx, 400, Errors.REASONS_400);
            return;
        }
        if (method.equals("TRACE")) {
            Web.beginPlain(ctx);
            Web.allow(ctx, ALLOWED_TRACE_METHODS);
            Web.sendEmpty(ctx, 405);
            return;
        }
        if (method.equals("CONNECT")) {
            Web.beginPlain(ctx);
            tomcatPage(ctx, 501, Errors.REASONS_501);
            return;
        }
        if (ctx.request().version() == HttpVersion.HTTP_1_1 && ctx.request().getHeader("Host") == null) {
            Web.beginPlain(ctx);
            tomcatPage(ctx, 400, Errors.REASONS_400);
            return;
        }
        if (method.equals("OPTIONS") && ctx.request().uri().equals("*")) {
            Web.beginPlain(ctx);
            Web.allow(ctx, OPTIONS_ALL);
            Web.sendEmpty(ctx, 200);
            return;
        }

        List<Media.Type> accept;
        try {
            accept = Media.parseTypes(ctx.request().getHeader("Accept"));
        } catch (Media.InvalidHeaderException ex) {
            Web.beginPlain(ctx);
            if (method.equals("OPTIONS")) {
                Web.allow(ctx, Errors.allowAllWithTrace());
            }
            Web.sendEmpty(ctx, 500);
            return;
        }

        if (method.equals("OPTIONS") && isPreflight(ctx.request())) {
            Web.begin(ctx);
            Web.sendBody(ctx, 403, null, Buffer.buffer("Invalid CORS request"));
            return;
        }

        service.serve(ctx, accept);
    }

    private boolean isPreflight(io.vertx.core.http.HttpServerRequest request) {
        return request.getHeader("Origin") != null
                && request.getHeader("Access-Control-Request-Method") != null;
    }
}
