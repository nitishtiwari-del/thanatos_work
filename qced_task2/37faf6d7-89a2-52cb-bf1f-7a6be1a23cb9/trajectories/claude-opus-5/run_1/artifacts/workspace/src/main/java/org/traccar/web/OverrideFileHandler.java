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

import io.helidon.http.HeaderNames;
import io.helidon.http.Method;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;

/**
 * Prefers a file of the override directory over the web app, and answers the web app entry point for routes of the
 * single page application.
 */
public class OverrideFileHandler implements Handler {

    private final WebFiles override;
    private final WebFiles app;

    public OverrideFileHandler(WebFiles override, WebFiles app) {
        this.override = override;
        this.app = app;
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        Method method = request.prologue().method();
        if (!method.equals(Method.GET) && !method.equals(Method.HEAD)) {
            response.next();
            return;
        }

        String path = request.path().path();
        if (path.startsWith("/api") || path.startsWith("/console")) {
            response.next();
            return;
        }

        if (override.isFile(path)) {
            override.serve(request, response, path);
            return;
        }

        String accept = request.headers().first(HeaderNames.ACCEPT).orElse(null);
        boolean acceptHtml = accept != null && accept.contains("text/html");
        String last = path.endsWith("/") ? "" : path.substring(path.lastIndexOf('/') + 1);
        boolean appRoute = path.endsWith("/") || !last.contains(".");

        if (acceptHtml && appRoute) {
            app.serve(request, response, "/index.html");
            return;
        }

        response.next();
    }

}
