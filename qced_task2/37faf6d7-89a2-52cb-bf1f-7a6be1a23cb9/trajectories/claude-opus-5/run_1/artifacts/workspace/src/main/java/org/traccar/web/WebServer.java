/*
 * Copyright 2012 - 2026 Anton Tananaev (anton@traccar.org)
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

import com.google.inject.Injector;
import io.helidon.http.HeaderNames;
import io.helidon.http.Method;
import io.helidon.http.PathMatchers;
import io.helidon.http.Status;
import io.helidon.webclient.api.WebClient;
import io.helidon.webserver.WebServerConfig;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.HttpRouting;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.websocket.WsRouting;
import org.traccar.BaseProtocol;
import org.traccar.LifecycleObject;
import org.traccar.api.ApiService;
import org.traccar.api.AsyncSocket;
import org.traccar.api.MediaFilter;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.protocol.OsmAndProtocol;

import java.io.IOException;
import java.net.InetAddress;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.Path;
import java.nio.file.Paths;

public class WebServer implements LifecycleObject {

    private final io.helidon.webserver.WebServer server;
    private McpServerHolder mcpServerHolder;
    private WebRequestLog requestLog;

    public WebServer(Injector injector, Config config) throws IOException {
        HttpRouting.Builder routing = HttpRouting.builder();

        if (config.hasKey(Keys.WEB_REQUEST_LOG_PATH)) {
            requestLog = new WebRequestLog(config.getString(Keys.WEB_REQUEST_LOG_PATH));
            routing.addFilter(requestLog);
        }

        String cache = config.getString(Keys.WEB_CACHE_CONTROL);
        var textFormatter = injector.getInstance(OverrideTextFormatter.class);

        Path base = Paths.get(config.getString(Keys.WEB_PATH)).toRealPath(LinkOption.NOFOLLOW_LINKS);
        Path override = Paths.get(config.getString(Keys.WEB_OVERRIDE));
        Files.createDirectories(override);

        WebFiles appFiles = new WebFiles(base, cache, textFormatter);
        WebFiles overrideFiles = new WebFiles(
                override.toRealPath(LinkOption.NOFOLLOW_LINKS), cache, textFormatter);

        routing.any(new OverrideFileHandler(overrideFiles, appFiles));
        register(routing, "/override", files(overrideFiles));
        register(routing, "/.well-known", injector.getInstance(WellKnownHandler.class));

        initApi(injector, config, routing);
        if (config.getBoolean(Keys.WEB_CONSOLE)) {
            initConsole(config, routing);
        }
        initClientProxy(injector, config, routing);

        routing.any((request, response) -> appFiles.serve(request, response, request.path().path()));

        WebServerConfig.Builder builder = io.helidon.webserver.WebServer.builder()
                .port(config.getInteger(Keys.WEB_PORT))
                .routing(routing)
                .addRouting(WsRouting.builder().endpoint(
                        "/api/socket", () -> injector.getInstance(AsyncSocket.class)));

        String address = config.getString(Keys.WEB_ADDRESS);
        if (address != null) {
            builder.address(InetAddress.getByName(address));
        }

        server = builder.build();
    }

    /**
     * Registers a handler for a path and everything below it.
     */
    private static void register(HttpRouting.Builder routing, String prefix, Handler handler) {
        routing.any(prefix, handler);
        routing.any(prefix + "/", handler);
        routing.any(prefix + "/{+path}", handler);
    }

    private static Handler files(WebFiles files) {
        return (request, response) -> files.serve(request, response, relativePath(request));
    }

    /**
     * Path of a request relative to the prefix it was registered under.
     */
    public static String relativePath(ServerRequest request) {
        return request.path().pathParameters().first("path").map(path -> "/" + path).orElse("/");
    }

    private void initApi(Injector injector, Config config, HttpRouting.Builder routing) {
        if (config.getString(Keys.MEDIA_PATH) != null) {
            register(routing, "/api/media", injector.getInstance(MediaFilter.class));
        }

        if (config.getBoolean(Keys.WEB_MCP_ENABLE)) {
            mcpServerHolder = injector.getInstance(McpServerHolder.class);
            routing.any(McpServerHolder.PATH, mcpServerHolder);
            routing.any(McpServerHolder.PATH + "/", mcpServerHolder.authorization());
            routing.any(McpServerHolder.PATH + "/{+path}", mcpServerHolder.authorization());
        }

        register(routing, "/api", injector.getInstance(ApiService.class));
    }

    private void initConsole(Config config, HttpRouting.Builder routing) {
        routing.any("/console", (request, response) -> {
            response.status(Status.FOUND_302);
            response.header(HeaderNames.LOCATION, "/console/");
            response.send();
        });
        ConsoleHandler console = new ConsoleHandler(config);
        routing.any("/console/", console);
        routing.any("/console/{+path}", console);
    }

    private void initClientProxy(Injector injector, Config config, HttpRouting.Builder routing) {
        int port = config.getInteger(
                Keys.PROTOCOL_PORT.withPrefix(BaseProtocol.nameFromClass(OsmAndProtocol.class)));
        if (port > 0) {
            Handler proxy = new ClientProxyHandler(injector.getInstance(WebClient.class), port);
            routing.route(Method.POST, PathMatchers.exact("/"), proxy);
            register(routing, "/client-proxy", proxy);
        }
    }

    @Override
    public void start() throws Exception {
        server.start();
    }

    @Override
    public void stop() throws Exception {
        server.stop();
        if (mcpServerHolder != null) {
            mcpServerHolder.close();
        }
        if (requestLog != null) {
            requestLog.close();
        }
    }

}
