package uk.gov.pay.ledger.web;

import org.springframework.web.method.HandlerMethod;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * All the routes sharing one path template: the resource methods for each HTTP method plus the two
 * synthetic OPTIONS methods the original service's JAX-RS runtime generates for every path.
 */
public class RouteGroup {

    private final PathTemplate template;
    private final List<Route> routes = new ArrayList<>();
    private final Map<String, List<Route>> routesByMethod = new HashMap<>();
    private Route syntheticPlainTextOptions;
    private Route syntheticGenericOptions;

    RouteGroup(PathTemplate template) {
        this.template = template;
    }

    void add(Route route) {
        routes.add(route);
        routesByMethod.computeIfAbsent(route.httpMethod(), key -> new ArrayList<>()).add(route);
    }

    /**
     * Adds the two synthetic OPTIONS methods: one producing text/plain (the allowed methods list)
     * and one producing any media type (an empty entity typed with the client's first acceptable
     * type), in the order the original service's runtime registers them.
     */
    void addSyntheticOptionsRoutes(HandlerMethod handlerMethod) {
        syntheticPlainTextOptions = Route.syntheticOptions(this, true, handlerMethod);
        syntheticGenericOptions = Route.syntheticOptions(this, false, handlerMethod);
        add(syntheticPlainTextOptions);
        add(syntheticGenericOptions);
    }

    PathTemplate getTemplate() {
        return template;
    }

    List<Route> routesFor(String httpMethod) {
        return routesByMethod.getOrDefault(httpMethod, List.of());
    }

    /**
     * The Allow header of a 405 response: the keys of the method-to-routes map of this path, in
     * the order the original service's runtime builds it (resource methods then OPTIONS).
     */
    String notAllowedAllowValue() {
        Map<String, List<Route>> allowMap = new HashMap<>();
        for (Route route : routes) {
            allowMap.putIfAbsent(route.httpMethod(), List.of());
        }
        return String.join(",", allowMap.keySet());
    }

    /**
     * The Allow header of an OPTIONS response: every method of this path plus HEAD when GET is
     * available, in the order the original service's runtime builds the set.
     */
    String optionsAllowValue() {
        Set<String> methods = new HashSet<>();
        for (Route route : routes) {
            methods.add(route.httpMethod());
        }
        if (methods.contains("GET")) {
            methods.add("HEAD");
        }
        return String.join(",", methods);
    }

    /**
     * The entity of the synthetic plain text OPTIONS method: the allowed methods separated by
     * comma and space, as a set renders itself.
     */
    String allowedMethodsString() {
        Set<String> methods = new HashSet<>();
        for (Route route : routes) {
            methods.add(route.httpMethod());
        }
        if (methods.contains("GET")) {
            methods.add("HEAD");
        }
        return String.join(", ", methods);
    }
}
