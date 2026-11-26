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
package org.traccar.api.resource;

import com.nimbusds.jose.JOSEException;
import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import org.traccar.api.ApiException;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.api.security.OidcSessionManager;
import org.traccar.api.security.OidcSessionManager.AuthorizationCode;
import org.traccar.api.signature.TokenManager;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.model.User;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.net.URI;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.util.Arrays;
import java.util.Base64;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;
import java.util.stream.Collectors;

@Singleton
public class OidcResource extends BaseResource {

    private record ClientConfig(String secret, Set<URI> redirectUris) {}

    @Inject
    private Config config;

    @Inject
    private TokenManager tokenManager;

    @Inject
    private OidcSessionManager sessionManager;

    @Override
    public String path() {
        return "oidc";
    }

    @Override
    public String consumes() {
        return ApiMediaTypes.FORM;
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("authorize").handler(this::authorize);
        routes.post("token").permitAll().handler(this::token);
        routes.get("userinfo").handler(this::userInfo);
        routes.get("jwks").permitAll().handler(this::jwks);
    }

    private ApiResponse authorize(WebRequest request) {
        String clientId = request.getQueryString("client_id");
        String redirectUri = request.getQueryString("redirect_uri");
        String state = request.getQueryString("state");

        ClientConfig client = getClients().get(clientId);
        if (client == null) {
            throw new ApiException(Status.UNAUTHORIZED_401.code());
        }

        URI target = URI.create(redirectUri);
        if (!client.redirectUris().contains(target)) {
            throw new ApiException(Status.BAD_REQUEST_400.code());
        }

        String code = sessionManager.issueCode(
                getUserId(request), clientId, target, request.getQueryString("scope"),
                request.getQueryString("nonce"), request.getQueryString("code_challenge"),
                request.getQueryString("code_challenge_method"));

        StringBuilder location = new StringBuilder(target.toString());
        location.append(target.getRawQuery() != null ? '&' : '?');
        location.append("code=").append(URLEncoder.encode(code, StandardCharsets.UTF_8));
        if (state != null) {
            location.append("&state=").append(URLEncoder.encode(state, StandardCharsets.UTF_8));
        }

        return ApiResponse.seeOther(URI.create(location.toString()));
    }

    private ApiResponse token(WebRequest request)
            throws StorageException, IOException, GeneralSecurityException, JOSEException {

        String code = request.getFormParameter("code");
        String redirectUri = request.getFormParameter("redirect_uri");
        String clientId = request.getFormParameter("client_id");
        String clientSecret = request.getFormParameter("client_secret");
        String codeVerifier = request.getFormParameter("code_verifier");
        String authorization = request.getHeader(HeaderNames.AUTHORIZATION);

        if (authorization != null && authorization.startsWith("Basic ")) {
            String[] credentials = new String(Base64.getDecoder().decode(
                    authorization.substring("Basic ".length())), StandardCharsets.UTF_8).split(":");
            clientId = credentials[0];
            clientSecret = credentials[1];
        }

        ClientConfig client = getClients().get(clientId);
        if (client == null || !client.secret().equals(clientSecret)) {
            throw new ApiException(Status.UNAUTHORIZED_401.code());
        }

        AuthorizationCode authCode = sessionManager.consumeCode(
                code, clientId, redirectUri != null ? URI.create(redirectUri) : null, codeVerifier);
        if (authCode == null) {
            throw new ApiException(Status.BAD_REQUEST_400.code());
        }

        String token = tokenManager.generateToken(authCode.userId());
        TokenManager.TokenData tokenData = tokenManager.decodeToken(token);
        long expiresIn = Math.max(0, (tokenData.getExpiration().getTime() - System.currentTimeMillis()) / 1000);
        Set<String> scopes = sessionManager.parseScopes(authCode.scope());
        User user = permissionsService.getUser(authCode.userId());
        String idToken = sessionManager.generateIdToken(authCode, clientId, tokenData, scopes, user);

        Map<String, Object> response = new LinkedHashMap<>();
        response.put("access_token", token);
        response.put("token_type", "Bearer");
        response.put("expires_in", expiresIn);
        response.put("id_token", idToken);
        response.put("scope", authCode.scope());
        return ApiResponse.ok(response);
    }

    private ApiResponse userInfo(WebRequest request) throws StorageException {
        User user = permissionsService.getUser(getUserId(request));
        Map<String, Object> profile = new LinkedHashMap<>();
        profile.put("sub", String.valueOf(user.getId()));
        profile.put("name", user.getName());
        profile.put("email", user.getEmail());
        return ApiResponse.ok(profile);
    }

    private ApiResponse jwks(WebRequest request) throws GeneralSecurityException, StorageException, JOSEException {
        return ApiResponse.ok(sessionManager.getJwks());
    }

    private Map<String, ClientConfig> getClients() {
        String value = config.getString(Keys.OPENID_CLIENTS);
        if (value == null || value.isBlank()) {
            return Collections.emptyMap();
        }
        Map<String, ClientConfig> clients = new LinkedHashMap<>();
        for (String entry : value.split(",")) {
            String[] values = entry.split(":", 3);
            clients.put(values[0], new ClientConfig(values[1], Arrays.stream(values[2].split("\\|"))
                    .map(URI::create)
                    .collect(Collectors.toSet())));
        }
        return clients;
    }

}
