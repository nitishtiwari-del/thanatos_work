package de.jonashackt.springbootvuejs.web;

import io.vertx.ext.web.Router;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.enterprise.event.Observes;
import jakarta.inject.Inject;

/**
 * Puts the request handling of the API together: every request passes the firewall, is given
 * the security response headers, is checked for cross-origin and for credentials and is finally
 * routed to an endpoint.
 *
 * <p>The order of the stages is the order the API has always applied them in, and it is visible
 * in the answers: a rejected request line never carries the security headers, a preflight is
 * answered before the credentials are looked at, and the secured endpoint is challenged before
 * the request method is checked.
 */
@ApplicationScoped
public class HttpPipeline {

    private static final int FIREWALL = 10;
    private static final int SECURITY_HEADERS = 20;
    private static final int CROSS_ORIGIN = 30;
    private static final int AUTHENTICATION = 40;
    private static final int ROUTING = 50;

    private final RequestFirewall firewall;
    private final SecurityHeaders securityHeaders;
    private final CrossOriginRequests crossOriginRequests;
    private final HttpBasicAuthentication authentication;
    private final ApiRoutes routes;

    @Inject
    HttpPipeline(RequestFirewall firewall, SecurityHeaders securityHeaders,
            CrossOriginRequests crossOriginRequests, HttpBasicAuthentication authentication, ApiRoutes routes) {
        this.firewall = firewall;
        this.securityHeaders = securityHeaders;
        this.crossOriginRequests = crossOriginRequests;
        this.authentication = authentication;
        this.routes = routes;
    }

    void setUp(@Observes Router router) {
        router.route().order(FIREWALL).handler(firewall::handle);
        router.route().order(SECURITY_HEADERS).handler(securityHeaders::handle);
        router.route().order(CROSS_ORIGIN).handler(crossOriginRequests::handle);
        router.route().order(AUTHENTICATION).handler(authentication::handle);
        // the endpoints read from the database, which must not happen on an event loop thread
        router.route().order(ROUTING).blockingHandler(routes::dispatch, false);
    }
}
