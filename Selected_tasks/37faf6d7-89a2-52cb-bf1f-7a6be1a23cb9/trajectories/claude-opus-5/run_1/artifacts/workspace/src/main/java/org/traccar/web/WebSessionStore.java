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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.io.Serializable;
import java.net.URLDecoder;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.util.Date;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.StringJoiner;
import javax.sql.DataSource;

/**
 * Keeps web sessions in the database so that they survive a service restart. Attributes are stored as typed text,
 * which avoids object deserialization of untrusted data.
 */
@Singleton
public class WebSessionStore {

    private static final Logger LOGGER = LoggerFactory.getLogger(WebSessionStore.class);

    private static final String TABLE = "tc_sessions";

    private final DataSource dataSource;

    @Inject
    public WebSessionStore(DataSource dataSource) throws SQLException {
        this.dataSource = dataSource;
        createTable();
    }

    private void createTable() throws SQLException {
        try (Connection connection = dataSource.getConnection()) {
            boolean exists = false;
            try (ResultSet tables = connection.getMetaData().getTables(null, null, "%", null)) {
                while (tables.next()) {
                    if (TABLE.equalsIgnoreCase(tables.getString("TABLE_NAME"))) {
                        exists = true;
                        break;
                    }
                }
            }
            if (!exists) {
                try (Statement statement = connection.createStatement()) {
                    statement.executeUpdate("CREATE TABLE " + TABLE + " ("
                            + "id VARCHAR(128) NOT NULL PRIMARY KEY, "
                            + "lastaccess BIGINT NOT NULL, "
                            + "attributes VARCHAR(8192) NOT NULL)");
                }
            }
        }
    }

    private static String encode(Map<String, Serializable> attributes) throws IOException {
        StringJoiner result = new StringJoiner("&");
        for (Map.Entry<String, Serializable> entry : attributes.entrySet()) {
            Serializable value = entry.getValue();
            String type;
            String text;
            if (value instanceof String string) {
                type = "s";
                text = string;
            } else if (value instanceof Long number) {
                type = "l";
                text = String.valueOf(number);
            } else if (value instanceof Integer number) {
                type = "i";
                text = String.valueOf(number);
            } else if (value instanceof Boolean flag) {
                type = "b";
                text = String.valueOf(flag);
            } else if (value instanceof Date date) {
                type = "d";
                text = String.valueOf(date.getTime());
            } else {
                throw new IOException("Unsupported session attribute type " + value.getClass());
            }
            result.add(URLEncoder.encode(entry.getKey(), StandardCharsets.UTF_8)
                    + "=" + type + ":" + URLEncoder.encode(text, StandardCharsets.UTF_8));
        }
        return result.toString();
    }

    private static Map<String, Serializable> decode(String data) throws IOException {
        Map<String, Serializable> attributes = new LinkedHashMap<>();
        if (data.isEmpty()) {
            return attributes;
        }
        for (String entry : data.split("&")) {
            String[] parts = entry.split("[=:]", 3);
            if (parts.length < 3) {
                throw new IOException("Malformed session attribute");
            }
            String name = URLDecoder.decode(parts[0], StandardCharsets.UTF_8);
            String text = URLDecoder.decode(parts[2], StandardCharsets.UTF_8);
            attributes.put(name, switch (parts[1]) {
                case "s" -> text;
                case "l" -> Long.valueOf(text);
                case "i" -> Integer.valueOf(text);
                case "b" -> Boolean.valueOf(text);
                case "d" -> new Date(Long.parseLong(text));
                default -> throw new IOException("Unknown session attribute type " + parts[1]);
            });
        }
        return attributes;
    }

    public WebSession load(String id) {
        try (Connection connection = dataSource.getConnection();
                PreparedStatement statement = connection.prepareStatement(
                        "SELECT lastaccess, attributes FROM " + TABLE + " WHERE id = ?")) {
            statement.setString(1, id);
            try (ResultSet result = statement.executeQuery()) {
                if (result.next()) {
                    return new WebSession(id, decode(result.getString(2)), result.getLong(1));
                }
            }
        } catch (SQLException | IOException | NumberFormatException e) {
            LOGGER.warn("Session load error", e);
        }
        return null;
    }

    public void save(WebSession session) {
        try (Connection connection = dataSource.getConnection()) {
            String attributes = encode(session.getAttributes());
            try (PreparedStatement statement = connection.prepareStatement(
                    "UPDATE " + TABLE + " SET lastaccess = ?, attributes = ? WHERE id = ?")) {
                statement.setLong(1, session.getLastAccess());
                statement.setString(2, attributes);
                statement.setString(3, session.getId());
                if (statement.executeUpdate() > 0) {
                    return;
                }
            }
            try (PreparedStatement statement = connection.prepareStatement(
                    "INSERT INTO " + TABLE + " (id, lastaccess, attributes) VALUES (?, ?, ?)")) {
                statement.setString(1, session.getId());
                statement.setLong(2, session.getLastAccess());
                statement.setString(3, attributes);
                statement.executeUpdate();
            }
        } catch (SQLException | IOException e) {
            LOGGER.warn("Session save error", e);
        }
    }

    public void delete(String id) {
        try (Connection connection = dataSource.getConnection();
                PreparedStatement statement = connection.prepareStatement(
                        "DELETE FROM " + TABLE + " WHERE id = ?")) {
            statement.setString(1, id);
            statement.executeUpdate();
        } catch (SQLException e) {
            LOGGER.warn("Session delete error", e);
        }
    }

}
