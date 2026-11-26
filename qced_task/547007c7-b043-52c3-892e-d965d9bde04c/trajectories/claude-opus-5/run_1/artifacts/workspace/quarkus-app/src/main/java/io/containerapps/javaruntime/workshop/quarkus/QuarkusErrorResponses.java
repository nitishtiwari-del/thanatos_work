package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.context.annotation.Replaces;
import io.micronaut.http.HttpHeaders;
import io.micronaut.http.HttpMethod;
import io.micronaut.http.HttpRequest;
import io.micronaut.http.HttpResponse;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MediaType;
import io.micronaut.http.MutableHttpResponse;
import io.micronaut.http.server.exceptions.response.ErrorContext;
import io.micronaut.http.server.exceptions.response.ErrorResponseProcessor;
import io.micronaut.web.router.Router;
import io.micronaut.web.router.UriRouteMatch;
import jakarta.inject.Singleton;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.atomic.AtomicLong;
import java.util.stream.Collectors;
import java.util.stream.Stream;

/**
 * Builds every error response of the application.
 * <p>
 * A request no resource of the application answers is reported by the server with its page, a
 * request a resource rejects is answered without a body, and a request that fails is answered with
 * the identifier its failure is reported under. The methods a path allows are derived from the
 * routes of the application, and an {@code OPTIONS} request is answered with them instead of being
 * rejected.
 */
@Singleton
@Replaces(ErrorResponseProcessor.class)
public class QuarkusErrorResponses implements ErrorResponseProcessor<Object> {

    private static final String NOT_FOUND_PAGE = "<html><body><h1>Resource not found</h1></body></html>";

    private static final String HTML_CONTENT_TYPE = MediaType.TEXT_HTML + "; charset=utf-8";

    private static final String JSON_CONTENT_TYPE = MediaType.APPLICATION_JSON + "; charset=utf-8";

    private static final String TEXT_CONTENT_TYPE = MediaType.TEXT_PLAIN + ";charset=UTF-8";

    private final Router router;

    private final AtomicLong failures = new AtomicLong();

    public QuarkusErrorResponses(Router router) {
        this.router = router;
    }

    /**
     * Builds the response of a request that fails before it is routed.
     *
     * @param request the failed request
     * @param status  the status to answer
     * @return the response to send back
     */
    public MutableHttpResponse<Object> error(HttpRequest<?> request, HttpStatus status) {
        return processResponse(ErrorContext.builder(request).build(), HttpResponse.status(status));
    }

    /**
     * Builds the response of an {@code OPTIONS} request, which the server answers itself.
     *
     * @param request the request to answer
     * @return the response to send back
     */
    public MutableHttpResponse<Object> allowedMethods(HttpRequest<?> request) {
        String methods = allowedMethodsOf(request);
        Object body = methods;
        return HttpResponse.ok()
            .header(HttpHeaders.ALLOW, methods)
            .contentType(TEXT_CONTENT_TYPE)
            .body(body);
    }

    @Override
    public MutableHttpResponse<Object> processResponse(ErrorContext errorContext, MutableHttpResponse<?> response) {
        HttpRequest<?> request = errorContext.getRequest();
        HttpStatus status = HttpStatus.valueOf(response.code());
        if (status == HttpStatus.METHOD_NOT_ALLOWED) {
            return request.getMethod() == HttpMethod.OPTIONS ? allowedMethods(request) : methodNotAllowed(request, response);
        }
        if (status == HttpStatus.BAD_REQUEST) {
            return response.status(HttpStatus.NOT_FOUND).body(null);
        }
        if (status == HttpStatus.NOT_FOUND && isUnmatched(request)) {
            Object page = NOT_FOUND_PAGE;
            return response.contentType(HTML_CONTENT_TYPE).body(page);
        }
        if (status.getCode() >= HttpStatus.INTERNAL_SERVER_ERROR.getCode()) {
            return response.contentType(JSON_CONTENT_TYPE).body(failureAttributes());
        }
        return response.body(null);
    }

    private MutableHttpResponse<Object> methodNotAllowed(HttpRequest<?> request, MutableHttpResponse<?> response) {
        response.getHeaders().remove(HttpHeaders.ALLOW);
        return response.header(HttpHeaders.ALLOW, allowedMethodsOf(request)).body(null);
    }

    /**
     * @param request the request to route
     * @return the methods the mappings of the path of the request answer
     */
    private String allowedMethodsOf(HttpRequest<?> request) {
        List<UriRouteMatch<Object, Object>> matches = router.findAny(request);
        return Stream.concat(
                matches.stream().map(match -> match.getRouteInfo().getHttpMethodName()),
                Stream.of(HttpMethod.OPTIONS.name()))
            .distinct()
            .collect(Collectors.joining(", "));
    }

    private boolean isUnmatched(HttpRequest<?> request) {
        return router.findAny(request).isEmpty();
    }

    private Map<String, Object> failureAttributes() {
        Map<String, Object> attributes = new LinkedHashMap<>();
        attributes.put("details", "Error id " + UUID.randomUUID() + "-" + failures.incrementAndGet());
        attributes.put("stack", "");
        return attributes;
    }
}
