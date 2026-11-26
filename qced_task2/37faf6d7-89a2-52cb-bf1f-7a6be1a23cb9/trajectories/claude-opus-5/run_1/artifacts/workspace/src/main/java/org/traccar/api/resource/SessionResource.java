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
package org.traccar.api.resource;

import com.nimbusds.oauth2.sdk.ParseException;
import io.helidon.http.Status;
import org.traccar.api.ApiException;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.api.security.CodeRequiredException;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;
import org.traccar.api.signature.TokenManager;
import org.traccar.database.OpenIdProvider;
import org.traccar.helper.LogAction;
import org.traccar.helper.SessionHelper;
import org.traccar.model.RevokedToken;
import org.traccar.model.User;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;
import org.traccar.web.WebSession;

import jakarta.annotation.Nullable;
import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.util.Date;
import java.util.Map;

@Singleton
public class SessionResource extends BaseResource {

    @Inject
    private LoginService loginService;

    @Inject
    @Nullable
    private OpenIdProvider openIdProvider;

    @Inject
    private TokenManager tokenManager;

    @Inject
    private LogAction actionLogger;

    @Override
    public String path() {
        return "session";
    }

    @Override
    public String consumes() {
        return ApiMediaTypes.FORM;
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("").permitAll().handler(this::get);
        routes.post("").permitAll().handler(this::add);
        routes.delete("").handler(this::remove);
        routes.get("{id}").handler(this::getUser);
        routes.post("token").handler(this::requestToken);
        routes.post("token/revoke").handler(this::revokeToken);
        routes.get("openid/auth").permitAll().handler(this::openIdAuth);
        routes.get("openid/callback").permitAll().handler(this::openIdCallback);
    }

    private ApiResponse get(WebRequest request) throws StorageException, IOException, GeneralSecurityException {
        String token = request.getQueryString("token");

        if (token != null) {
            LoginResult loginResult;
            try {
                loginResult = loginService.login(token);
            } catch (SecurityException | GeneralSecurityException e) {
                throw new ApiException(Status.UNAUTHORIZED_401.code());
            }
            if (loginResult != null) {
                User user = loginResult.getUser();
                SessionHelper.userLogin(actionLogger, request, user, loginResult.getExpiration());
                return ApiResponse.ok(user);
            }
        }

        WebSession session = request.getSession(false);
        Long userId = session != null ? (Long) session.getAttribute(SessionHelper.USER_ID_KEY) : null;
        if (userId != null && SessionHelper.isSessionOriginValid(request)) {
            User user = permissionsService.getUser(userId);
            if (user != null) {
                return ApiResponse.ok(user);
            }
        }

        throw new ApiException(Status.NOT_FOUND_404.code());
    }

    private ApiResponse getUser(WebRequest request) throws StorageException {
        long userId = request.getPathLong("id");
        permissionsService.checkUser(getUserId(request), userId);
        User user = storage.getObject(User.class, new Request(
                new Columns.All(), new Condition.Equals("id", userId)));
        SessionHelper.userLogin(actionLogger, request, user, getUserPrincipal(request).getExpiration());
        return ApiResponse.ok(user);
    }

    private ApiResponse add(WebRequest request) throws StorageException {
        String email = request.getFormParameter("email");
        String password = request.getFormParameter("password");
        Integer code = request.getFormInteger("code");
        LoginResult loginResult;
        try {
            loginResult = loginService.login(email, password, code);
        } catch (CodeRequiredException e) {
            throw new ApiException(Status.UNAUTHORIZED_401.code(), Map.of("WWW-Authenticate", "TOTP"));
        }
        if (loginResult != null) {
            User user = loginResult.getUser();
            SessionHelper.userLogin(actionLogger, request, user, null);
            return ApiResponse.ok(user);
        } else {
            actionLogger.failedLogin(request);
            throw new ApiException(Status.UNAUTHORIZED_401.code());
        }
    }

    private ApiResponse remove(WebRequest request) {
        actionLogger.logout(request, getUserId(request));
        request.getSession(true).removeAttribute(SessionHelper.USER_ID_KEY);
        return ApiResponse.noContent();
    }

    private ApiResponse requestToken(WebRequest request)
            throws StorageException, GeneralSecurityException, IOException {
        Date expiration = request.getFormDate("expiration");
        Date currentExpiration = getUserPrincipal(request).getExpiration();
        if (currentExpiration != null && (expiration == null || currentExpiration.before(expiration))) {
            expiration = currentExpiration;
        }
        String token = tokenManager.generateToken(getUserId(request), expiration);
        TokenManager.TokenData data = tokenManager.decodeToken(token);
        actionLogger.token(request, getUserId(request), data.getId());
        return ApiResponse.ok(token);
    }

    private ApiResponse revokeToken(WebRequest request)
            throws StorageException, GeneralSecurityException, IOException {
        TokenManager.TokenData data = tokenManager.decodeToken(request.getFormParameter("token"));
        RevokedToken revokedToken = new RevokedToken();
        revokedToken.setId(data.getId());
        storage.addObject(revokedToken, new Request(new Columns.Include("id")));
        return ApiResponse.noContent();
    }

    private ApiResponse openIdAuth(WebRequest request) {
        if (openIdProvider == null) {
            throw new UnsupportedOperationException("OpenID not enabled");
        }
        return ApiResponse.seeOther(openIdProvider.createAuthUri());
    }

    private ApiResponse openIdCallback(WebRequest request)
            throws IOException, StorageException, ParseException, GeneralSecurityException {
        if (openIdProvider == null) {
            throw new UnsupportedOperationException("OpenID not enabled");
        }
        return ApiResponse.seeOther(openIdProvider.handleCallback(request.getQuery().rawValue(), request));
    }

}
