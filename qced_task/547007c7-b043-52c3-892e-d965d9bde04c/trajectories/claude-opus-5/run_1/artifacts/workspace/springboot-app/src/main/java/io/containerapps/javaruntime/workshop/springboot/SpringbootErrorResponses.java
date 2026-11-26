package io.containerapps.javaruntime.workshop.springboot;

import io.micronaut.context.annotation.Replaces;
import io.micronaut.http.HttpHeaders;
import io.micronaut.http.HttpMethod;
import io.micronaut.http.HttpRequest;
import io.micronaut.http.HttpResponse;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MediaType;
import io.micronaut.http.MutableHttpResponse;
import io.micronaut.http.server.exceptions.response.Error;
import io.micronaut.http.server.exceptions.response.ErrorContext;
import io.micronaut.http.server.exceptions.response.ErrorResponseProcessor;
import io.micronaut.web.router.Router;
import io.micronaut.web.router.UriRouteInfo;
import io.micronaut.web.router.UriRouteMatch;
import jakarta.inject.Singleton;

import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.Collection;
import java.util.Date;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;
import java.util.stream.Stream;

/**
 * Builds every error response of the application.
 * <p>
 * The body is negotiated with the client: a client accepting HTML gets the error page, a client
 * accepting JSON gets the error attributes and any other client gets an empty body. The headers
 * telling why the request was rejected (the methods a path allows, the media types a resource
 * produces or the headers the response varies on) are derived from the routes of the application.
 * An {@code OPTIONS} request is answered with the methods of its path instead of being rejected.
 */
@Singleton
@Replaces(ErrorResponseProcessor.class)
public class SpringbootErrorResponses implements ErrorResponseProcessor<Object> {

    private static final DateTimeFormatter TIMESTAMP_FORMAT =
        DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSSxxx").withZone(ZoneOffset.UTC);

    private static final List<String> VARY_HEADERS = List.of(HttpHeaders.ORIGIN,
        HttpHeaders.ACCESS_CONTROL_REQUEST_METHOD, HttpHeaders.ACCESS_CONTROL_REQUEST_HEADERS);

    private static final List<HttpMethod> IMPLICIT_METHODS = List.of(HttpMethod.HEAD, HttpMethod.OPTIONS);

    private static final String CONTAINER_ERROR_PAGE = "<!doctype html><html lang=\"en\"><head><title>HTTP Status 400 – Bad Request</title><style type=\"text/css\">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 400 – Bad Request</h1></body></html>";

    private final Router router;

    public SpringbootErrorResponses(Router router) {
        this.router = router;
    }

    /**
     * Builds the response of a request that is rejected before it is routed.
     *
     * @param request the rejected request
     * @param status  the status to answer
     * @param message the reason the request is rejected
     * @return the response to send back
     */
    public MutableHttpResponse<Object> error(HttpRequest<?> request, HttpStatus status, String message) {
        return processResponse(ErrorContext.builder(request).errorMessage(message).build(), HttpResponse.status(status));
    }

    /**
     * Builds the response of a request whose path the server refuses to read, which is reported by
     * the container itself as the application never sees such a request.
     *
     * @param request the refused request
     * @return the response to send back
     */
    public MutableHttpResponse<Object> invalidPath(HttpRequest<?> request) {
        MutableHttpResponse<?> response = HttpResponse.status(HttpStatus.BAD_REQUEST)
            .contentType(MediaType.TEXT_HTML_TYPE.getName() + ";charset=utf-8")
            .header(HttpHeaders.CONTENT_LANGUAGE, "en");
        Object page = CONTAINER_ERROR_PAGE;
        return closeConnection(response).body(page);
    }

    @Override
    public MutableHttpResponse<Object> processResponse(ErrorContext errorContext, MutableHttpResponse<?> response) {
        HttpRequest<?> request = errorContext.getRequest();
        HttpStatus status = HttpStatus.valueOf(response.code());
        if (status == HttpStatus.METHOD_NOT_ALLOWED && request.getMethod() == HttpMethod.OPTIONS) {
            return options(request, response);
        }
        addRejectionHeaders(request, status, response);
        Object body = null;
        if (status == HttpStatus.FORBIDDEN) {
            body = errorContext.getErrors().stream()
                .findFirst()
                .map(Error::getMessage)
                .orElse(status.getReason());
        } else if (request.getMethod() != HttpMethod.HEAD) {
            if (accepts(request, MediaType.TEXT_HTML_TYPE)) {
                response.contentType(MediaType.TEXT_HTML_TYPE.getName() + ";charset=UTF-8")
                    .header(HttpHeaders.CONTENT_LANGUAGE, "en-US");
                body = errorPage(status);
            } else if (accepts(request, MediaType.APPLICATION_JSON_TYPE)) {
                response.contentType(MediaType.APPLICATION_JSON_TYPE);
                body = errorAttributes(request, status);
            }
        }
        if (status == HttpStatus.BAD_REQUEST) {
            closeConnection(response);
        }
        return response.body(body);
    }

    /**
     * @param request  the {@code OPTIONS} request to answer
     * @param response the response to fill in
     * @return the response listing the methods the path of the request accepts
     */
    private MutableHttpResponse<Object> options(HttpRequest<?> request, MutableHttpResponse<?> response) {
        String methods = Stream.concat(declaredMethods(request), IMPLICIT_METHODS.stream())
            .map(HttpMethod::name)
            .distinct()
            .collect(Collectors.joining(","));
        setHeader(response, HttpHeaders.ALLOW, methods);
        return response.status(HttpStatus.OK)
            .header(HttpHeaders.ACCEPT_PATCH, "")
            .body(null);
    }

    private void addRejectionHeaders(HttpRequest<?> request, HttpStatus status, MutableHttpResponse<?> response) {
        switch (status) {
            case NOT_FOUND, FORBIDDEN -> VARY_HEADERS.forEach(header -> response.header(HttpHeaders.VARY, header));
            case METHOD_NOT_ALLOWED -> setHeader(response, HttpHeaders.ALLOW, declaredMethods(request)
                .map(HttpMethod::name)
                .distinct()
                .collect(Collectors.joining(",")));
            case NOT_ACCEPTABLE -> setHeader(response, HttpHeaders.ACCEPT, routeInfos(request)
                .flatMap(route -> route.getProduces().stream())
                .map(MediaType::getName)
                .distinct()
                .collect(Collectors.joining(",")));
            default -> {
            }
        }
    }

    /**
     * @param request the request to route
     * @return the methods the mappings of the path of the request declare
     */
    private Stream<HttpMethod> declaredMethods(HttpRequest<?> request) {
        return routeInfos(request)
            .map(UriRouteInfo::getHttpMethod)
            .filter(method -> !IMPLICIT_METHODS.contains(method));
    }

    private Stream<UriRouteInfo<Object, Object>> routeInfos(HttpRequest<?> request) {
        List<UriRouteMatch<Object, Object>> matches = router.findAny(request);
        return matches.stream().map(UriRouteMatch::getRouteInfo);
    }

    private static MutableHttpResponse<?> closeConnection(MutableHttpResponse<?> response) {
        return response.header(HttpHeaders.CONNECTION, "close");
    }

    private static void setHeader(MutableHttpResponse<?> response, String name, String value) {
        response.getHeaders().remove(name);
        if (!value.isEmpty()) {
            response.header(name, value);
        }
    }

    private Map<String, Object> errorAttributes(HttpRequest<?> request, HttpStatus status) {
        Map<String, Object> attributes = new LinkedHashMap<>();
        attributes.put("timestamp", TIMESTAMP_FORMAT.format(new Date().toInstant()));
        attributes.put("status", status.getCode());
        attributes.put("error", status.getReason());
        attributes.put("path", request.getUri().getPath());
        return attributes;
    }

    private String errorPage(HttpStatus status) {
        return "<html><body><h1>Whitelabel Error Page</h1><p>This application has no explicit mapping for /error, so you are seeing this as a fallback.</p><div id='created'>"
            + new Date()
            + "</div><div>There was an unexpected error (type=" + status.getReason() + ", status=" + status.getCode() + ").</div></body></html>";
    }

    private static boolean accepts(HttpRequest<?> request, MediaType mediaType) {
        Collection<MediaType> accepted = request.accept();
        if (accepted.isEmpty()) {
            return !request.getHeaders().contains(HttpHeaders.ACCEPT);
        }
        for (MediaType candidate : accepted) {
            if (candidate.getType().equals("*")) {
                return mediaType.equals(MediaType.APPLICATION_JSON_TYPE);
            }
            if (candidate.getType().equals(mediaType.getType())
                && (candidate.getSubtype().equals("*") || candidate.getSubtype().equals(mediaType.getSubtype()))) {
                return true;
            }
        }
        return false;
    }
}
