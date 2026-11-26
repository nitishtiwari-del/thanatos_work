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

import com.fasterxml.jackson.databind.ObjectMapper;
import com.google.inject.Injector;
import io.helidon.http.HeaderNames;
import io.helidon.http.Headers;
import io.helidon.http.HttpPrologue;
import io.helidon.webserver.http.HttpRouting;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.BaseProtocol;
import org.traccar.LifecycleObject;
import org.traccar.api.ApiContext;
import org.traccar.api.ApiRouter;
import org.traccar.api.AsyncSocket;
import org.traccar.api.SocketHandler;
import org.traccar.api.WebRequestScope;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.HttpClient;
import org.traccar.helper.SessionHelper;
import org.traccar.protocol.OsmAndProtocol;
import org.traccar.session.ConnectionManager;
import org.traccar.storage.Storage;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import java.io.IOException;
import java.nio.file.Path;
import java.security.GeneralSecurityException;
import java.util.List;

/**
 * Web server of the application. Serves the API, the web application, the database console, the
 * OpenID documents, the client proxy and the socket connections of the web application.
 */
public class WebServer implements LifecycleObject {

    private static final Logger LOGGER = LoggerFactory.getLogger(WebServer.class);

    public static final String PATH_API = "/api";
    public static final String PATH_MEDIA = "/api/media";
    public static final String PATH_WELL_KNOWN = "/.well-known";
    public static final String PATH_CONSOLE = "/console";
    public static final String PATH_CLIENT_PROXY = "/client-proxy";

    private final io.helidon.webserver.WebServer server;
    private final McpHandler mcpHandler;
    private final ConsoleHandler consoleHandler;

    private final WebRequestScope requestScope;
    private final Injector injector;

    @Inject
    public WebServer(Injector injector, Config config) throws IOException {
        this.injector = injector;
        this.requestScope = injector.getInstance(WebRequestScope.class);
        ObjectMapper objectMapper = injector.getInstance(ObjectMapper.class);
        LoginService loginService = injector.getInstance(LoginService.class);
        ApiRouter apiRouter = injector.getInstance(ApiRouter.class);

        HttpRouting.Builder routing = HttpRouting.builder();

        routing.addFilter((chain, request, response) -> {
            requestScope.open();
            try {
                chain.proceed();
            } finally {
                requestScope.close();
            }
        });

        if (config.hasKey(Keys.WEB_REQUEST_LOG_PATH)) {
            routing.addFilter(new WebRequestLog(
                    Path.of(config.getString(Keys.WEB_REQUEST_LOG_PATH)),
                    injector.getInstance(SessionManager.class)));
        }

        if (config.getBoolean(Keys.WEB_MCP_ENABLE)) {
            mcpHandler = new McpHandler(objectMapper, loginService,
                    injector.getInstance(McpToolRegistry.class), apiRouter);
            routing.any(McpHandler.PATH, mcpHandler::handle);
        } else {
            mcpHandler = null;
        }

        routing.any(SocketHandler.PATH, injector.getInstance(SocketHandler.class));

        String mediaPath = config.getString(Keys.MEDIA_PATH);
        if (mediaPath != null) {
            MediaHandler mediaHandler = injector.getInstance(MediaHandler.class);
            routing.any(PATH_MEDIA, mediaHandler::handle);
            routing.any(PATH_MEDIA + "/*", mediaHandler::handle);
        }

        routing.any(PATH_API, apiRouter::handle);
        routing.any(PATH_API + "/*", apiRouter::handle);

        routing.any(PATH_WELL_KNOWN, injector.getInstance(WellKnownHandler.class)::handle);
        routing.any(PATH_WELL_KNOWN + "/*", injector.getInstance(WellKnownHandler.class)::handle);

        if (config.getBoolean(Keys.WEB_CONSOLE)) {
            consoleHandler = new ConsoleHandler(config);
            routing.any(PATH_CONSOLE, consoleHandler::handle);
            routing.any(PATH_CONSOLE + "/*", consoleHandler::handle);
        } else {
            consoleHandler = null;
        }

        initClientProxy(injector, config, routing);
        StaticContentHandler staticContentHandler =
                injector.getInstance(StaticContentHandler.class);
        routing.any("/*", staticContentHandler::handle);

        var builder = io.helidon.webserver.WebServer.builder().routing(routing);
        String address = config.getString(Keys.WEB_ADDRESS);
        if (address != null) {
            builder.host(address);
        }
        builder.port(config.getInteger(Keys.WEB_PORT));
        builder.addProtocol(new SocketProtocolConfig(socketListenerFactory(injector)));
        server = builder.build();
    }

    /**
     * Registers the client proxy when the protocol that accepts its requests is enabled, and the
     * root of the application with it, which the protocol answers as well.
     */
    private ClientProxyHandler initClientProxy(Injector injector, Config config, HttpRouting.Builder routing)
            throws IOException {
        int port = config.getInteger(
                Keys.PROTOCOL_PORT.withPrefix(BaseProtocol.nameFromClass(OsmAndProtocol.class)));
        if (port <= 0) {
            return null;
        }
        ClientProxyHandler handler = new ClientProxyHandler(
                injector.getInstance(HttpClient.class), port);
        routing.any(PATH_CLIENT_PROXY, handler);
        routing.any(PATH_CLIENT_PROXY + "/*", handler);
        routing.post("/", (request, response)
                -> handler.forward(request, response, PATH_CLIENT_PROXY + "/"));
        return handler;
    }

    /**
     * Connections of the socket endpoint. Each request of an upgrade resolves the user of its own
     * connection, so the connection is created per request.
     */
    private SocketListenerFactory socketListenerFactory(Injector injector) {
        ObjectMapper objectMapper = injector.getInstance(ObjectMapper.class);
        ConnectionManager connectionManager = injector.getInstance(ConnectionManager.class);
        Storage storage = injector.getInstance(Storage.class);
        LoginService loginService = injector.getInstance(LoginService.class);
        SessionManager sessionManager = injector.getInstance(SessionManager.class);
        return (prologue, headers) -> {
            Long userId = resolveSocketUser(loginService, sessionManager, prologue, headers);
            return userId == null ? null
                    : new AsyncSocket(objectMapper, connectionManager, storage, userId);
        };
    }

    /**
     * User the request of an upgrade carries. The credentials are read the way the original read
     * them: an API token of the request or the session of the cookie.
     */
    private Long resolveSocketUser(
            LoginService loginService, SessionManager sessionManager, HttpPrologue prologue,
            Headers headers) {
        if (prologue.hasQuery()) {
            List<String> tokens = prologue.query().all("token", List::of);
            if (!tokens.isEmpty()) {
                try {
                    LoginResult loginResult = loginService.login(tokens.get(0));
                    if (loginResult != null && loginResult.getUser() != null) {
                        return loginResult.getUser().getId();
                    }
                } catch (StorageException | GeneralSecurityException | IOException e) {
                    throw new IllegalArgumentException("Socket authentication failed", e);
                }
            }
        }
        List<String> cookies = ApiContext.parseCookies(
                headers.first(HeaderNames.COOKIE).orElse(null)).get(SessionManager.COOKIE_NAME);
        WebSession session = cookies == null || cookies.isEmpty() ? null
                : sessionManager.getSession(cookies.get(0), false);
        if (session != null && SessionHelper.isSessionOriginValid(session,
                headers.first(HeaderNames.ORIGIN).orElse(null),
                headers.first(HeaderNames.HOST).orElse(null))) {
            return (Long) session.getAttribute(SessionHelper.USER_ID_KEY);
        }
        return null;
    }

    @Override
    public void start() throws Exception {
        server.start();
        LOGGER.info("Started web server on port {}", server.port());
    }

    @Override
    public void stop() throws Exception {
        server.stop();
        if (mcpHandler != null) {
            mcpHandler.close();
        }
        if (consoleHandler != null) {
            consoleHandler.stop();
        }
    }

}
