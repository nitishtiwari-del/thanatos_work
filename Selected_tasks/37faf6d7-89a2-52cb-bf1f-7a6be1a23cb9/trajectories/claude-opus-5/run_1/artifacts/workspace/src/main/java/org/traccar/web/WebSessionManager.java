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

import com.google.inject.Injector;
import org.traccar.config.Config;
import org.traccar.config.Keys;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.Serializable;
import java.security.SecureRandom;
import java.util.HexFormat;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.TimeUnit;

@Singleton
public class WebSessionManager {

    private static final int ID_LENGTH = 16;

    private final SecureRandom random = new SecureRandom();
    private final Map<String, WebSession> sessions = new ConcurrentHashMap<>();

    private final int sessionTimeout;
    private final String cookieAttributes;
    private final WebSessionStore store;

    @Inject
    public WebSessionManager(Injector injector, Config config) {
        sessionTimeout = config.getInteger(Keys.WEB_SESSION_TIMEOUT);
        cookieAttributes = cookieAttributes(config.getString(Keys.WEB_SAME_SITE_COOKIE));
        store = config.getBoolean(Keys.WEB_PERSIST_SESSION) ? injector.getInstance(WebSessionStore.class) : null;
    }

    private static String cookieAttributes(String sameSite) {
        String value = sameSite != null ? sameSite.toLowerCase(Locale.ROOT) : null;
        if (value == null) {
            return "; HttpOnly";
        }
        return switch (value) {
            case "lax" -> "; HttpOnly; SameSite=Lax";
            case "strict" -> "; HttpOnly; SameSite=Strict";
            case "none" -> "; Secure; HttpOnly; SameSite=None";
            default -> "; HttpOnly";
        };
    }

    public int getSessionTimeout() {
        return sessionTimeout;
    }

    public String getCookieAttributes() {
        return cookieAttributes;
    }

    private boolean expired(WebSession session) {
        return sessionTimeout > 0
                && session.getLastAccess() + TimeUnit.SECONDS.toMillis(sessionTimeout) < System.currentTimeMillis();
    }

    public WebSession find(String id) {
        WebSession session = sessions.get(id);
        if (session == null && store != null) {
            session = store.load(id);
            if (session != null) {
                sessions.put(id, session);
            }
        }
        if (session != null) {
            if (expired(session)) {
                remove(session.getId());
                return null;
            }
            session.setLastAccess(System.currentTimeMillis());
        }
        return session;
    }

    public WebSession create() {
        byte[] bytes = new byte[ID_LENGTH];
        random.nextBytes(bytes);
        WebSession session = new WebSession(
                HexFormat.of().formatHex(bytes), Map.<String, Serializable>of(), System.currentTimeMillis());
        sessions.put(session.getId(), session);
        return session;
    }

    public void remove(String id) {
        sessions.remove(id);
        if (store != null) {
            store.delete(id);
        }
    }

    public void save(WebSession session) {
        if (store != null) {
            store.save(session);
        }
    }

}
