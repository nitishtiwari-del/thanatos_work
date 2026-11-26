package de.jonashackt.springbootvuejs.web;

import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.util.LinkedHashMap;
import java.util.Map;

/** The management endpoints below {@code /actuator}: the endpoint index and the health check. */
@ApplicationScoped
public class ManagementEndpoints {

    static final String BASE_PATH = "/actuator";
    static final String HEALTH_PATH = BASE_PATH + "/health";

    private final Responses responses;
    private final ErrorResponses errorResponses;

    @Inject
    ManagementEndpoints(Responses responses, ErrorResponses errorResponses) {
        this.responses = responses;
        this.errorResponses = errorResponses;
    }

    /** Lists the exposed management endpoints. */
    public void links(RoutingContext context) {
        String authority = context.request().getHeader("Host");
        String base = "http://" + (authority != null ? authority
                : "localhost:" + context.request().localAddress().port());
        Map<String, Object> links = new LinkedHashMap<>();
        links.put("self", link(base + BASE_PATH, false));
        links.put("health", link(base + HEALTH_PATH, false));
        links.put("health-path", link(base + HEALTH_PATH + "/{*path}", true));
        responses.management(context, Map.of("_links", links));
    }

    /** Reports the health of the application. */
    public void health(RoutingContext context) {
        responses.management(context, Map.of("status", "UP"));
    }

    /**
     * Reports the health of a single component - of which there is none, so every component but
     * the empty one below {@code /actuator/health/} is unknown.
     */
    public void healthComponent(RoutingContext context, String component) {
        if (component.isEmpty()) {
            health(context);
            return;
        }
        if (ContentNegotiation.select(ContentNegotiation.accepted(context), ContentNegotiation.MANAGEMENT) == null) {
            errorResponses.send(context, 406);
            return;
        }
        errorResponses.sendEmpty(context, 404);
    }

    private Map<String, Object> link(String href, boolean templated) {
        Map<String, Object> link = new LinkedHashMap<>();
        link.put("href", href);
        link.put("templated", templated);
        return link;
    }
}
