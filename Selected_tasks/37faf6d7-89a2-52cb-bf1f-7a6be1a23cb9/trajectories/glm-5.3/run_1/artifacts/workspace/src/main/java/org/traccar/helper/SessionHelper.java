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
package org.traccar.helper;

import org.traccar.model.User;
import org.traccar.web.WebSession;

import java.net.URI;
import java.net.URISyntaxException;
import java.util.Date;

public final class SessionHelper {

    public static final String USER_ID_KEY = "userId";
    public static final String EXPIRATION_KEY = "expiration";
    public static final String ORIGIN_KEY = "origin";

    private SessionHelper() {}

    public static void userLogin(
            LogAction actionLogger, String address, WebSession session, String origin, User user,
            Date expiration) {
        session.removeAttribute(USER_ID_KEY);
        session.removeAttribute(EXPIRATION_KEY);
        session.removeAttribute(ORIGIN_KEY);
        session.setAttribute(USER_ID_KEY, user.getId());

        if (expiration != null) {
            session.setAttribute(EXPIRATION_KEY, expiration);
        }

        if (origin != null) {
            session.setAttribute(ORIGIN_KEY, origin);
        }

        actionLogger.login(address, user.getId());
    }

    public static boolean isSessionOriginValid(WebSession session, String origin, String host) {
        if (session == null) {
            return false;
        }
        String sessionOrigin = (String) session.getAttribute(ORIGIN_KEY);
        if (origin == null) {
            return true;
        }
        if (sessionOrigin != null) {
            return sessionOrigin.equals(origin);
        }
        try {
            String originHost = new URI(origin).getHost();
            String requestHost = new URI("//" + host).getHost();
            return originHost != null && originHost.equalsIgnoreCase(requestHost);
        } catch (URISyntaxException e) {
            return false;
        }
    }

}
