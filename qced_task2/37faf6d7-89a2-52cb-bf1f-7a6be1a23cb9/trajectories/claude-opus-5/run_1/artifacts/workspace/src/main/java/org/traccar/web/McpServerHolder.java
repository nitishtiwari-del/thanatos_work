/*
 * Copyright 2025 - 2026 Anton Tananaev (anton@traccar.org)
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

import com.fasterxml.jackson.databind.ObjectMapper;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import io.modelcontextprotocol.json.jackson2.JacksonMcpJsonMapper;
import io.modelcontextprotocol.server.McpAsyncServer;
import io.modelcontextprotocol.server.McpServer;
import io.modelcontextprotocol.server.McpServerFeatures;
import io.modelcontextprotocol.spec.McpSchema;
import org.traccar.api.security.LoginService;
import reactor.core.publisher.Mono;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;

@Singleton
public class McpServerHolder implements Handler, AutoCloseable {

    public static final String PATH = "/api/mcp";

    private static final McpSchema.ToolAnnotations READ_ONLY_ANNOTATIONS = new McpSchema.ToolAnnotations(
            null, true, false, true, false, null);

    private final McpApiInvoker apiInvoker;

    private final McpTransport transport;
    private final McpAuthFilter authFilter;
    private final McpAsyncServer server;

    @Inject
    public McpServerHolder(
            ObjectMapper objectMapper, McpToolRegistry toolRegistry, McpApiInvoker apiInvoker,
            LoginService loginService) {

        this.apiInvoker = apiInvoker;

        transport = new McpTransport(new JacksonMcpJsonMapper(objectMapper));
        authFilter = new McpAuthFilter(loginService);

        var capabilities = McpSchema.ServerCapabilities.builder()
                .tools(true)
                .resources(false, true)
                .prompts(true)
                .build();

        server = McpServer.async(transport)
                .serverInfo("traccar-mcp", "1.0.0")
                .capabilities(capabilities)
                .tools(toolRegistry.getTools().stream().map(this::createApiTool).toList())
                .build();
    }

    private McpServerFeatures.AsyncToolSpecification createApiTool(McpToolRegistry.McpApiTool tool) {

        var toolSchema = McpSchema.Tool.builder(tool.name(), tool.inputSchema())
                .title(tool.title())
                .annotations(READ_ONLY_ANNOTATIONS)
                .build();

        return McpServerFeatures.AsyncToolSpecification.builder()
                .tool(toolSchema)
                .callHandler((context, request) -> {
                    try {
                        String authorization =
                                (String) context.transportContext().get(McpAuthorization.ATTRIBUTE_AUTHORIZATION);
                        String body = apiInvoker.get(tool.path(), request.arguments(), authorization);
                        return Mono.just(McpSchema.CallToolResult.builder().addTextContent(body).build());
                    } catch (RuntimeException e) {
                        return Mono.just(McpSchema.CallToolResult.builder()
                                .addTextContent(e.getMessage())
                                .isError(true)
                                .build());
                    }
                })
                .build();
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        if (authFilter.authorize(request, response)) {
            transport.handle(request, response);
        }
    }

    /**
     * Guards the paths below the endpoint, which the protocol itself does not serve.
     */
    public Handler authorization() {
        return (request, response) -> {
            if (authFilter.authorize(request, response)) {
                response.next();
            }
        };
    }

    @Override
    public void close() throws Exception {
        server.close();
    }

}
