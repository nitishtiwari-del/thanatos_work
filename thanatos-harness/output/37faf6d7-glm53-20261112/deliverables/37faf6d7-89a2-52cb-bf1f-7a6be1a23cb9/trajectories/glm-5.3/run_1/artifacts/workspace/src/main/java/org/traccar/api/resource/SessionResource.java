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

import com.nimbusds.oauth2.sdk.ParseException;
import org.traccar.api.ApiContext;
import org.traccar.api.ApiException;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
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

import jakarta.annotation.Nullable;
import jakarta.inject.Inject;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.util.Date;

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

    public User get(ApiContext context) throws StorageException, IOException, GeneralSecurityException {
        String token = context.queryParam("token");
        if (token != null) {
            LoginResult loginResult;
            try {
                loginResult = loginService.login(token);
            } catch (SecurityException | GeneralSecurityException e) {
                throw new ApiException(401);
            }
            if (loginResult != null) {
                User user = loginResult.getUser();
                SessionHelper.userLogin(
                        actionLogger, context.remoteAddress(), context.createSession(),
                        context.header("Origin"), user, loginResult.getExpiration());
                return user;
            }
        }

        Long userId = context.session() != null
                ? (Long) context.session().getAttribute(SessionHelper.USER_ID_KEY) : null;
        if (userId != null && SessionHelper.isSessionOriginValid(
                context.session(), context.header("Origin"), context.header("Host"))) {
            User user = permissionsService.getUser(userId);
            if (user != null) {
                return user;
            }
        }

        throw new ApiException(404);
    }

    public User getUser(ApiContext context) throws StorageException {
        long userId = context.pathLong("id");
        permissionsService.checkUser(getUserId(context), userId);
        User user = storage.getObject(User.class, new Request(
                new Columns.All(), new Condition.Equals("id", userId)));
        SessionHelper.userLogin(
                actionLogger, context.remoteAddress(), context.createSession(), context.header("Origin"),
                user, context.principal().getExpiration());
        return user;
    }

    public User add(ApiContext context) throws StorageException {
        String email = context.formParam("email");
        String password = context.formParam("password");
        String codeParam = context.formParam("code");
        Integer code = codeParam != null ? Integer.valueOf(codeParam) : null;
        LoginResult loginResult;
        try {
            loginResult = loginService.login(email, password, code);
        } catch (CodeRequiredException e) {
            throw new ApiException(401, "WWW-Authenticate", "TOTP");
        }
        if (loginResult != null) {
            User user = loginResult.getUser();
            SessionHelper.userLogin(
                    actionLogger, context.remoteAddress(), context.createSession(), context.header("Origin"),
                    user, null);
            return user;
        } else {
            actionLogger.failedLogin(context.remoteAddress());
            throw new ApiException(401);
        }
    }

    public ResourceResponse remove(ApiContext context) {
        actionLogger.logout(context.remoteAddress(), getUserId(context));
        if (context.session() != null) {
            context.session().removeAttribute(SessionHelper.USER_ID_KEY);
        }
        return ResourceResponse.noContent();
    }

    public String requestToken(ApiContext context)
            throws StorageException, GeneralSecurityException, IOException {
        Date expiration = context.formDate("expiration");
        Date currentExpiration = context.principal().getExpiration();
        if (currentExpiration != null && (expiration == null || currentExpiration.before(expiration))) {
            expiration = currentExpiration;
        }
        String token = tokenManager.generateToken(getUserId(context), expiration);
        TokenManager.TokenData data = tokenManager.decodeToken(token);
        actionLogger.token(context.remoteAddress(), getUserId(context), data.getId());
        return token;
    }

    public ResourceResponse revokeToken(ApiContext context)
            throws StorageException, GeneralSecurityException, IOException {
        String token = context.formParam("token");
        TokenManager.TokenData data = tokenManager.decodeToken(token);
        RevokedToken revokedToken = new RevokedToken();
        revokedToken.setId(data.getId());
        storage.addObject(revokedToken, new Request(new Columns.Include("id")));
        return ResourceResponse.noContent();
    }

    public ResourceResponse openIdAuth(ApiContext context) {
        if (openIdProvider == null) {
            throw new UnsupportedOperationException("OpenID not enabled");
        }
        return ResourceResponse.seeOther(openIdProvider.createAuthUri().toString());
    }

    public ResourceResponse openIdCallback(ApiContext context)
            throws IOException, StorageException, GeneralSecurityException, ParseException {
        if (openIdProvider == null) {
            throw new UnsupportedOperationException("OpenID not enabled");
        }
        return ResourceResponse.seeOther(openIdProvider.handleCallback(
                context.queryText(), context).toString());
    }

}
