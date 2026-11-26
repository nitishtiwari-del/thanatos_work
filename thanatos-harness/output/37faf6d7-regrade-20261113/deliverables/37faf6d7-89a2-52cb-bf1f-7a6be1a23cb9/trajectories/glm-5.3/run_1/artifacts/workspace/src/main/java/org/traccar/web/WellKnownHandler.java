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
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.traccar.api.security.OidcSessionManager;
import org.traccar.config.Config;
import org.traccar.helper.WebHelper;

import jakarta.inject.Inject;
import java.io.IOException;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Answers the well-known documents that describe the OpenID Connect provider and the MCP
 * authorization servers of the application.
 */
public class WellKnownHandler {

    private final Config config;
    private final ObjectMapper objectMapper;

    @Inject
    public WellKnownHandler(Config config, ObjectMapper objectMapper) {
        this.config = config;
        this.objectMapper = objectMapper;
    }

    public void handle(ServerRequest request, ServerResponse response) throws IOException {
        String path = request.path().rawPath().substring("/.well-known".length());
        if (!path.startsWith("/")) {
            path = "/" + path;
        }
        Map<String, Object> payload = switch (path) {
            case "/openid-configuration", "/openid-configuration/api/oidc" -> openIdConfiguration();
            case "/oauth-authorization-server", "/oauth-authorization-server/api/oidc" ->
                    authorizationServerConfiguration();
            case "/oauth-protected-resource", "/oauth-protected-resource/api/mcp" ->
                    protectedResourceConfiguration();
            default -> null;
        };
        if (payload != null) {
            response.header("Content-Type", "application/json");
            WebRequests.send(request, response, objectMapper.writeValueAsBytes(payload));
        } else {
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.NOT_FOUND_404);
        }
    }

    private String issuer() {
        return WebHelper.retrieveWebUrl(config) + "/api/oidc";
    }

    private Map<String, Object> openIdConfiguration() {
        String issuer = issuer();
        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("issuer", issuer);
        payload.put("authorization_endpoint", issuer + "/authorize");
        payload.put("token_endpoint", issuer + "/token");
        payload.put("userinfo_endpoint", issuer + "/userinfo");
        payload.put("jwks_uri", issuer + "/jwks");
        payload.put("subject_types_supported", List.of("public"));
        payload.put("response_types_supported", List.of("code"));
        payload.put("grant_types_supported", List.of("authorization_code"));
        payload.put("scopes_supported", List.of("openid", "profile", "email"));
        payload.put("id_token_signing_alg_values_supported", List.of(OidcSessionManager.ID_TOKEN_ALGORITHM));
        payload.put("code_challenge_methods_supported", List.of("S256", "plain"));
        payload.put("token_endpoint_auth_methods_supported",
                List.of("client_secret_basic", "client_secret_post", "none"));
        return payload;
    }

    private Map<String, Object> authorizationServerConfiguration() {
        String issuer = issuer();
        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("issuer", issuer);
        payload.put("authorization_endpoint", issuer + "/authorize");
        payload.put("token_endpoint", issuer + "/token");
        payload.put("jwks_uri", issuer + "/jwks");
        payload.put("response_types_supported", List.of("code"));
        payload.put("grant_types_supported", List.of("authorization_code"));
        payload.put("scopes_supported", List.of("openid", "profile", "email"));
        payload.put("code_challenge_methods_supported", List.of("S256", "plain"));
        payload.put("token_endpoint_auth_methods_supported",
                List.of("client_secret_basic", "client_secret_post", "none"));
        return payload;
    }

    private Map<String, Object> protectedResourceConfiguration() {
        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("issuer", issuer());
        payload.put("authorization_servers", List.of(issuer()));
        return payload;
    }

}
