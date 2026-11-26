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
import org.traccar.api.ApiContext;
import org.traccar.api.ApiException;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
import org.traccar.api.security.OidcSessionManager;
import org.traccar.api.security.OidcSessionManager.AuthorizationCode;
import org.traccar.api.signature.TokenManager;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.model.User;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import java.io.IOException;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.util.Arrays;
import java.util.Base64;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;
import java.util.stream.Collectors;

public class OidcResource extends BaseResource {

    private record ClientConfig(String secret, Set<URI> redirectUris) {}

    @Inject
    private Config config;

    @Inject
    private TokenManager tokenManager;

    @Inject
    private OidcSessionManager sessionManager;

    public ResourceResponse authorize(ApiContext context) {
        String clientId = context.queryParam("client_id");
        String redirectUri = context.queryParam("redirect_uri");
        String state = context.queryParam("state");
        String scope = context.queryParam("scope");
        String codeChallenge = context.queryParam("code_challenge");
        String codeChallengeMethod = context.queryParam("code_challenge_method");
        String nonce = context.queryParam("nonce");

        ClientConfig client = getClients().get(clientId);
        if (client == null) {
            throw new ApiException(401);
        }

        URI target = URI.create(redirectUri);
        if (!client.redirectUris().contains(target)) {
            throw new ApiException(400);
        }

        String code = sessionManager.issueCode(
                getUserId(context), clientId, target, scope, nonce, codeChallenge, codeChallengeMethod);

        String redirect = target.toString();
        if (redirect.contains("?")) {
            redirect += "&code=" + code;
        } else {
            redirect += "?code=" + code;
        }
        if (state != null) {
            redirect += "&state=" + state;
        }

        return ResourceResponse.seeOther(redirect);
    }

    public ResourceResponse token(ApiContext context)
            throws StorageException, IOException, GeneralSecurityException, JOSEException {
        String code = context.formParam("code");
        String redirectUri = context.formParam("redirect_uri");
        String clientId = context.formParam("client_id");
        String clientSecret = context.formParam("client_secret");
        String codeVerifier = context.formParam("code_verifier");
        String authorization = context.header("Authorization");

        if (authorization != null && authorization.startsWith("Basic ")) {
            String[] credentials = new String(Base64.getDecoder().decode(
                    authorization.substring("Basic ".length())), StandardCharsets.UTF_8).split(":");
            clientId = credentials[0];
            clientSecret = credentials[1];
        }

        ClientConfig client = getClients().get(clientId);
        if (client == null || !client.secret().equals(clientSecret)) {
            throw new ApiException(401);
        }

        AuthorizationCode authCode = sessionManager.consumeCode(
                code, clientId, redirectUri != null ? URI.create(redirectUri) : null, codeVerifier);
        if (authCode == null) {
            throw new ApiException(400);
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
        return ResourceResponse.ok(response);
    }

    public Map<String, Object> userInfo(ApiContext context) throws StorageException {
        User user = permissionsService.getUser(getUserId(context));
        Map<String, Object> profile = new LinkedHashMap<>();
        profile.put("sub", String.valueOf(user.getId()));
        profile.put("name", user.getName());
        profile.put("email", user.getEmail());
        return profile;
    }

    public Map<String, Object> jwks(ApiContext context)
            throws GeneralSecurityException, StorageException, JOSEException {
        return sessionManager.getJwks();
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
