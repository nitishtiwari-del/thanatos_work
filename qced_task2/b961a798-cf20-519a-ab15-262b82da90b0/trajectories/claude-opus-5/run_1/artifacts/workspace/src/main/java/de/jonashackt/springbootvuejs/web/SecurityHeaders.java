package de.jonashackt.springbootvuejs.web;

import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;

/**
 * Adds the response headers that protect the API's answers: no caching, no MIME sniffing, no
 * framing and no legacy XSS filtering. Transport security is not advertised, because the API is
 * served over plain HTTP.
 */
@ApplicationScoped
public class SecurityHeaders {

    public void handle(RoutingContext context) {
        context.response()
                .putHeader("X-Content-Type-Options", "nosniff")
                .putHeader("X-XSS-Protection", "0")
                .putHeader("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
                .putHeader("Pragma", "no-cache")
                .putHeader("Expires", "0")
                .putHeader("X-Frame-Options", "DENY");
        context.next();
    }
}
