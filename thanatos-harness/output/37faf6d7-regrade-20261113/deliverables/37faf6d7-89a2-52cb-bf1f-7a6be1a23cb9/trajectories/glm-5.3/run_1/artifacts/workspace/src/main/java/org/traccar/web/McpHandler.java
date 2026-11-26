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

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.ApiRouter;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CountDownLatch;

/**
 * Serves the Model Context Protocol endpoint. Clients authenticate with an API token, open a
 * session with the initialize request and call the tools the API offers.
 */
public class McpHandler implements AutoCloseable {

    private static final Logger LOGGER = LoggerFactory.getLogger(McpHandler.class);

    public static final String PATH = "/api/mcp";

    private static final String JSON_MEDIA_TYPE = "application/json";
    private static final String STREAM_MEDIA_TYPE = "text/event-stream";
    private static final String PROTOCOL_VERSION = "2025-11-25";

    private final ObjectMapper objectMapper;
    private final LoginService loginService;
    private final McpToolRegistry toolRegistry;
    private final ApiRouter apiRouter;

    private final Map<String, McpSession> sessions = new ConcurrentHashMap<>();

    private record McpSession(String id, long userId, String authorization, CountDownLatch closed) {
    }

    public McpHandler(
            ObjectMapper objectMapper, LoginService loginService, McpToolRegistry toolRegistry,
            ApiRouter apiRouter) {
        this.objectMapper = objectMapper;
        this.loginService = loginService;
        this.toolRegistry = toolRegistry;
        this.apiRouter = apiRouter;
    }

    @Override
    public void close() {
        sessions.clear();
    }

    public void handle(ServerRequest request, ServerResponse response) throws Exception {
        String authorization = request.headers().first(HeaderNames.AUTHORIZATION).orElse(null);
        if (authorization == null || authorization.isBlank()) {
            unauthorized(request, response, "Missing Authorization header");
            return;
        }
        String[] parts = authorization.split(" ", 2);
        if (parts.length != 2 || !parts[0].toLowerCase(Locale.ROOT).equals("bearer") || parts[1].isBlank()) {
            unauthorized(request, response, "Authorization header must be a Bearer token");
            return;
        }
        long userId;
        try {
            LoginResult loginResult = loginService.login(parts[1].trim());
            if (loginResult == null || loginResult.getUser() == null) {
                unauthorized(request, response, "Invalid access token");
                return;
            }
            userId = loginResult.getUser().getId();
        } catch (Exception e) {
            unauthorized(request, response, "Invalid access token");
            return;
        }
        switch (request.prologue().method().name()) {
            case "POST" -> post(request, response, userId, authorization);
            case "DELETE" -> delete(request, response);
            case "GET" -> get(request, response);
            case "OPTIONS" -> {
                response.header("Allow", "GET, HEAD, POST, DELETE, TRACE, OPTIONS");
                WebRequests.send(request, response);
            }
            case "PUT" -> {
                response.status(Status.METHOD_NOT_ALLOWED_405);
                WebRequests.send(request, response);
            }
            default -> {
                response.status(Status.NOT_IMPLEMENTED_501);
                WebRequests.send(request, response);
            }
        }
    }

    /**
     * Handles a message of the protocol. The initialize request opens a session, requests are
     * answered as a single event of a stream and notifications are acknowledged without content.
     */
    private void post(
            ServerRequest request, ServerResponse response, long userId, String authorization)
            throws Exception {
        if (!acceptsStream(request)) {
            failure(request, response, Status.BAD_REQUEST_400,
                    "text/event-stream required in Accept header; application/json required in Accept header");
            return;
        }
        String sessionId = request.headers().first(HeaderNames.create("Mcp-Session-Id")).orElse(null);
        if (sessionId == null) {
            failure(request, response, Status.BAD_REQUEST_400, "Session ID required in mcp-session-id header");
            return;
        }
        McpSession session = sessions.get(sessionId);
        JsonNode message;
        try (InputStream input = request.content().inputStream()) {
            message = objectMapper.readTree(input);
        } catch (IOException e) {
            failure(request, response, Status.BAD_REQUEST_400, "Invalid message format: " + e.getMessage());
            return;
        }
        if (message == null || !message.isObject()) {
            failure(request, response, Status.BAD_REQUEST_400, "Invalid message format: Cannot deserialize "
                    + "value of type `io.modelcontextprotocol.spec.McpSchema$JSONRPCMessage` "
                    + "from Array value");
            return;
        }
        if (!message.path("jsonrpc").asText("").equals("2.0") || !message.has("method")) {
            if (session == null) {
                notFound(request, response, sessionId);
            } else {
                response.status(Status.ACCEPTED_202);
                WebRequests.send(request, response);
            }
            return;
        }
        JsonNode id = message.get("id");
        String method = message.get("method").asText();
        JsonNode params = message.path("params");
        if (method.equals("initialize")) {
            initialize(request, response, id, params, userId, authorization);
            return;
        }
        if (session == null) {
            notFound(request, response, sessionId);
            return;
        }
        stream(request, response, handle(session, id, method, params));
    }

    /**
     * Answers the initialize request with the capabilities of the server and the session id.
     */
    private void initialize(
            ServerRequest request, ServerResponse response, JsonNode id, JsonNode params,
            long userId, String authorization) throws IOException {
        String session = UUID.randomUUID().toString();
        sessions.put(session, new McpSession(
                session, userId, authorization, new CountDownLatch(1)));
        ObjectNode result = objectMapper.createObjectNode();
        result.put("protocolVersion", params.path("protocolVersion").asText(PROTOCOL_VERSION));
        ObjectNode capabilities = result.putObject("capabilities");
        capabilities.putObject("logging");
        capabilities.putObject("prompts").put("listChanged", true);
        capabilities.putObject("resources").put("subscribe", false).put("listChanged", true);
        capabilities.putObject("tools").put("listChanged", true);
        ObjectNode serverInfo = result.putObject("serverInfo");
        serverInfo.put("name", "traccar-mcp");
        serverInfo.put("version", "1.0.0");
        ObjectNode answer = objectMapper.createObjectNode();
        answer.put("jsonrpc", "2.0");
        answer.set("id", id);
        answer.set("result", result);
        response.header(HeaderNames.create("Mcp-Session-Id"), session);
        response.header("Content-Type", JSON_MEDIA_TYPE + ";charset=utf-8");
        WebRequests.send(request, response, objectMapper.writeValueAsBytes(answer));
    }

    /**
     * Handles a request of an open session and returns the JSON-RPC answer.
     */
    private ObjectNode handle(McpSession session, JsonNode id, String method, JsonNode params)
            throws IOException {
        ObjectNode answer = objectMapper.createObjectNode();
        answer.put("jsonrpc", "2.0");
        answer.set("id", id);
        ObjectNode result = objectMapper.createObjectNode();
        switch (method) {
            case "ping" -> {
            }
            case "tools/list" -> result.set("tools", tools());
            case "tools/call" -> {
                String name = params.path("name").asText();
                McpToolRegistry.McpApiTool tool = toolByName(name);
                if (tool == null) {
                    answer.set("error", error(-32602, "Unknown tool: invalid_tool_name",
                            "Tool not found: " + name));
                    return answer;
                }
                String validation = validate(tool, params.path("arguments"));
                if (validation != null) {
                    answer.set("result", callResult(
                            "Tool (" + name + ") input validation failed: " + validation, true));
                    return answer;
                }
                try {
                    String body = apiRouter.invokeGet(
                            tool.path(), arguments(params.path("arguments")), session.authorization());
                    answer.set("result", callResult(body, false));
                } catch (Exception e) {
                    LOGGER.warn("Tool call failed", e);
                    answer.set("result", callResult(e.getMessage(), true));
                }
                return answer;
            }
            case "resources/list" -> result.set("resources", objectMapper.createArrayNode());
            case "resources/templates/list" ->
                    result.set("resourceTemplates", objectMapper.createArrayNode());
            case "prompts/list" -> result.set("prompts", objectMapper.createArrayNode());
            case "prompts/get" -> {
                answer.set("error", error(-32602, "Invalid prompt name",
                        "Prompt not found: " + params.path("name").asText()));
                return answer;
            }
            case "logging/setLevel" -> {
            }
            default -> {
                answer.set("error", error(-32601, "Method not found: " + method, null));
                return answer;
            }
        }
        answer.set("result", result);
        return answer;
    }

    /**
     * Returns the tools of the API in the order they are declared in.
     */
    private ArrayNode tools() {
        ArrayNode list = objectMapper.createArrayNode();
        for (McpToolRegistry.McpApiTool tool : toolRegistry.getTools()) {
            ObjectNode node = objectMapper.createObjectNode();
            node.put("name", tool.name());
            node.put("title", tool.title());
            node.set("inputSchema", objectMapper.valueToTree(tool.inputSchema()));
            list.add(node);
        }
        return list;
    }

    private McpToolRegistry.McpApiTool toolByName(String name) {
        for (McpToolRegistry.McpApiTool tool : toolRegistry.getTools()) {
            if (tool.name().equals(name)) {
                return tool;
            }
        }
        return null;
    }

    /**
     * Validates the arguments of a tool call the way the original reported a tool it could not
     * call. Returns null when the arguments are valid.
     */
    private String validate(McpToolRegistry.McpApiTool tool, JsonNode arguments) {
        if (arguments == null || !arguments.isObject()) {
            return null;
        }
        List<String> errors = new ArrayList<>();
        for (String required : tool.required()) {
            if (!arguments.has(required)) {
                errors.add(": required property '" + required + "' not found");
            }
        }
        for (var entry = arguments.fields(); entry.hasNext();) {
            var field = entry.next();
            JsonNode value = field.getValue();
            String type = tool.type(field.getKey());
            if (type != null && !value.isNull() && !matches(type, value)) {
                errors.add("/" + field.getKey() + ": " + typeName(value) + " found, " + type + " expected");
            }
        }
        return errors.isEmpty() ? null
                : "Validation failed: JSON schema validation errors: [" + String.join(", ", errors) + "]";
    }

    /**
     * Returns the query parameters of the tool call.
     */
    private Map<String, List<String>> arguments(JsonNode arguments) {
        Map<String, List<String>> parameters = new LinkedHashMap<>();
        if (arguments != null && arguments.isObject()) {
            for (var entry = arguments.fields(); entry.hasNext();) {
                var field = entry.next();
                JsonNode value = field.getValue();
                if (value.isArray()) {
                    List<String> values = new ArrayList<>();
                    for (JsonNode item : value) {
                        values.add(item.asText());
                    }
                    parameters.put(field.getKey(), values);
                } else if (!value.isNull()) {
                    parameters.put(field.getKey(), List.of(value.asText()));
                }
            }
        }
        return parameters;
    }

    private boolean matches(String type, JsonNode value) {
        return switch (type) {
            case "string" -> value.isTextual();
            case "integer" -> value.isIntegralNumber();
            case "number" -> value.isNumber();
            case "boolean" -> value.isBoolean();
            case "array" -> value.isArray();
            case "object" -> value.isObject();
            default -> true;
        };
    }

    private String typeName(JsonNode value) {
        if (value.isTextual()) {
            return "string";
        } else if (value.isIntegralNumber()) {
            return "integer";
        } else if (value.isNumber()) {
            return "number";
        } else if (value.isBoolean()) {
            return "boolean";
        } else if (value.isArray()) {
            return "array";
        }
        return "object";
    }

    private ObjectNode callResult(String text, boolean error) {
        ObjectNode result = objectMapper.createObjectNode();
        ArrayNode content = result.putArray("content");
        ObjectNode item = content.addObject();
        item.put("type", "text");
        item.put("text", text);
        if (error) {
            result.put("isError", true);
        }
        return result;
    }

    private ObjectNode error(int code, String message, String data) {
        ObjectNode error = objectMapper.createObjectNode();
        error.put("code", code);
        error.put("message", message);
        if (data != null) {
            error.put("data", data);
        }
        return error;
    }

    /**
     * Sends a JSON-RPC answer as a single event of a stream, the way the original answered
     * requests of an open session.
     */
    private void stream(
            ServerRequest request, ServerResponse response, ObjectNode answer) throws IOException {
        response.header("Content-Type", STREAM_MEDIA_TYPE + ";charset=utf-8");
        response.header("Cache-Control", "no-cache");
        WebRequests.send(request, response, ("id: " + UUID.randomUUID() + "\nevent: message\ndata: "
                + objectMapper.writeValueAsString(answer) + "\n\n").getBytes(StandardCharsets.UTF_8));
    }

    /**
     * Terminates the session of the request.
     */
    private void delete(ServerRequest request, ServerResponse response) {
        String sessionId = request.headers().first(HeaderNames.create("Mcp-Session-Id")).orElse(null);
        if (sessionId == null) {
            response.status(Status.BAD_REQUEST_400);
            WebRequests.send(request, response);
            return;
        }
        McpSession session = sessions.remove(sessionId);
        if (session == null) {
            response.status(Status.NOT_FOUND_404);
            WebRequests.send(request, response);
            return;
        }
        session.closed().countDown();
        response.status(Status.OK_200);
        WebRequests.send(request, response);
    }

    /**
     * Holds the stream of the session open for messages the server sends.
     */
    private void get(ServerRequest request, ServerResponse response) {
        String sessionId = request.headers().first(HeaderNames.create("Mcp-Session-Id")).orElse(null);
        McpSession session = sessions.get(sessionId);
        if (session == null) {
            response.status(Status.NOT_FOUND_404);
            WebRequests.send(request, response);
            return;
        }
        try {
            session.closed().await();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    private boolean acceptsStream(ServerRequest request) {
        String accept = request.headers().first(HeaderNames.ACCEPT).orElse("");
        boolean acceptsJson = false;
        boolean acceptsStream = false;
        for (String entry : accept.split(",")) {
            String type = entry.split(";", 2)[0].trim();
            if (type.equals(JSON_MEDIA_TYPE)) {
                acceptsJson = true;
            } else if (type.equals(STREAM_MEDIA_TYPE)) {
                acceptsStream = true;
            }
        }
        return acceptsJson && acceptsStream;
    }

    /**
     * Reports the failure of a message the way the original reported it.
     */
    private void failure(
            ServerRequest request, ServerResponse response, Status status, String message)
            throws IOException {
        response.status(status);
        response.header("Content-Type", JSON_MEDIA_TYPE + ";charset=utf-8");
        WebRequests.send(request, response, objectMapper.writeValueAsBytes(new McpError(message)));
    }

    /**
     * Reports a request the session of is not known.
     */
    private void notFound(
            ServerRequest request, ServerResponse response, String sessionId) throws IOException {
        failure(request, response, Status.NOT_FOUND_404, "Session not found: " + sessionId);
    }

    private void unauthorized(ServerRequest request, ServerResponse response, String message)
            throws IOException {
        response.status(Status.UNAUTHORIZED_401);
        response.header(HeaderNames.WWW_AUTHENTICATE, "Bearer error=\"invalid_token\"");
        response.header("Content-Type", JSON_MEDIA_TYPE);
        WebRequests.send(request, response, ("{\"error\":\"unauthorized\",\"error_description\":\"" + message + "\"}")
                .getBytes(StandardCharsets.UTF_8));
    }

    /**
     * Failure of the protocol. The original reported it with the error it carried, so the answer
     * carries the same fields.
     */
    public static final class McpError extends RuntimeException {

        private final Object jsonRpcError = null;

        public McpError(String message) {
            super(message);
        }

        public Object getJsonRpcError() {
            return jsonRpcError;
        }

    }

}
