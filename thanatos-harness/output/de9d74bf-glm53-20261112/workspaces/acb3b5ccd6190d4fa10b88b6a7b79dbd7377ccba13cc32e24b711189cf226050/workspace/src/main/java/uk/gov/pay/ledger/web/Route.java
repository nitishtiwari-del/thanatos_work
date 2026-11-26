package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.web.method.HandlerMethod;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.text.ParseException;
import java.util.List;
import java.util.Map;

/**
 * One candidate for request dispatch: a resource method with its produces media types, or one of
 * the synthetic OPTIONS methods the original service's JAX-RS runtime generates for every path.
 */
public class Route {

    private final RouteGroup group;
    private final String httpMethod;
    private final List<MediaTypeValue> produces;
    private final boolean readsEntity;
    private final boolean syntheticOptions;
    private final boolean plainTextOptions;
    private final HandlerMethod handlerMethod;

    Route(RouteGroup group, String httpMethod, List<MediaTypeValue> produces, boolean readsEntity,
          HandlerMethod handlerMethod) {
        this(group, httpMethod, produces, readsEntity, false, false, handlerMethod);
    }

    private Route(RouteGroup group, String httpMethod, List<MediaTypeValue> produces, boolean readsEntity,
                  boolean syntheticOptions, boolean plainTextOptions, HandlerMethod handlerMethod) {
        this.group = group;
        this.httpMethod = httpMethod;
        this.produces = produces;
        this.readsEntity = readsEntity;
        this.syntheticOptions = syntheticOptions;
        this.plainTextOptions = plainTextOptions;
        this.handlerMethod = handlerMethod;
    }

    static Route syntheticOptions(RouteGroup group, boolean plainText, HandlerMethod handlerMethod) {
        List<MediaTypeValue> produces = plainText
                ? List.of(MediaTypeValue.of("text", "plain"))
                : List.of(MediaTypeValue.of("*", "*"));
        return new Route(group, "OPTIONS", produces, false, true, plainText, handlerMethod);
    }

    /**
     * Whether the JSON message body reader of the original service accepts a media type, as the
     * Jackson provider it uses decides.
     */
    static boolean isJsonReadable(MediaTypeValue mediaType) {
        String subtype = mediaType.getSubtype();
        return "json".equalsIgnoreCase(subtype) || "x-json".equals(subtype)
                || "javascript".equals(subtype) || "x-javascript".equals(subtype)
                || subtype.endsWith("+json");
    }

    static MediaTypeValue parseDeclaredValue(String value) {
        try {
            MediaTypeValue type = AcceptHeaderParser.parse(List.of(value)).get(0);
            String qualitySource = type.getParameters().get("qs");
            int qs = qualitySource == null ? MediaTypeValue.DEFAULT_QUALITY
                    : AcceptHeaderParser.readQualityFactor(qualitySource);
            return new MediaTypeValue(type.getType(), type.getSubtype(),
                    type.stripQualityParams().getParameters(), MediaTypeValue.DEFAULT_QUALITY, qs);
        } catch (ParseException e) {
            throw new IllegalStateException("Unparsable declared media type " + value, e);
        }
    }

    /**
     * Parses a Content-Type header the way the original service's JAX-RS runtime does (Jersey's
     * MediaTypeProvider): a type, the type/subtype separator and a subtype are all required, the
     * parameters are not validated; an unparsable value is a bad request.
     */
    static MediaTypeValue parseRequestContentType(String contentType) {
        try {
            HeaderReader reader = new HeaderReader(contentType);
            if (!reader.hasNext()) {
                throw new ParseException("Media type is empty", 0);
            }
            String type = reader.nextToken();
            reader.nextSeparator('/');
            String subtype = reader.nextToken();
            Map<String, String> parameters = reader.hasNext() ? HeaderReader.readParameters(reader) : Map.of();
            return new MediaTypeValue(type, subtype, parameters, MediaTypeValue.DEFAULT_QUALITY,
                    MediaTypeValue.DEFAULT_QUALITY);
        } catch (ParseException e) {
            throw new IllegalArgumentException("Unparsable Content-Type", e);
        }
    }

    RouteGroup group() {
        return group;
    }

    String httpMethod() {
        return httpMethod;
    }

    HandlerMethod handlerMethod() {
        return handlerMethod;
    }

    boolean isSyntheticOptions() {
        return syntheticOptions;
    }

    /**
     * A route handles the request's content type when they are compatible, as the JAX-RS runtime
     * checks with the method's derived consumed types: a method reading an entity accepts the JSON
     * reader's media types, an entity of no media type is only read when the request carries no
     * entity at all, and a method without an entity parameter accepts any type.
     */
    boolean isConsumable(HttpServletRequest request) {
        if (!readsEntity) {
            return true;
        }
        String contentType = request.getContentType();
        if (contentType == null) {
            return !requestHasEntity(request);
        }
        return isJsonReadable(parseRequestContentType(contentType));
    }

    /**
     * Whether the request carries an entity, as the runtime sees it: a declared length or a
     * chunked transfer.
     */
    private static boolean requestHasEntity(HttpServletRequest request) {
        if (request.getContentLengthLong() > 0) {
            return true;
        }
        return request.getHeader("Transfer-Encoding") != null;
    }

    List<MediaTypeValue> produces() {
        return produces;
    }

    /**
     * Writes the response of one of the synthetic OPTIONS methods: the plain text one lists the
     * allowed methods, the other returns an empty entity typed with the client's first acceptable
     * media type.
     */
    void writeSyntheticOptionsResponse(HttpServletResponse response, RouteGroup group,
                                       List<MediaTypeValue> acceptable) throws IOException {
        response.setStatus(200);
        if (plainTextOptions) {
            response.setContentType("text/plain");
            response.setHeader("Allow", group.optionsAllowValue());
            response.getOutputStream().write(group.allowedMethodsString().getBytes(StandardCharsets.UTF_8));
        } else {
            response.setContentType(acceptable.get(0).toContentType());
            response.setHeader("Allow", group.optionsAllowValue());
            response.setContentLength(0);
        }
    }
}
