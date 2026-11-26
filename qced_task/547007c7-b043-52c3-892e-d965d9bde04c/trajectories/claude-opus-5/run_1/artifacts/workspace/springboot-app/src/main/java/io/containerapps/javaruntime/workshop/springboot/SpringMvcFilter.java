package io.containerapps.javaruntime.workshop.springboot;

import io.micronaut.core.annotation.Nullable;
import io.micronaut.core.annotation.Order;
import io.micronaut.core.util.StringUtils;
import io.micronaut.http.HttpHeaders;
import io.micronaut.http.HttpMethod;
import io.micronaut.http.HttpRequest;
import io.micronaut.http.HttpResponse;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MediaType;
import io.micronaut.http.MutableHttpRequest;
import io.micronaut.http.MutableHttpResponse;
import io.micronaut.http.annotation.RequestFilter;
import io.micronaut.http.annotation.ResponseFilter;
import io.micronaut.http.annotation.ServerFilter;
import io.micronaut.http.server.annotation.PreMatching;
import io.micronaut.web.router.Router;
import io.micronaut.web.router.UriRouteMatch;

import java.net.URI;
import java.net.URISyntaxException;
import java.util.Arrays;
import java.util.Collection;
import java.util.List;
import java.util.stream.Collectors;

/**
 * Applies the rules a servlet container and Spring MVC apply around the resources of the
 * application, to the requests before they are routed and to the responses before they are sent.
 */
@ServerFilter(ServerFilter.MATCH_ALL_PATTERN)
public class SpringMvcFilter {

    private static final String WILDCARD = "*";

    private final Router router;
    private final SpringbootErrorResponses errorResponses;

    public SpringMvcFilter(Router router, SpringbootErrorResponses errorResponses) {
        this.router = router;
        this.errorResponses = errorResponses;
    }

    /**
     * Routes a request on its decoded path, without the parameters of its segments.
     *
     * @param request the request to route
     * @return the request to match the routes against
     */
    @RequestFilter
    @PreMatching
    @Order(1)
    public MutableHttpRequest<?> translatePath(MutableHttpRequest<?> request) {
        URI uri = request.getUri();
        String rawPath = uri.getRawPath();
        if (hasEscapedSeparator(rawPath)) {
            return request;
        }
        String path = withoutSegmentParameters(uri.getPath());
        return path.equals(rawPath) ? request : request.uri(withPath(uri, path));
    }

    /**
     * Negotiates the media types of a request on compatibility: an accepted media type is answered
     * with the media type the path of the request produces for it, with its parameters.
     *
     * @param request the request to answer
     * @return the request to negotiate the response of
     */
    @RequestFilter
    @PreMatching
    @Order(2)
    public MutableHttpRequest<?> negotiateAccept(MutableHttpRequest<?> request) {
        Collection<MediaType> accepted = request.accept();
        List<MediaType> produced = producedMediaTypes(request);
        if (accepted.isEmpty() || produced.isEmpty()) {
            return request;
        }
        request.getHeaders().set(HttpHeaders.ACCEPT, accepted.stream()
            .map(acceptedType -> producedMediaType(acceptedType, produced))
            .collect(Collectors.joining(",")));
        return request;
    }

    /**
     * Rejects a request the application does not answer at all.
     *
     * @param request the request to answer
     * @return the response to send back, or {@code null} to route the request
     */
    @RequestFilter
    @PreMatching
    @Order(3)
    @Nullable
    public HttpResponse<?> rejectRequest(HttpRequest<?> request) {
        if (hasEscapedSeparator(request.getUri().getRawPath())) {
            return errorResponses.invalidPath(request);
        }
        if (isPreFlight(request)) {
            return errorResponses.error(request, HttpStatus.FORBIDDEN, "Invalid CORS request");
        }
        if (request.getPath().endsWith("/")) {
            return errorResponses.error(request, HttpStatus.NOT_FOUND, "Not Found");
        }
        if (hasUnparsableAcceptHeader(request) && !producedMediaTypes(request).isEmpty()) {
            return errorResponses.error(request, HttpStatus.NOT_ACCEPTABLE, "Not Acceptable");
        }
        return null;
    }

    /**
     * Writes in the response of a {@code HEAD} request the content type of the body a {@code GET}
     * request would answer with, as such a response carries the headers of the body without it.
     *
     * @param request  the answered request
     * @param response the response to send back
     */
    @ResponseFilter
    public void addHeadContentType(HttpRequest<?> request, MutableHttpResponse<?> response) {
        if (request.getMethod() == HttpMethod.HEAD && response.getContentType().isEmpty()) {
            producedMediaTypes(request).stream().findFirst().ifPresent(response::contentType);
        }
    }

    private List<MediaType> producedMediaTypes(HttpRequest<?> request) {
        List<UriRouteMatch<Object, Object>> matches = router.findAny(request);
        return matches.stream()
            .flatMap(match -> match.getRouteInfo().getProduces().stream())
            .distinct()
            .toList();
    }

    private static String producedMediaType(MediaType accepted, List<MediaType> produced) {
        if (accepted.getType().equals(WILDCARD)) {
            return accepted.toString();
        }
        return produced.stream()
            .filter(producedType -> producedType.getType().equals(accepted.getType())
                && (accepted.getSubtype().equals(WILDCARD) || producedType.getSubtype().equals(accepted.getSubtype())))
            .findFirst()
            .map(MediaType::toString)
            .orElse(accepted.toString());
    }

    private static boolean hasEscapedSeparator(String rawPath) {
        return rawPath.toUpperCase().contains("%2F");
    }

    private static String withoutSegmentParameters(String path) {
        if (!path.contains(";")) {
            return path;
        }
        return Arrays.stream(path.split("/", -1))
            .map(segment -> segment.contains(";") ? segment.substring(0, segment.indexOf(';')) : segment)
            .collect(Collectors.joining("/"));
    }

    private static URI withPath(URI uri, String path) {
        try {
            return new URI(uri.getScheme(), uri.getAuthority(), path, uri.getQuery(), uri.getFragment());
        } catch (URISyntaxException e) {
            throw new IllegalArgumentException("The path [" + path + "] is not a valid URI path", e);
        }
    }

    private static boolean isPreFlight(HttpRequest<?> request) {
        return request.getMethod() == HttpMethod.OPTIONS
            && request.getHeaders().contains(HttpHeaders.ORIGIN)
            && request.getHeaders().contains(HttpHeaders.ACCESS_CONTROL_REQUEST_METHOD);
    }

    private static boolean hasUnparsableAcceptHeader(HttpRequest<?> request) {
        String accept = request.getHeaders().get(HttpHeaders.ACCEPT);
        return StringUtils.isNotEmpty(accept) && request.accept().isEmpty();
    }
}
