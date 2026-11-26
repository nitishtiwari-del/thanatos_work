/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.api;

import com.fasterxml.jackson.databind.ObjectMapper;
import io.helidon.http.HeaderNames;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;
import org.traccar.api.security.UserPrincipal;
import org.traccar.database.StatisticsManager;
import org.traccar.helper.WebHelper;
import org.traccar.storage.StorageException;
import org.traccar.web.SessionManager;
import org.traccar.web.WebRequests;
import org.traccar.web.WebSession;

import jakarta.inject.Inject;
import java.io.ByteArrayOutputStream;
import java.io.FilterOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.stream.Stream;

/**
 * Serves the REST API: resolves the session and the user, selects the route with the content
 * negotiation of the original server, runs the resource handler and writes the response,
 * including the response every failure is mapped to.
 */
public class ApiRouter {

    private static final Logger LOGGER = LoggerFactory.getLogger(ApiRouter.class);

    /**
     * Size of the buffer the original server wrote responses with. Larger responses it sent in
     * chunks, without their length.
     */
    private static final int CHUNKED_THRESHOLD = 8192;

    /**
     * Order the original server reported the methods a path supports in.
     */
    private static final List<String> METHOD_ORDER = List.of(
            "TRACE", "HEAD", "DELETE", "POST", "GET", "OPTIONS", "PUT", "PATCH");

    /**
     * Content types the OPTIONS method is answered with, in the order the original server
     * registered them.
     */
    private static final List<String> OPTIONS_TYPES = List.of("text/plain", "*/*");

    private final RouteTable routeTable;
    private final ObjectMapper objectMapper;
    private final SessionManager sessionManager;
    private final LoginService loginService;
    private final StatisticsManager statisticsManager;
    private final ResourceErrorHandler errorHandler;
    private final WebRequestScope requestScope;

    @Inject
    public ApiRouter(
            RouteTable routeTable, ObjectMapper objectMapper, SessionManager sessionManager,
            LoginService loginService, StatisticsManager statisticsManager,
            ResourceErrorHandler errorHandler, WebRequestScope requestScope) {
        this.routeTable = routeTable;
        this.objectMapper = objectMapper;
        this.sessionManager = sessionManager;
        this.loginService = loginService;
        this.statisticsManager = statisticsManager;
        this.errorHandler = errorHandler;
        this.requestScope = requestScope;
    }

    public RouteTable routeTable() {
        return routeTable;
    }

    /**
     * Registers the routes the OPTIONS method is answered with for every path of the table.
     */
    public void addOptionsRoutes() {
        List<String> patterns = new ArrayList<>();
        for (Route route : routeTable.routes()) {
            if (!patterns.contains(route.pattern())) {
                patterns.add(route.pattern());
            }
        }
        for (String pattern : patterns) {
            for (String produces : OPTIONS_TYPES) {
                routeTable.add(new Route("OPTIONS", pattern, List.of(), List.of(produces), true,
                        context -> handleOptions(context, produces)));
            }
        }
    }

    private Object handleOptions(ApiContext context, String produces) {
        String allowed = String.join(", ", allowedMethods(context.path(), true));
        ResourceResponse response = ResourceResponse.ok();
        response.header("Allow", allowed);
        if (produces.equals("text/plain")) {
            response.type("text/plain");
            response.entity(allowed);
        } else {
            response.type(context.negotiatedType());
        }
        return response;
    }

    /**
     * Returns the methods the path supports, in the order the original server reported them.
     */
    private List<String> allowedMethods(String path, boolean includeHead) {
        Set<String> available = routeTable.allowedMethods(path);
        List<String> methods = new ArrayList<>();
        for (String method : METHOD_ORDER) {
            if (available.contains(method)) {
                methods.add(method);
            }
        }
        if (includeHead && methods.contains("GET")) {
            methods.add(1, "HEAD");
        }
        methods.add("OPTIONS");
        return methods;
    }

    /**
     * Answers a request that lists the methods the path supports, the way the original
     * server answered it: the methods of the path, the automatic options and the automatic
     * head, in the order of the set the original collected them in.
     */
    private ResourceResponse optionsResponse(String path) {
        if (routeTable.allowedMethods(path).isEmpty()) {
            throw new ApiException(404);
        }
        Set<String> methods = new HashSet<>(routeTable.allowedMethods(path));
        methods.add("OPTIONS");
        if (methods.contains("GET")) {
            methods.add("HEAD");
        }
        ResourceResponse response = ResourceResponse.ok(String.join(", ", methods));
        response.header("Allow", String.join(",", methods));
        return response.type(MediaType.TEXT_PLAIN);
    }

    public void handle(ServerRequest request, ServerResponse response) {
        String path = request.path().path();
        String method = request.prologue().method().name();

        applyCors(request, response);

        requestScope.open();
        try {
            if (method.equals("OPTIONS")) {
                writeResponse(response, optionsResponse(path), request, false, null);
                return;
            }
            RouteTable.Match match = select(method.equals("HEAD") ? "GET" : method, path, request);
            WebSession session = resolveSession(request);
            ApiContext context = new ApiContext(
                    httpRequest(request), objectMapper, null, match, queryParameters(request), session,
                    sessionManager);
            UserPrincipal principal;
            try {
                principal = authenticate(context);
                if (principal == null && !match.route().permitAll()) {
                    throw new ApiException(401, unauthorizedHeaders(request));
                }
                if (principal != null) {
                    statisticsManager.registerRequest(principal.getUserId());
                    context = context.withPrincipal(principal);
                }
                Object result = match.route().handler().handle(context);
                persistSession(context, response);
                writeResponse(
                        response, toResponse(result), request, method.equals("HEAD"), match.mediaType());
            } catch (Exception e) {
                persistSession(context, response);
                writeError(response, e, request, context, method);
            }
        } catch (ApiException | IOException e) {
            try {
                writeResponse(response, errorHandler.toResponse(e), request, false, null);
            } catch (IOException writeError) {
                LOGGER.warn("Response write error", writeError);
            }
        } finally {
            requestScope.close();
        }
    }

    /**
     * Selects the route for the request. Unsupported paths, methods and media types are
     * reported the way the original server reported them.
     */
    private RouteTable.Match select(String method, String path, ServerRequest request) throws IOException {
        if (routeTable.allowedMethods(path).isEmpty()) {
            throw new ApiException(404);
        }
        if (routeTable.methodRoutes(path, method).isEmpty()) {
            throw new ApiException(405, "Allow", String.join(",", allowedMethods(path, false)));
        }
        return routeTable.match(
                method, path, request.headers().first(HeaderNames.ACCEPT).orElse(null),
                request.headers().first(HeaderNames.CONTENT_TYPE).orElse(null));
    }

    /**
     * Resolves the user of the request from the authorization header or the session cookie.
     * Returns null when the request carries no valid credentials.
     */
    private UserPrincipal authenticate(ApiContext context) throws Exception {
        String authorization = context.header("Authorization");
        try {
            LoginResult loginResult;
            if (authorization != null) {
                String[] auth = authorization.split(" ");
                loginResult = loginService.login(auth[0], auth[1]);
            } else {
                loginResult = loginService.login(
                        context.session(), context.header("Origin"), context.header("Host"));
            }
            if (loginResult != null && loginResult.getUser() != null) {
                return new UserPrincipal(
                        loginResult.getUser().getId(), loginResult.getExpiration());
            }
        } catch (SecurityException | StorageException e) {
            LOGGER.warn("Authentication error", e);
        }
        return null;
    }

    private Map<String, String> unauthorizedHeaders(ServerRequest request) {
        String accept = request.headers().first(HeaderNames.ACCEPT).orElse(null);
        if (accept != null && accept.contains("text/html")) {
            return Map.of("WWW-Authenticate", "Basic realm=\"api\"");
        }
        return Map.of();
    }

    /**
     * Maps a failure raised while the request was served to the response of the original
     * server: the negotiated content type for failures of the selected route, and the plain
     * message for failures of reading the request entity.
     */
    private void writeError(
            ServerResponse response, Throwable error, ServerRequest request, ApiContext context,
            String method) throws IOException {
        if (error instanceof ApiContext.EntityReaderException readerException) {
            ResourceResponse failure = ResourceResponse.status(400).entity(readerException.getMessage());
            failure.type("text/plain");
            writeResponse(response, failure, request, method.equals("HEAD"), "text/plain");
            return;
        }
        ResourceResponse failure = errorHandler.toResponse(error);
        if (context.negotiatedType() != null && !context.negotiatedType().equals("*/*")) {
            failure.type(context.negotiatedType());
        }
        writeResponse(response, failure, request, method.equals("HEAD"), context.negotiatedType());
    }

    private WebSession resolveSession(ServerRequest request) {
        Map<String, List<String>> cookies = ApiContext.parseCookies(
                request.headers().first(HeaderNames.COOKIE).orElse(null));
        List<String> values = cookies.get(SessionManager.COOKIE_NAME);
        return values == null || values.isEmpty() ? null
                : sessionManager.getSession(values.get(0), false);
    }

    /**
     * Announces a newly created session to the client and stores it, so that an acknowledged
     * login survives a restart of the server.
     */
    private void persistSession(ApiContext context, ServerResponse response) {
        WebSession session = context.session();
        if (session != null) {
            if (session.isNew()) {
                response.header("Set-Cookie", sessionManager.createCookieHeader(session));
                session.setNewSession(false);
            }
            sessionManager.saveSession(session);
        }
    }

    private Map<String, List<String>> queryParameters(ServerRequest request) {
        Map<String, List<String>> parameters = new LinkedHashMap<>();
        for (String name : request.query().names()) {
            parameters.put(name, request.query().all(name));
        }
        return parameters;
    }

    /**
     * Request information of a request the web server received.
     */
    private ApiRequest httpRequest(ServerRequest request) {
        return new ApiRequest() {
            @Override
            public String path() {
                return request.path().path();
            }

            @Override
            public String query() {
                return request.prologue().query().rawValue();
            }

            @Override
            public String header(String name) {
                return request.headers().first(HeaderNames.create(name)).orElse(null);
            }

            @Override
            public String remoteAddress() {
                return WebHelper.retrieveRemoteAddress(
                        name -> request.headers().first(HeaderNames.create(name)).orElse(null),
                        request.remotePeer().host());
            }

            @Override
            public InputStream content() throws IOException {
                return request.content().inputStream();
            }
        };
    }

    /**
     * Adds the headers every API response carries for cross origin requests.
     */
    private void applyCors(ServerRequest request, ServerResponse response) {
        if (request.headers().first(HeaderNames.ORIGIN).isEmpty()) {
            response.header("Access-Control-Allow-Origin", "*");
        }
        response.header("Access-Control-Allow-Credentials", "true");
        response.header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS");
        response.header("Access-Control-Allow-Headers", "origin, content-type, accept, authorization");
    }

    private ResourceResponse toResponse(Object result) {
        if (result instanceof ResourceResponse response) {
            return response;
        } else if (result == null) {
            return ResourceResponse.noContent();
        } else {
            return ResourceResponse.ok(result);
        }
    }

    /**
     * Writes the response of a resource handler: status, headers, the content type and the
     * entity. Responses without an entity are written without a content type.
     */
    private void writeResponse(
            ServerResponse response, ResourceResponse resourceResponse, ServerRequest request,
            boolean head, String negotiatedType) throws IOException {
        response.status(resourceResponse.status());
        for (Map.Entry<String, String> header : resourceResponse.headers().entrySet()) {
            response.header(header.getKey(), header.getValue());
        }
        if (resourceResponse.status() == 204 || resourceResponse.status() == 304) {
            WebRequests.send(request, response);
            return;
        }
        Object entity = resourceResponse.entity();
        if (entity == null) {
            WebRequests.send(request, response);
            return;
        }
        String type = resourceResponse.type() != null ? resourceResponse.type() : negotiatedType;
        if (type != null && !type.equals("*/*")) {
            response.header("Content-Type", type);
        }
        if (entity instanceof ResourceResponse.Content content) {
            if (head) {
                WebRequests.send(request, response);
            } else {
                try (OutputStream output = new CountingOutputStream(response.outputStream(), request)) {
                    content.writeTo(output);
                } catch (Exception e) {
                    LOGGER.warn("Response write error", e);
                }
            }
            return;
        }
        byte[] bytes = serialize(entity);
        if (head) {
            response.contentLength(bytes.length);
            WebRequests.send(request, response);
        } else if (bytes.length == 0) {
            WebRequests.send(request, response);
        } else if (bytes.length > CHUNKED_THRESHOLD) {
            // The original server reported the length only for responses that fit in the buffer
            // it wrote them with; larger responses it sent in chunks.
            try (OutputStream output = new CountingOutputStream(response.outputStream(), request)) {
                output.write(bytes);
            }
        } else {
            WebRequests.send(request, response, bytes);
        }
    }

    /**
     * Counts the entity bytes a handler streams out, which the request log reports.
     */
    private static final class CountingOutputStream extends FilterOutputStream {

        private final ServerRequest request;

        private CountingOutputStream(OutputStream output, ServerRequest request) {
            super(output);
            this.request = request;
        }

        @Override
        public void write(int b) throws IOException {
            out.write(b);
            WebRequests.countBytes(request, 1);
        }

        @Override
        public void write(byte[] buffer, int offset, int length) throws IOException {
            out.write(buffer, offset, length);
            WebRequests.countBytes(request, length);
        }

    }

    /**
     * Serves a request of the API in process and returns the entity of the response. Requests the
     * API does not answer successfully are reported the way the original reported them. The path
     * is the path of the API document, relative to the API itself.
     */
    public String invokeGet(String path, Map<String, List<String>> query, String authorization)
            throws Exception {
        String routePath = path.startsWith(Routes.PREFIX) ? path : Routes.PREFIX + path;
        requestScope.open();
        try {
            RouteTable.Match match = routeTable.match("GET", routePath, "application/json", null);
            ApiRequest request = new ApiRequest() {
                @Override
                public String path() {
                    return routePath;
                }

                @Override
                public String query() {
                    return null;
                }

                @Override
                public String header(String name) {
                    return name.equals("Authorization") ? authorization : null;
                }

                @Override
                public String remoteAddress() {
                    return "127.0.0.1";
                }

                @Override
                public InputStream content() {
                    return InputStream.nullInputStream();
                }
            };
            ApiContext context = new ApiContext(
                    request, objectMapper, null, match, query, null, sessionManager);
            UserPrincipal principal = authenticate(context);
            if (principal == null) {
                throw new IOException("Request failed with status 401");
            }
            statisticsManager.registerRequest(principal.getUserId());
            context = context.withPrincipal(principal);
            ResourceResponse resourceResponse = toResponse(match.route().handler().handle(context));
            if (resourceResponse.status() < 200 || resourceResponse.status() >= 300) {
                throw new IOException("Request failed with status " + resourceResponse.status());
            }
            Object entity = resourceResponse.entity();
            if (entity == null) {
                return "";
            }
            return new String(serialize(entity), StandardCharsets.UTF_8);
        } catch (ApiException e) {
            throw new IOException("Request failed with status " + e.status(), e);
        } finally {
            requestScope.close();
        }
    }

    /**
     * Converts the response entity to the bytes written to the client. Models are written as
     * JSON, streams of models as a JSON array.
     */
    private byte[] serialize(Object entity) throws IOException {
        if (entity instanceof String text) {
            return text.getBytes(StandardCharsets.UTF_8);
        } else if (entity instanceof byte[] bytes) {
            return bytes;
        } else if (entity instanceof Stream<?> stream) {
            return writeJson(stream);
        } else {
            return objectMapper.writeValueAsBytes(entity);
        }
    }

    private byte[] writeJson(Stream<?> stream) throws IOException {
        ByteArrayOutputStream output = new ByteArrayOutputStream();
        try (stream; var generator = objectMapper.createGenerator(output)) {
            generator.writeStartArray();
            for (var it = stream.iterator(); it.hasNext();) {
                objectMapper.writeValue(generator, it.next());
            }
            generator.writeEndArray();
        }
        return output.toByteArray();
    }

}
