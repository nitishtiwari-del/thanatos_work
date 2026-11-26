package io.containerapps.javaruntime.workshop.quarkus;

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
import java.util.Arrays;
import java.util.Collection;
import java.util.List;
import java.util.stream.Collectors;

/**
 * Applies the rules a JAX-RS server applies around the resources of the application, to the
 * requests before they are routed and to the responses before they are sent.
 */
@ServerFilter(ServerFilter.MATCH_ALL_PATTERN)
public class JaxRsFilter {

    private static final String WILDCARD = "*";

    private final Router router;
    private final QuarkusErrorResponses errorResponses;

    public JaxRsFilter(Router router, QuarkusErrorResponses errorResponses) {
        this.router = router;
        this.errorResponses = errorResponses;
    }

    /**
     * Routes a request on its path, without the parameters of its segments.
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
        String path = withoutSegmentParameters(rawPath);
        return path.equals(rawPath) ? request : request.uri(withRawPath(uri, path));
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
     * Answers the requests the server handles itself, instead of routing them to a resource.
     *
     * @param request the request to answer
     * @return the response to send back, or {@code null} to route the request
     */
    @RequestFilter
    @PreMatching
    @Order(3)
    @Nullable
    public HttpResponse<?> answerServerRequest(HttpRequest<?> request) {
        if (hasUnparsableAcceptHeader(request)) {
            return errorResponses.error(request, HttpStatus.INTERNAL_SERVER_ERROR);
        }
        if (request.getMethod() == HttpMethod.OPTIONS && !router.findAny(request).isEmpty()) {
            return errorResponses.allowedMethods(request);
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

    private static String withoutSegmentParameters(String rawPath) {
        if (!rawPath.contains(";")) {
            return rawPath;
        }
        return Arrays.stream(rawPath.split("/", -1))
            .map(segment -> segment.contains(";") ? segment.substring(0, segment.indexOf(';')) : segment)
            .collect(Collectors.joining("/"));
    }

    private static URI withRawPath(URI uri, String rawPath) {
        String query = uri.getRawQuery();
        return URI.create(query == null ? rawPath : rawPath + "?" + query);
    }

    private static boolean hasUnparsableAcceptHeader(HttpRequest<?> request) {
        String accept = request.getHeaders().get(HttpHeaders.ACCEPT);
        return StringUtils.isNotEmpty(accept) && request.accept().isEmpty();
    }
}
