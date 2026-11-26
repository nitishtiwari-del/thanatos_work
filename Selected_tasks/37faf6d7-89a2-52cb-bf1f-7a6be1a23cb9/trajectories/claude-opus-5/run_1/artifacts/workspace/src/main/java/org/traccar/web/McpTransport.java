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
package org.traccar.web;

import io.helidon.http.HeaderName;
import io.helidon.http.HeaderNames;
import io.helidon.http.Method;
import io.helidon.http.Status;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import io.modelcontextprotocol.common.McpTransportContext;
import io.modelcontextprotocol.json.McpJsonMapper;
import io.modelcontextprotocol.json.TypeRef;
import io.modelcontextprotocol.spec.McpError;
import io.modelcontextprotocol.spec.McpSchema;
import io.modelcontextprotocol.spec.McpStreamableServerSession;
import io.modelcontextprotocol.spec.McpStreamableServerTransport;
import io.modelcontextprotocol.spec.McpStreamableServerTransportProvider;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

import java.io.IOException;
import java.io.OutputStream;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CountDownLatch;

/**
 * Streamable HTTP transport of the Model Context Protocol server.
 */
public class McpTransport implements McpStreamableServerTransportProvider, Handler {

    private static final Logger LOGGER = LoggerFactory.getLogger(McpTransport.class);

    private static final HeaderName SESSION_ID = HeaderNames.create("Mcp-Session-Id");
    private static final HeaderName LAST_EVENT_ID = HeaderNames.create("Last-Event-ID");

    private static final String APPLICATION_JSON = "application/json";
    private static final String TEXT_EVENT_STREAM = "text/event-stream";

    private final McpJsonMapper jsonMapper;
    private final Map<String, McpStreamableServerSession> sessions = new ConcurrentHashMap<>();

    private McpStreamableServerSession.Factory sessionFactory;

    public McpTransport(McpJsonMapper jsonMapper) {
        this.jsonMapper = jsonMapper;
    }

    @Override
    public void setSessionFactory(McpStreamableServerSession.Factory sessionFactory) {
        this.sessionFactory = sessionFactory;
    }

    @Override
    public Mono<Void> notifyClients(String method, Object params) {
        return Flux.fromIterable(sessions.values())
                .flatMap(session -> session.sendNotification(method, params)
                        .doOnError(e -> LOGGER.warn("Failed to send a notification", e))
                        .onErrorComplete())
                .then();
    }

    @Override
    public Mono<Void> closeGracefully() {
        return Flux.fromIterable(sessions.values())
                .flatMap(McpStreamableServerSession::closeGracefully)
                .then();
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        Method method = request.prologue().method();
        if (method.equals(Method.POST)) {
            post(request, response);
        } else if (method.equals(Method.GET)) {
            get(request, response);
        } else if (method.equals(Method.DELETE)) {
            delete(request, response);
        } else {
            WebErrorPage.send(request, response, Status.METHOD_NOT_ALLOWED_405.code());
        }
    }

    /**
     * Carries the authorization of the request to the tool handlers.
     */
    private static McpTransportContext context(ServerRequest request) {
        return request.context()
                .get(McpAuthorization.class)
                .map(authorization -> McpTransportContext.create(Map.of(
                        McpAuthorization.ATTRIBUTE_USER_ID, authorization.userId(),
                        McpAuthorization.ATTRIBUTE_AUTHORIZATION, authorization.header())))
                .orElse(McpTransportContext.EMPTY);
    }

    private void post(ServerRequest request, ServerResponse response) {
        String accept = request.headers().first(HeaderNames.ACCEPT).orElse("");
        if (!accept.contains(APPLICATION_JSON) || !accept.contains(TEXT_EVENT_STREAM)) {
            error(response, Status.BAD_REQUEST_400, "Accept header must include "
                    + APPLICATION_JSON + " and " + TEXT_EVENT_STREAM);
            return;
        }
        String contentType = request.headers().first(HeaderNames.CONTENT_TYPE).orElse("");
        if (!contentType.contains(APPLICATION_JSON)) {
            error(response, Status.BAD_REQUEST_400, "Content-Type must be " + APPLICATION_JSON);
            return;
        }

        McpSchema.JSONRPCMessage message;
        try {
            message = McpSchema.deserializeJsonRpcMessage(jsonMapper, request.content().as(String.class));
        } catch (IOException e) {
            error(response, Status.BAD_REQUEST_400, e.getMessage());
            return;
        }

        if (message instanceof McpSchema.JSONRPCRequest jsonRpcRequest
                && McpSchema.METHOD_INITIALIZE.equals(jsonRpcRequest.method())) {
            initialize(response, jsonRpcRequest);
            return;
        }

        McpStreamableServerSession session = session(request, response);
        if (session == null) {
            return;
        }

        McpTransportContext context = context(request);
        if (message instanceof McpSchema.JSONRPCResponse jsonRpcResponse) {
            session.accept(jsonRpcResponse).contextWrite(ctx -> ctx.put(McpTransportContext.KEY, context)).block();
            response.status(Status.ACCEPTED_202);
            response.send();
        } else if (message instanceof McpSchema.JSONRPCNotification notification) {
            session.accept(notification).contextWrite(ctx -> ctx.put(McpTransportContext.KEY, context)).block();
            response.status(Status.ACCEPTED_202);
            response.send();
        } else if (message instanceof McpSchema.JSONRPCRequest jsonRpcRequest) {
            response.header(HeaderNames.CONTENT_TYPE, TEXT_EVENT_STREAM + ";charset=utf-8");
            response.header(HeaderNames.CACHE_CONTROL, "no-cache");
            try (OutputStream output = response.outputStream()) {
                session.responseStream(jsonRpcRequest, new EventStream(session.getId(), output))
                        .contextWrite(ctx -> ctx.put(McpTransportContext.KEY, context))
                        .block();
            } catch (IOException e) {
                throw new UncheckedIOException(e);
            }
        } else {
            error(response, Status.BAD_REQUEST_400, "Unknown message type");
        }
    }

    private void initialize(ServerResponse response, McpSchema.JSONRPCRequest jsonRpcRequest) {
        McpSchema.InitializeRequest initializeRequest = jsonMapper.convertValue(
                jsonRpcRequest.params(), McpSchema.InitializeRequest.class);
        McpStreamableServerSession.McpStreamableServerSessionInit init =
                sessionFactory.startSession(initializeRequest);
        sessions.put(init.session().getId(), init.session());
        McpSchema.InitializeResult result = init.initResult().block();

        response.header(SESSION_ID, init.session().getId());
        response.header(HeaderNames.CONTENT_TYPE, APPLICATION_JSON + ";charset=utf-8");
        send(response, McpSchema.JSONRPCResponse.result(jsonRpcRequest.id(), result));
    }

    private void get(ServerRequest request, ServerResponse response) {
        String accept = request.headers().first(HeaderNames.ACCEPT).orElse("");
        if (!accept.contains(TEXT_EVENT_STREAM)) {
            error(response, Status.BAD_REQUEST_400, "Accept header must include " + TEXT_EVENT_STREAM);
            return;
        }
        McpStreamableServerSession session = session(request, response);
        if (session == null) {
            return;
        }

        response.header(HeaderNames.CONTENT_TYPE, TEXT_EVENT_STREAM + ";charset=utf-8");
        response.header(HeaderNames.CACHE_CONTROL, "no-cache");
        String lastEventId = request.headers().first(LAST_EVENT_ID).orElse(null);
        try (OutputStream output = response.outputStream()) {
            EventStream stream = new EventStream(session.getId(), output);
            if (lastEventId != null) {
                session.replay(lastEventId)
                        .flatMap(message -> stream.sendMessage(message, session.getId()))
                        .blockLast();
            } else {
                var listening = session.listeningStream(stream);
                try {
                    stream.await();
                } finally {
                    listening.close();
                }
            }
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    private void delete(ServerRequest request, ServerResponse response) {
        McpStreamableServerSession session = session(request, response);
        if (session == null) {
            return;
        }
        sessions.remove(session.getId());
        session.delete().block();
        response.send();
    }

    private McpStreamableServerSession session(ServerRequest request, ServerResponse response) {
        String sessionId = request.headers().first(SESSION_ID).orElse(null);
        if (sessionId == null) {
            error(response, Status.BAD_REQUEST_400, "Session ID required in Mcp-Session-Id header");
            return null;
        }
        McpStreamableServerSession session = sessions.get(sessionId);
        if (session == null) {
            error(response, Status.NOT_FOUND_404, "Session not found: " + sessionId);
            return null;
        }
        return session;
    }

    private void error(ServerResponse response, Status status, String message) {
        response.status(status);
        response.header(HeaderNames.CONTENT_TYPE, APPLICATION_JSON + ";charset=utf-8");
        send(response, McpError.builder(McpSchema.ErrorCodes.INTERNAL_ERROR).message(message).build());
    }

    private void send(ServerResponse response, Object payload) {
        try {
            response.send(jsonMapper.writeValueAsBytes(payload));
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    /**
     * Writes server sent events of one exchange to the response body.
     */
    private final class EventStream implements McpStreamableServerTransport {

        private final String id;
        private final OutputStream output;
        private final CountDownLatch completion = new CountDownLatch(1);

        private EventStream(String id, OutputStream output) {
            this.id = id;
            this.output = output;
        }

        @Override
        public Mono<Void> sendMessage(McpSchema.JSONRPCMessage message) {
            return sendMessage(message, id);
        }

        @Override
        public Mono<Void> sendMessage(McpSchema.JSONRPCMessage message, String messageId) {
            return Mono.fromRunnable(() -> {
                try {
                    String event = "id: " + messageId + "\nevent: message\ndata: "
                            + jsonMapper.writeValueAsString(message) + "\n\n";
                    synchronized (output) {
                        output.write(event.getBytes(StandardCharsets.UTF_8));
                        output.flush();
                    }
                } catch (IOException e) {
                    throw new UncheckedIOException(e);
                }
            });
        }

        @Override
        public <T> T unmarshalFrom(Object value, TypeRef<T> type) {
            return jsonMapper.convertValue(value, type);
        }

        @Override
        public Mono<Void> closeGracefully() {
            completion.countDown();
            return Mono.empty();
        }

        @Override
        public void close() {
            completion.countDown();
        }

        private void await() {
            try {
                completion.await();
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
            }
        }

    }

}
