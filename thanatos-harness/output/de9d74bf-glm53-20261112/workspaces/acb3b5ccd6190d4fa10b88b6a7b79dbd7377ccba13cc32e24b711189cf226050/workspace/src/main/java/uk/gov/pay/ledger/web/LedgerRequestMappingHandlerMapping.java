package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.core.annotation.AnnotatedElementUtils;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.context.request.RequestContextHolder;
import org.springframework.web.context.request.ServletRequestAttributes;
import org.springframework.web.method.HandlerMethod;
import org.springframework.web.servlet.HandlerMapping;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerMapping;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.text.ParseException;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Routes and dispatches requests the way the original service's JAX-RS runtime does: the request
 * content type is parsed first (an unparsable value is a bad request), then the path templates
 * (404), then the request method (405 with Allow), then the Accept header (400 on unparsable
 * values), then the request content type compatibility (415) and finally media type selection
 * (406), choosing between the resource methods and the synthetic OPTIONS methods of the path.
 */
public class LedgerRequestMappingHandlerMapping extends RequestMappingHandlerMapping {

    private final List<RouteGroup> groups = new ArrayList<>();

    @Override
    public void afterPropertiesSet() {
        super.afterPropertiesSet();
        buildRoutes();
    }

    private void buildRoutes() {
        Map<String, RouteGroup> groupByTemplate = new LinkedHashMap<>();
        for (Map.Entry<?, HandlerMethod> entry : getHandlerMethods().entrySet()) {
            HandlerMethod handlerMethod = entry.getValue();
            RequestMapping methodMapping = AnnotatedElementUtils.findMergedAnnotation(handlerMethod.getMethod(), RequestMapping.class);
            if (methodMapping == null) {
                continue;
            }
            String classPath = classPath(handlerMethod.getBeanType());
            String methodPath = methodMapping.path().length == 0 ? "" : methodMapping.path()[0];
            RouteGroup group = groupByTemplate.computeIfAbsent(combine(classPath, methodPath),
                    template -> new RouteGroup(new PathTemplate(template)));
            String httpMethod = methodMapping.method().length == 0 ? "GET" : methodMapping.method()[0].name();
            group.add(new Route(group, httpMethod, parseDeclaredValues(declaredValues(methodMapping, handlerMethod)),
                    hasEntityParameter(handlerMethod), handlerMethod));
        }
        Method noOpMethod;
        try {
            noOpMethod = LedgerRequestMappingHandlerMapping.class.getDeclaredMethod("noOp");
        } catch (NoSuchMethodException e) {
            throw new IllegalStateException(e);
        }
        for (RouteGroup group : groupByTemplate.values()) {
            group.addSyntheticOptionsRoutes(new HandlerMethod(this, noOpMethod));
        }
        groups.addAll(groupByTemplate.values());
        groups.sort((left, right) ->
                right.getTemplate().literalCharacterCount() - left.getTemplate().literalCharacterCount());
    }

    /**
     * The declared media types of a resource method: the method's own, or its resource class's
     * when the method declares none, as the original service's JAX-RS runtime inherits the
     * class level value.
     */
    private static String[] declaredValues(RequestMapping methodMapping, HandlerMethod handlerMethod) {
        if (methodMapping.produces().length > 0) {
            return methodMapping.produces();
        }
        RequestMapping classMapping = AnnotatedElementUtils.findMergedAnnotation(handlerMethod.getBeanType(),
                RequestMapping.class);
        return classMapping == null || classMapping.produces().length == 0 ? new String[0] : classMapping.produces();
    }

    private String classPath(Class<?> beanType) {
        RequestMapping classMapping = AnnotatedElementUtils.findMergedAnnotation(beanType, RequestMapping.class);
        if (classMapping == null || classMapping.path().length == 0) {
            return "";
        }
        return classMapping.path()[0];
    }

    private static String combine(String classPath, String methodPath) {
        if (methodPath.isEmpty()) {
            return classPath;
        }
        if (methodPath.startsWith("/")) {
            return classPath + methodPath;
        }
        return classPath + "/" + methodPath;
    }

    private static List<MediaTypeValue> parseDeclaredValues(String[] declared) {
        List<MediaTypeValue> values = new ArrayList<>();
        for (String value : declared) {
            values.add(Route.parseDeclaredValue(value));
        }
        if (values.isEmpty()) {
            values.add(MediaTypeValue.of("*", "*"));
        }
        return values;
    }

    private static boolean hasEntityParameter(HandlerMethod handlerMethod) {
        for (java.lang.reflect.Parameter parameter : handlerMethod.getMethod().getParameters()) {
            if (parameter.isAnnotationPresent(org.springframework.web.bind.annotation.RequestBody.class)) {
                return true;
            }
        }
        return false;
    }

    @Override
    protected HandlerMethod getHandlerInternal(HttpServletRequest request) throws Exception {
        HttpServletResponse response = currentResponse();
        String path = stripMatrixParams(request.getRequestURI());

        if (!ALLOWED_METHODS.contains(request.getMethod())) {
            response.sendError(405, "Method Not Allowed");
            return noOpHandler();
        }

        MediaTypeValue requestContentType = null;
        if (request.getContentType() != null) {
            try {
                requestContentType = Route.parseRequestContentType(request.getContentType());
            } catch (IllegalArgumentException e) {
                response.sendError(400, "Bad Request");
                return noOpHandler();
            }
        }

        RouteGroup group = firstMatchingGroup(path);
        if (group == null) {
            writeMappedError(response, 404, "HTTP 404 Not Found");
            return noOpHandler();
        }

        String requestMethod = request.getMethod();
        String dispatchMethod = "HEAD".equals(requestMethod) ? "GET" : requestMethod;
        List<Route> methodRoutes = group.routesFor(dispatchMethod);
        if (methodRoutes.isEmpty()) {
            response.setHeader("Allow", group.notAllowedAllowValue());
            writeMappedError(response, 405, "HTTP 405 Method Not Allowed");
            return noOpHandler();
        }

        List<MediaTypeValue> acceptable;
        try {
            acceptable = AcceptHeaderParser.parse(acceptHeaderValues(request));
        } catch (ParseException e) {
            response.sendError(400, "Bad Request");
            return noOpHandler();
        }
        if (acceptable.isEmpty()) {
            acceptable = List.of(MediaTypeValue.of("*", "*"));
        }

        List<Route> consumable = consumableRoutes(methodRoutes, request);
        if (consumable.isEmpty()) {
            writeMappedError(response, 415, "HTTP 415 Unsupported Media Type");
            return noOpHandler();
        }

        MediaTypeSelection selection = MediaTypeSelection.select(consumable, acceptable);
        if (selection == null) {
            writeMappedError(response, 406, "HTTP 406 Not Acceptable");
            return noOpHandler();
        }

        if (selection.route().isSyntheticOptions()) {
            selection.route().writeSyntheticOptionsResponse(response, group, acceptable);
            return noOpHandler();
        }

        exposePathVariables(request, group.getTemplate().match(path).pathParameters());
        request.setAttribute(NEGOTIATED_MEDIA_TYPE_ATTRIBUTE, selection.responseType());
        return selection.route().handlerMethod().createWithResolvedBean();
    }

    private static final java.util.Set<String> ALLOWED_METHODS =
            java.util.Set.of("GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH");

    static final String NEGOTIATED_MEDIA_TYPE_ATTRIBUTE = "ledger.negotiatedMediaType";

    private RouteGroup firstMatchingGroup(String path) {
        for (RouteGroup group : groups) {
            if (group.getTemplate().match(path) != null) {
                return group;
            }
        }
        return null;
    }

    private List<Route> consumableRoutes(List<Route> methodRoutes, HttpServletRequest request) {
        List<Route> consumable = new ArrayList<>();
        for (Route route : methodRoutes) {
            if (route.isConsumable(request)) {
                consumable.add(route);
            }
        }
        return consumable;
    }

    private static void writeMappedError(HttpServletResponse response, int status, String message) throws IOException {
        response.setStatus(status);
        response.setContentType("application/json");
        response.getOutputStream().write(("{\"code\":" + status + ",\"message\":\"" + message + "\"}")
                .getBytes(StandardCharsets.UTF_8));
    }

    private HandlerMethod noOpHandler() {
        try {
            return new HandlerMethod(this, LedgerRequestMappingHandlerMapping.class.getDeclaredMethod("noOp"));
        } catch (NoSuchMethodException e) {
            throw new IllegalStateException(e);
        }
    }

    @org.springframework.web.bind.annotation.ResponseBody
    void noOp() {
    }

    private void exposePathVariables(HttpServletRequest request, Map<String, String> pathParameters) {
        Map<String, String> decoded = new LinkedHashMap<>();
        for (Map.Entry<String, String> entry : pathParameters.entrySet()) {
            decoded.put(entry.getKey(), percentDecode(entry.getValue()));
        }
        request.setAttribute(HandlerMapping.URI_TEMPLATE_VARIABLES_ATTRIBUTE, decoded);
    }

    /**
     * Decodes a raw path segment: percent encoded bytes only, as the original service's runtime
     * decodes path parameters (a plus sign is not a space in a path).
     */
    private static String percentDecode(String value) {
        if (value.indexOf('%') < 0) {
            return value;
        }
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(value.length());
        for (int i = 0; i < value.length(); i++) {
            char character = value.charAt(i);
            if (character == '%' && i + 2 < value.length()) {
                int high = Character.digit(value.charAt(i + 1), 16);
                int low = Character.digit(value.charAt(i + 2), 16);
                if (high >= 0 && low >= 0) {
                    bytes.write((high << 4) | low);
                    i += 2;
                    continue;
                }
            }
            bytes.write(character);
        }
        return new String(bytes.toByteArray(), StandardCharsets.UTF_8);
    }

    private static HttpServletResponse currentResponse() {
        ServletRequestAttributes attributes =
                (ServletRequestAttributes) RequestContextHolder.currentRequestAttributes();
        return attributes.getResponse();
    }

    private static List<String> acceptHeaderValues(HttpServletRequest request) {
        List<String> values = new ArrayList<>();
        var names = request.getHeaders("Accept");
        while (names != null && names.hasMoreElements()) {
            values.add(names.nextElement());
        }
        return values;
    }

    static String stripMatrixParams(String requestUri) {
        if (requestUri.indexOf(';') < 0) {
            return requestUri;
        }
        String[] segments = requestUri.split("/", -1);
        StringBuilder stripped = new StringBuilder(requestUri.length());
        for (int i = 0; i < segments.length; i++) {
            String segment = segments[i];
            int semicolon = segment.indexOf(';');
            stripped.append(semicolon < 0 ? segment : segment.substring(0, semicolon));
            if (i < segments.length - 1) {
                stripped.append('/');
            }
        }
        return stripped.toString();
    }
}
