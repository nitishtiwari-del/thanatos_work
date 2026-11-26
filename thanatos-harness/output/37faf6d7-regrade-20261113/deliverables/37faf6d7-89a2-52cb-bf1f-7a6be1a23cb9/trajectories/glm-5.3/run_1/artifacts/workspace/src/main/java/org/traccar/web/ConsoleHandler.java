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

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.h2.message.DbException;
import org.h2.server.web.ConnectionInfo;
import org.h2.server.web.PageParser;
import org.h2.server.web.WebServer;
import org.h2.util.NetworkConnectionInfo;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.config.Config;
import org.traccar.config.Keys;

import java.io.IOException;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.List;
import java.util.Properties;

/**
 * Serves the database console. The console is implemented by the database engine itself, so its
 * pages are produced by the engine and this handler hands the requests over to it.
 */
public class ConsoleHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(ConsoleHandler.class);

    private static final String PATH = "/console";

    private final WebServer server;

    private final Constructor<?> applicationConstructor;
    private final Method setSession;
    private final Method processRequest;
    private final Method getSession;
    private final Method getSessionById;
    private final Method getMimeType;
    private final Method getCache;
    private final Method getFile;
    private final Method getStartDateTime;
    private final Field sessionValues;

    public ConsoleHandler(Config config) {
        try {
            server = new WebServer();
            Method allowChunked = WebServer.class.getDeclaredMethod("setAllowChunked", boolean.class);
            allowChunked.setAccessible(true);
            allowChunked.invoke(server, false);
            try {
                server.init();
            } catch (DbException e) {
                LOGGER.warn("Console address lookup error", e);
            }
            Method allowOthers = WebServer.class.getDeclaredMethod("setAllowOthers", boolean.class);
            allowOthers.setAccessible(true);
            allowOthers.invoke(server, true);

            ConnectionInfo connectionInfo = new ConnectionInfo("Traccar|"
                    + config.getString(Keys.DATABASE_DRIVER) + "|"
                    + config.getString(Keys.DATABASE_URL) + "|"
                    + config.getString(Keys.DATABASE_USER));
            Method updateSetting = WebServer.class.getDeclaredMethod("updateSetting", ConnectionInfo.class);
            updateSetting.setAccessible(true);
            updateSetting.invoke(server, connectionInfo);

            Class<?> session = Class.forName("org.h2.server.web.WebSession");
            Class<?> application = Class.forName("org.h2.server.web.WebApp");
            applicationConstructor = application.getDeclaredConstructor(WebServer.class);
            applicationConstructor.setAccessible(true);
            setSession = application.getDeclaredMethod("setSession", session, Properties.class);
            setSession.setAccessible(true);
            processRequest = application.getDeclaredMethod(
                    "processRequest", String.class, NetworkConnectionInfo.class);
            processRequest.setAccessible(true);
            getSession = application.getDeclaredMethod("getSession");
            getSession.setAccessible(true);
            getMimeType = application.getDeclaredMethod("getMimeType");
            getMimeType.setAccessible(true);
            getCache = application.getDeclaredMethod("getCache");
            getCache.setAccessible(true);
            getFile = WebServer.class.getDeclaredMethod("getFile", String.class);
            getFile.setAccessible(true);
            getStartDateTime = WebServer.class.getDeclaredMethod("getStartDateTime");
            getStartDateTime.setAccessible(true);
            getSessionById = WebServer.class.getDeclaredMethod("getSession", String.class);
            getSessionById.setAccessible(true);
            sessionValues = session.getDeclaredField("map");
            sessionValues.setAccessible(true);
        } catch (ReflectiveOperationException e) {
            throw new RuntimeException(e);
        }
    }

    public void handle(ServerRequest request, ServerResponse response) throws IOException {
        String path = request.path().rawPath().substring(PATH.length());
        if (path.isEmpty()) {
            response.status(Status.FOUND_302);
            response.header("Location", request.path().rawPath() + "/");
            WebRequests.send(request, response);
            return;
        }
        String file = path.startsWith("/") ? path.substring(1) : path;
        if (file.isEmpty()) {
            file = "index.do";
        }
        Properties attributes = new Properties();
        for (String name : request.query().names()) {
            List<String> values = request.query().all(name);
            if (!values.isEmpty()) {
                attributes.put(name, values.get(0));
            }
        }
        Object session = null;
        Object application;
        try {
            String sessionId = attributes.getProperty("jsessionid");
            if (sessionId != null) {
                session = getSessionById.invoke(server, sessionId);
            }
            application = applicationConstructor.newInstance(server);
            setSession.invoke(application, session, attributes);
            String result = (String) processRequest.invoke(application, file,
                    new NetworkConnectionInfo(requestUrl(request), request.remotePeer().host(),
                            request.remotePeer().port()));
            respond(response, request, result,
                    getSession.invoke(application),
                    (String) getMimeType.invoke(application),
                    (Boolean) getCache.invoke(application));
        } catch (ReflectiveOperationException e) {
            throw new RuntimeException(e);
        }
    }

    /**
     * Writes the page the console produced, with the values of the session applied to it.
     */
    private void respond(
            ServerResponse response, ServerRequest request, String result, Object session,
            String mimeType, boolean cache) throws IOException {
        String ifModifiedSince = request.headers().first(
                HeaderNames.create("if-modified-since")).orElse(null);
        if (cache && startDateTime().equals(ifModifiedSince)) {
            response.status(Status.NOT_MODIFIED_304);
            WebRequests.send(request, response);
            return;
        }
        byte[] content;
        try {
            content = (byte[]) getFile.invoke(server, result);
        } catch (ReflectiveOperationException e) {
            throw new RuntimeException(e);
        }
        if (content == null) {
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.NOT_FOUND_404);
            return;
        }
        if (session != null && result.endsWith(".jsp")) {
            try {
                content = PageParser.parse(new String(content, StandardCharsets.UTF_8),
                        (HashMap<String, Object>) sessionValues.get(session))
                        .getBytes(StandardCharsets.UTF_8);
            } catch (ReflectiveOperationException e) {
                throw new RuntimeException(e);
            }
        }
        response.header("Content-Type", mimeType);
        if (!cache) {
            response.header("Cache-Control", "no-cache");
        } else {
            response.header("Cache-Control", "max-age=10");
            response.header("Last-Modified", startDateTime());
        }
        if (WebRequests.method(request).equals("HEAD")) {
            WebRequests.send(request, response);
        } else {
            WebRequests.send(request, response, content);
        }
    }

    /**
     * Time the console was started, used as the modification time of its static pages.
     */
    private String startDateTime() {
        try {
            return (String) getStartDateTime.invoke(server);
        } catch (ReflectiveOperationException e) {
            throw new RuntimeException(e);
        }
    }

    /**
     * Address of the console, as the console links back to itself.
     */
    private String requestUrl(ServerRequest request) {
        String authority = request.headers().first(HeaderNames.HOST).orElse("localhost");
        return "http://" + authority;
    }

    public void stop() {
        server.stop();
    }

}

