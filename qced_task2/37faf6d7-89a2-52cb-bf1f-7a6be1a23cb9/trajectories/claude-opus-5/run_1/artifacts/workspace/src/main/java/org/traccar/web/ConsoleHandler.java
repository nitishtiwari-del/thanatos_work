/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.h2.server.web.ConnectionInfo;
import org.h2.server.web.PageParser;
import org.h2.server.web.WebServer;
import org.h2.util.NetworkConnectionInfo;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.config.Config;
import org.traccar.config.Keys;

import java.io.IOException;
import java.io.OutputStream;
import java.io.OutputStreamWriter;
import java.io.PrintWriter;
import java.io.UncheckedIOException;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.Iterator;
import java.util.Map;
import java.util.Properties;

/**
 * Database console. The console is implemented by H2 with a package private API, so it is driven through reflection.
 */
public class ConsoleHandler implements Handler {

    private static final Logger LOGGER = LoggerFactory.getLogger(ConsoleHandler.class);

    private final WebServer server;

    public ConsoleHandler(Config config) {
        server = new WebServer();
        try {
            invoke(WebServer.class, "setAllowChunked", server, new Class<?>[] {boolean.class}, false);
            server.init();
            invoke(WebServer.class, "updateSetting", server, new Class<?>[] {ConnectionInfo.class},
                    new ConnectionInfo("Traccar|"
                            + config.getString(Keys.DATABASE_DRIVER) + "|"
                            + config.getString(Keys.DATABASE_URL) + "|"
                            + config.getString(Keys.DATABASE_USER)));
            invoke(WebServer.class, "setAllowOthers", server, new Class<?>[] {boolean.class}, true);
        } catch (ReflectiveOperationException e) {
            LOGGER.warn("Console reflection error", e);
        }
    }

    private static Object invoke(
            Class<?> owner, String name, Object instance, Class<?>[] types, Object... arguments)
            throws ReflectiveOperationException {
        Method method = owner.getDeclaredMethod(name, types);
        method.setAccessible(true);
        return method.invoke(instance, arguments);
    }

    private Object createApplication(Object session, Properties attributes) throws ReflectiveOperationException {
        Class<?> appClass = Class.forName("org.h2.server.web.WebApp");
        Constructor<?> constructor = appClass.getDeclaredConstructor(WebServer.class);
        constructor.setAccessible(true);
        Object application = constructor.newInstance(server);
        invoke(appClass, "setSession", application,
                new Class<?>[] {Class.forName("org.h2.server.web.WebSession"), Properties.class},
                session, attributes);
        return application;
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        try {
            process(request, response);
        } catch (ReflectiveOperationException e) {
            LOGGER.warn("Console reflection error", e);
            WebErrorPage.send(request, response, Status.INTERNAL_SERVER_ERROR_500.code());
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    private void process(ServerRequest request, ServerResponse response)
            throws ReflectiveOperationException, IOException {
        String path = request.path().pathParameters().first("path").orElse("");

        Properties attributes = new Properties();
        request.query().names().forEach(name -> attributes.put(name, request.query().first(name).orElse("")));

        Object session = null;
        String sessionId = attributes.getProperty("jsessionid");
        if (sessionId != null) {
            session = invoke(WebServer.class, "getSession", server, new Class<?>[] {String.class}, sessionId);
        }

        Object application = createApplication(session, attributes);
        Class<?> appClass = application.getClass();

        String file = path.isEmpty() ? "index.do" : path;
        file = (String) invoke(appClass, "processRequest", application,
                new Class<?>[] {String.class, NetworkConnectionInfo.class},
                file, new NetworkConnectionInfo(
                        "http://" + request.authority(), request.remotePeer().host(), request.remotePeer().port()));
        session = invoke(appClass, "getSession", application, new Class<?>[0]);

        String mimeType = (String) invoke(appClass, "getMimeType", application, new Class<?>[0]);
        boolean cache = (boolean) invoke(appClass, "getCache", application, new Class<?>[0]);
        String startDateTime = (String) invoke(WebServer.class, "getStartDateTime", server, new Class<?>[0]);

        if (cache && startDateTime.equals(request.headers().first(HeaderNames.IF_MODIFIED_SINCE).orElse(null))) {
            response.status(Status.NOT_MODIFIED_304);
            response.send();
            return;
        }

        byte[] bytes = (byte[]) invoke(WebServer.class, "getFile", server, new Class<?>[] {String.class}, file);
        if (bytes == null) {
            WebErrorPage.send(request, response, Status.NOT_FOUND_404.code());
            return;
        }

        if (session != null && file.endsWith(".jsp")) {
            Field mapField = session.getClass().getDeclaredField("map");
            mapField.setAccessible(true);
            @SuppressWarnings("unchecked")
            Map<String, Object> map = (Map<String, Object>) mapField.get(session);
            @SuppressWarnings("unchecked")
            Iterator<String> chunks = (Iterator<String>) map.remove("chunks");
            if (chunks != null) {
                response.header(HeaderNames.CONTENT_TYPE, mimeType);
                response.header(HeaderNames.CACHE_CONTROL, "no-cache");
                try (OutputStream output = response.outputStream();
                        PrintWriter writer = new PrintWriter(
                                new OutputStreamWriter(output, StandardCharsets.UTF_8))) {
                    while (chunks.hasNext()) {
                        writer.print(chunks.next());
                        writer.flush();
                    }
                }
                return;
            }
            bytes = PageParser.parse(new String(bytes, StandardCharsets.UTF_8), map)
                    .getBytes(StandardCharsets.UTF_8);
        }

        response.header(HeaderNames.CONTENT_TYPE, mimeType);
        if (cache) {
            response.header(HeaderNames.CACHE_CONTROL, "max-age=10");
            response.header(HeaderNames.LAST_MODIFIED, startDateTime);
        } else {
            response.header(HeaderNames.CACHE_CONTROL, "no-cache");
        }
        response.send(bytes);
    }

}
