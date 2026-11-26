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
package org.traccar.api.security;

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.ApiException;
import org.traccar.database.StatisticsManager;
import org.traccar.model.User;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.security.GeneralSecurityException;

/**
 * Establishes the principal of a request from the authorization header or from the session.
 */
@Singleton
public class ApiAuthenticator {

    private static final Logger LOGGER = LoggerFactory.getLogger(ApiAuthenticator.class);

    private final LoginService loginService;
    private final StatisticsManager statisticsManager;

    @Inject
    public ApiAuthenticator(LoginService loginService, StatisticsManager statisticsManager) {
        this.loginService = loginService;
        this.statisticsManager = statisticsManager;
    }

    public boolean authenticate(WebRequest request) {
        try {
            String authHeader = request.getHeader(HeaderNames.AUTHORIZATION);
            LoginResult loginResult;
            if (authHeader != null) {
                try {
                    String[] auth = authHeader.split(" ");
                    loginResult = loginService.login(auth[0], auth[1]);
                } catch (StorageException | GeneralSecurityException | IOException e) {
                    throw new ApiException(Status.INTERNAL_SERVER_ERROR_500.code());
                }
            } else {
                loginResult = loginService.login(request);
            }
            if (loginResult != null && loginResult.getUser() != null) {
                User user = loginResult.getUser();
                statisticsManager.registerRequest(user.getId());
                request.setPrincipal(new UserPrincipal(user.getId(), loginResult.getExpiration()));
            }
        } catch (SecurityException | StorageException e) {
            LOGGER.warn("Authentication error", e);
        }
        return request.getPrincipal() != null;
    }

}
