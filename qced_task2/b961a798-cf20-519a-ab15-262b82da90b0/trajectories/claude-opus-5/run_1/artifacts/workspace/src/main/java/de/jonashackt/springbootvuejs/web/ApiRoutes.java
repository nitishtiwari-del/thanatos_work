package de.jonashackt.springbootvuejs.web;

import de.jonashackt.springbootvuejs.controller.BackendController;
import de.jonashackt.springbootvuejs.exception.UserNotFoundException;
import io.vertx.core.http.HttpHeaders;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.ArrayList;
import java.util.List;

/**
 * The paths the API answers and the methods they answer them with.
 *
 * <p>A path is matched segment by segment, so neither a trailing slash nor a file extension nor
 * a different spelling reaches an endpoint. A known path answers {@code OPTIONS} with the
 * methods it serves and every other method it does not serve with {@code 405}; an unknown path
 * is answered with {@code 404}.
 */
@ApplicationScoped
public class ApiRoutes {

    private static final Logger LOG = LoggerFactory.getLogger(ApiRoutes.class);

    /** Methods a route without any method restriction serves. */
    private static final List<String> ALL_METHODS = List.of("GET", "HEAD", "POST", "PUT", "PATCH", "DELETE");

    /** Methods a cross-origin request may use on a route without any method restriction. */
    private static final List<String> DEFAULT_CROSS_ORIGIN_METHODS = List.of("GET", "HEAD", "POST");

    private final List<Route> routes;
    private final ErrorResponses errorResponses;

    @Inject
    ApiRoutes(BackendController backendController, ManagementEndpoints managementEndpoints,
            ErrorResponses errorResponses) {
        this.errorResponses = errorResponses;
        this.routes = List.of(
                new Route("/api/hello", null, true,
                        (context, variables) -> backendController.sayHello(context)),
                new Route("/api/user/{lastName}/{firstName}", List.of("POST"), true,
                        (context, variables) -> backendController.addNewUser(context, variables.get(0), variables.get(1))),
                new Route("/api/user/{id}", List.of("GET"), true,
                        (context, variables) -> backendController.getUserById(context, variables.get(0))),
                new Route("/api/secured", List.of("GET"), true,
                        (context, variables) -> backendController.getSecured(context)),
                new Route(ManagementEndpoints.BASE_PATH, List.of("GET"), false,
                        (context, variables) -> managementEndpoints.links(context)),
                new Route(ManagementEndpoints.HEALTH_PATH, List.of("GET"), false,
                        (context, variables) -> managementEndpoints.health(context)),
                new Route(ManagementEndpoints.HEALTH_PATH + "/**", List.of("GET"), false,
                        (context, variables) -> managementEndpoints.healthComponent(context, variables.get(0))),
                new Route("/error", null, false,
                        (context, variables) -> errorResponses.sendNoError(context)));
    }

    /** Answers a request with the endpoint of its path, or with the status that path deserves. */
    public void dispatch(RoutingContext context) {
        if (RequestBodies.announcesUnreadableMultipart(context.request())) {
            errorResponses.send(context, 500);
            return;
        }
        String path = RequestPaths.decodedPath(context);
        String method = context.request().method().name();
        for (Route route : routes) {
            List<String> variables = route.match(path);
            if (variables == null) {
                continue;
            }
            if (method.equals("OPTIONS")) {
                context.response().putHeader(HttpHeaders.ALLOW, route.optionsAllowHeader()).setStatusCode(200).end();
                return;
            }
            if (!route.serves(method)) {
                errorResponses.sendMethodNotAllowed(context, String.join(",", route.servedMethods()));
                return;
            }
            answer(context, route, variables);
            return;
        }
        errorResponses.send(context, 404);
    }

    private void answer(RoutingContext context, Route route, List<String> variables) {
        try {
            route.endpoint().handle(context, variables);
        } catch (PathVariables.PathVariableException noNumber) {
            errorResponses.send(context, 400);
        } catch (UserNotFoundException unknownUser) {
            errorResponses.send(context, 404);
        } catch (RuntimeException failure) {
            LOG.error("Request to " + context.request().path() + " failed", failure);
            errorResponses.send(context, 500);
        }
    }

    /**
     * The methods a cross-origin request may use on the given path, or {@code null} if the path
     * has no endpoint that accepts cross-origin requests with the given method.
     */
    List<String> crossOriginMethods(String path, String method, boolean preflight) {
        for (Route route : routes) {
            if (route.match(path) == null) {
                continue;
            }
            if (!route.crossOrigin() || !route.isReachedBy(method, preflight)) {
                return null;
            }
            return route.crossOriginMethods();
        }
        return null;
    }

    /** An endpoint of the API. */
    private interface Endpoint {
        void handle(RoutingContext context, List<String> pathVariables);
    }

    /**
     * One path of the API.
     *
     * @param pattern       the path, with {@code {variable}} segments and a trailing {@code /**}
     *                      for a path that continues
     * @param methods       the methods the path serves, or {@code null} if it serves all of them
     * @param crossOrigin   whether the path accepts cross-origin requests
     */
    private record Route(String pattern, List<String> methods, boolean crossOrigin, Endpoint endpoint) {

        /** The values of the path variables, or {@code null} if the path does not match. */
        List<String> match(String path) {
            String[] expected = pattern.substring(1).split("/", -1);
            String[] actual = path.substring(1).split("/", -1);
            boolean openEnded = expected[expected.length - 1].equals("**");
            if (openEnded ? actual.length < expected.length : actual.length != expected.length) {
                return null;
            }
            List<String> variables = new ArrayList<>();
            for (int i = 0; i < expected.length; i++) {
                String segment = expected[i];
                if (segment.equals("**")) {
                    variables.add(String.join("/", List.of(actual).subList(i, actual.length)));
                } else if (segment.startsWith("{") && segment.endsWith("}")) {
                    if (actual[i].isEmpty()) {
                        return null;
                    }
                    variables.add(actual[i]);
                } else if (!segment.equals(actual[i])) {
                    return null;
                }
            }
            return variables;
        }

        boolean serves(String method) {
            return servedMethods().contains(method) || (method.equals("HEAD") && servedMethods().contains("GET"));
        }

        List<String> servedMethods() {
            return methods == null ? ALL_METHODS : methods;
        }

        /**
         * Whether a cross-origin request with the given method reaches this route - a path
         * without method restrictions serves every method of a preflight, but answers
         * {@code OPTIONS} itself.
         */
        boolean isReachedBy(String method, boolean preflight) {
            if (methods == null) {
                return preflight || !method.equals("OPTIONS");
            }
            return serves(method);
        }

        List<String> crossOriginMethods() {
            return methods == null ? DEFAULT_CROSS_ORIGIN_METHODS : methods;
        }

        /** The {@code Allow} header of an {@code OPTIONS} request. */
        String optionsAllowHeader() {
            List<String> allowed = new ArrayList<>(servedMethods());
            if (allowed.contains("GET") && !allowed.contains("HEAD")) {
                allowed.add("HEAD");
            }
            allowed.add("OPTIONS");
            return String.join(",", allowed);
        }
    }
}
