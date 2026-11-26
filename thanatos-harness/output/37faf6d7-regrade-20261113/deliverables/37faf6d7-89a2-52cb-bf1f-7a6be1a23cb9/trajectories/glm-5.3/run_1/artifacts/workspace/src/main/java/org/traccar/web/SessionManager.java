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

import org.traccar.config.Config;
import org.traccar.config.Keys;

import jakarta.inject.Inject;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.ObjectInputStream;
import java.io.ObjectOutputStream;
import java.security.SecureRandom;
import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import javax.sql.DataSource;

/**
 * Manages HTTP sessions for the API. Keeps the same session identifier format, cookie
 * attributes and database table as the original server, so cookies issued by an earlier
 * run keep working and sessions survive a restart.
 */
public class SessionManager {

    public static final String WORKER_NAME = "node0";
    public static final String COOKIE_NAME = "JSESSIONID";
    public static final String DEFAULT_CONTEXT_PATH = "_";
    public static final String DEFAULT_VIRTUAL_HOST = "0.0.0.0";

    private static final String CREATE_TABLE =
            "CREATE TABLE IF NOT EXISTS JETTYSESSIONS ("
            + "SESSIONID VARCHAR(120), "
            + "CONTEXTPATH VARCHAR(60), "
            + "VIRTUALHOST VARCHAR(60), "
            + "LASTNODE VARCHAR(60), "
            + "ACCESSTIME BIGINT, "
            + "LASTACCESSTIME BIGINT, "
            + "CREATETIME BIGINT, "
            + "COOKIETIME BIGINT, "
            + "LASTSAVEDTIME BIGINT, "
            + "EXPIRYTIME BIGINT, "
            + "MAXINTERVAL BIGINT, "
            + "MAP BLOB, "
            + "PRIMARY KEY (SESSIONID, CONTEXTPATH, VIRTUALHOST))";

    private final SecureRandom random = new SecureRandom();
    private final Map<String, WebSession> sessions = new ConcurrentHashMap<>();
    private final DataSource dataSource;
    private final boolean persistent;
    private final int sessionTimeout;
    private final String sameSite;

    @Inject
    public SessionManager(Config config, DataSource dataSource) {
        this.dataSource = dataSource;
        this.persistent = config.getBoolean(Keys.WEB_PERSIST_SESSION);
        this.sessionTimeout = config.getInteger(Keys.WEB_SESSION_TIMEOUT, 1800);
        this.sameSite = sameSiteValue(config.getString(Keys.WEB_SAME_SITE_COOKIE));
        if (persistent && dataSource != null) {
            createTable();
        }
    }

    private static String sameSiteValue(String value) {
        if (value == null) {
            return null;
        }
        return switch (value.toLowerCase(Locale.ROOT)) {
            case "lax" -> "Lax";
            case "strict" -> "Strict";
            case "none" -> "None";
            default -> null;
        };
    }

    private void createTable() {
        try (Connection connection = dataSource.getConnection();
                Statement statement = connection.createStatement()) {
            statement.execute(CREATE_TABLE);
        } catch (SQLException e) {
            throw new RuntimeException("Session table creation failed", e);
        }
    }

    public String newSessionId() {
        long first = random.nextLong();
        if (first < 0) {
            first = -first;
        }
        long second = random.nextLong();
        if (second < 0) {
            second = -second;
        }
        return WORKER_NAME + Long.toString(first, 36) + Long.toString(second, 36);
    }

    public String cookieValue(WebSession session) {
        return session.getId() + "." + WORKER_NAME;
    }

    public int getSessionTimeout() {
        return sessionTimeout;
    }

    /**
     * Returns the Set-Cookie header value for the session.
     */
    public String createCookieHeader(WebSession session) {
        StringBuilder builder = new StringBuilder()
                .append(COOKIE_NAME).append('=').append(cookieValue(session))
                .append("; Path=/");
        if (session.getMaxInterval() > 0) {
            long expires = System.currentTimeMillis() + session.getMaxInterval();
            builder.append("; Expires=")
                    .append(new SimpleDateFormat("EEE, dd MMM yyyy HH:mm:ss 'GMT'", Locale.US)
                            .format(new Date(expires)));
            builder.append("; Max-Age=").append(session.getMaxInterval() / 1000);
        }
        builder.append("; HttpOnly");
        if ("None".equals(sameSite)) {
            builder.append("; Secure; SameSite=None");
        } else if (sameSite != null) {
            builder.append("; SameSite=").append(sameSite);
        }
        return builder.toString();
    }

    public WebSession getSession(String cookieValue, boolean create) {
        String id = cookieValue == null ? null : extractSessionId(cookieValue);
        if (id != null) {
            WebSession session = sessions.get(id);
            if (session == null && persistent) {
                session = loadSession(id);
                if (session != null) {
                    sessions.put(id, session);
                }
            }
            if (session != null) {
                if (session.isExpired(System.currentTimeMillis())) {
                    removeSession(session.getId());
                    session = null;
                } else {
                    session.setLastAccessedTime(System.currentTimeMillis());
                    return session;
                }
            }
        }
        return create ? createSession() : null;
    }

    private String extractSessionId(String cookieValue) {
        int dot = cookieValue.lastIndexOf('.');
        if (dot > 0 && cookieValue.length() > dot + 1) {
            return cookieValue.substring(0, dot);
        }
        return cookieValue;
    }

    public boolean isKnownCookie(String cookieValue) {
        String id = cookieValue == null ? null : extractSessionId(cookieValue);
        return id != null && (sessions.containsKey(id) || persistent && sessionExists(id));
    }

    public WebSession createSession() {
        long now = System.currentTimeMillis();
        WebSession session = new WebSession(newSessionId(), now, sessionTimeout * 1000L);
        sessions.put(session.getId(), session);
        return session;
    }

    public void saveSession(WebSession session) {
        if (persistent && dataSource != null) {
            storeSession(session);
        }
    }

    public void removeSession(String id) {
        sessions.remove(id);
        if (persistent && dataSource != null) {
            try (Connection connection = dataSource.getConnection();
                    PreparedStatement statement = connection.prepareStatement(
                            "DELETE FROM JETTYSESSIONS WHERE SESSIONID = ?")) {
                statement.setString(1, id);
                statement.executeUpdate();
            } catch (SQLException e) {
                throw new RuntimeException("Session removal failed", e);
            }
        }
    }

    private boolean sessionExists(String id) {
        try (Connection connection = dataSource.getConnection();
                PreparedStatement statement = connection.prepareStatement(
                        "SELECT SESSIONID FROM JETTYSESSIONS WHERE SESSIONID = ?")) {
            statement.setString(1, id);
            try (ResultSet resultSet = statement.executeQuery()) {
                return resultSet.next();
            }
        } catch (SQLException e) {
            return false;
        }
    }

    private WebSession loadSession(String id) {
        try (Connection connection = dataSource.getConnection();
                PreparedStatement statement = connection.prepareStatement(
                        "SELECT ACCESSTIME, LASTACCESSTIME, CREATETIME, COOKIETIME, LASTSAVEDTIME, "
                        + "EXPIRYTIME, MAXINTERVAL, MAP FROM JETTYSESSIONS WHERE SESSIONID = ?")) {
            statement.setString(1, id);
            try (ResultSet resultSet = statement.executeQuery()) {
                if (resultSet.next()) {
                    WebSession session = new WebSession(
                            id, resultSet.getLong(3), resultSet.getLong(7));
                    session.setLastAccessedTime(resultSet.getLong(1));
                    session.setLastSavedTime(resultSet.getLong(5));
                    session.setCookieTime(resultSet.getLong(4));
                    session.setExpiryTime(resultSet.getLong(6));
                    session.setNewSession(false);
                    deserializeAttributes(session, resultSet.getBytes(8));
                    if (session.isExpired(System.currentTimeMillis())) {
                        removeSession(id);
                        return null;
                    }
                    return session;
                }
            }
        } catch (SQLException e) {
            throw new RuntimeException("Session loading failed", e);
        }
        return null;
    }

    private void storeSession(WebSession session) {
        byte[] attributes = serializeAttributes(session);
        int updated;
        try (Connection connection = dataSource.getConnection();
                PreparedStatement update = connection.prepareStatement(
                        "UPDATE JETTYSESSIONS SET ACCESSTIME = ?, LASTACCESSTIME = ?, LASTSAVEDTIME = ?, "
                        + "EXPIRYTIME = ?, MAXINTERVAL = ?, MAP = ? WHERE SESSIONID = ?")) {
            long now = System.currentTimeMillis();
            update.setLong(1, now);
            update.setLong(2, session.getLastAccessedTime());
            update.setLong(3, now);
            update.setLong(4, session.getExpiryTime());
            update.setLong(5, session.getMaxInterval());
            update.setBytes(6, attributes);
            update.setString(7, session.getId());
            updated = update.executeUpdate();
        } catch (SQLException e) {
            throw new RuntimeException("Session update failed", e);
        }
        if (updated == 0) {
            try (Connection connection = dataSource.getConnection();
                    PreparedStatement insert = connection.prepareStatement(
                            "INSERT INTO JETTYSESSIONS (SESSIONID, CONTEXTPATH, VIRTUALHOST, LASTNODE, "
                            + "ACCESSTIME, LASTACCESSTIME, CREATETIME, COOKIETIME, LASTSAVEDTIME, "
                            + "EXPIRYTIME, MAXINTERVAL, MAP) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")) {
                long now = System.currentTimeMillis();
                insert.setString(1, session.getId());
                insert.setString(2, DEFAULT_CONTEXT_PATH);
                insert.setString(3, DEFAULT_VIRTUAL_HOST);
                insert.setString(4, WORKER_NAME);
                insert.setLong(5, now);
                insert.setLong(6, session.getLastAccessedTime());
                insert.setLong(7, session.getCreationTime());
                insert.setLong(8, session.getCookieTime());
                insert.setLong(9, now);
                insert.setLong(10, session.getExpiryTime());
                insert.setLong(11, session.getMaxInterval());
                insert.setBytes(12, attributes);
                insert.executeUpdate();
            } catch (SQLException e) {
                throw new RuntimeException("Session insert failed", e);
            }
        }
    }

    private byte[] serializeAttributes(WebSession session) {
        try (ByteArrayOutputStream output = new ByteArrayOutputStream();
                ObjectOutputStream stream = new ObjectOutputStream(output)) {
            stream.writeObject(session.getAttributes().size());
            for (Map.Entry<String, Object> entry : session.getAttributes().entrySet()) {
                stream.writeUTF(entry.getKey());
                stream.writeBoolean(false);
                stream.writeObject(entry.getValue());
            }
            stream.flush();
            return output.toByteArray();
        } catch (IOException e) {
            throw new RuntimeException("Session serialization failed", e);
        }
    }

    private void deserializeAttributes(WebSession session, byte[] data) {
        if (data == null) {
            return;
        }
        try (ObjectInputStream stream = new ObjectInputStream(new ByteArrayInputStream(data))) {
            Object size = stream.readObject();
            if (size instanceof Integer count) {
                for (int i = 0; i < count; i++) {
                    String key = stream.readUTF();
                    stream.readBoolean();
                    Object value = stream.readObject();
                    session.setAttribute(key, value);
                }
            }
        } catch (IOException | ClassNotFoundException e) {
            throw new RuntimeException("Session deserialization failed", e);
        }
    }

    public void checkExpiredSessions() {
        long now = System.currentTimeMillis();
        for (WebSession session : sessions.values()) {
            if (session.isExpired(now)) {
                removeSession(session.getId());
            }
        }
    }

    public void invalidate(WebSession session) {
        removeSession(session.getId());
    }

}
