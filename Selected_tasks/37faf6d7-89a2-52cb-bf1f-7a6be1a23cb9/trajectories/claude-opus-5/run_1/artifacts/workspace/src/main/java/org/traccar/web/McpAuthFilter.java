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
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.security.LoginService;

import java.nio.charset.StandardCharsets;
import java.util.Locale;

/**
 * Requires a bearer token on the Model Context Protocol endpoint.
 */
public class McpAuthFilter {

    private final LoginService loginService;

    public McpAuthFilter(LoginService loginService) {
        this.loginService = loginService;
    }

    public boolean authorize(ServerRequest request, ServerResponse response) {
        String authorization = request.headers().first(HeaderNames.AUTHORIZATION).orElse(null);
        if (authorization == null || authorization.isBlank()) {
            unauthorized(response, "Missing Authorization header");
            return false;
        }

        String[] parts = authorization.split(" ", 2);
        if (parts.length != 2 || !"bearer".equals(parts[0].toLowerCase(Locale.ROOT)) || parts[1].isBlank()) {
            unauthorized(response, "Authorization header must be a Bearer token");
            return false;
        }

        try {
            var loginResult = loginService.login(parts[1].trim());
            if (loginResult == null || loginResult.getUser() == null) {
                unauthorized(response, "Invalid access token");
                return false;
            }
            request.context().register(new McpAuthorization(loginResult.getUser().getId(), authorization));
        } catch (Exception e) {
            unauthorized(response, "Invalid access token");
            return false;
        }

        return true;
    }

    private void unauthorized(ServerResponse response, String message) {
        response.status(Status.UNAUTHORIZED_401);
        response.header(HeaderNames.WWW_AUTHENTICATE, "Bearer error=\"invalid_token\"");
        response.header(HeaderNames.CONTENT_TYPE, ApiMediaTypes.JSON);
        response.send(("{\"error\":\"unauthorized\",\"error_description\":\"" + message + "\"}")
                .getBytes(StandardCharsets.UTF_8));
    }

}
