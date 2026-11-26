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
package org.traccar.api;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.traccar.api.security.UserPrincipal;
import org.traccar.helper.DateUtil;
import org.traccar.web.SessionManager;
import org.traccar.web.WebSession;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.Date;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Per-request context passed to resource handlers: request information, path and query
 * parameters, the authenticated principal, the session and helpers for reading entities.
 */
public class ApiContext {

    private final ApiRequest request;
    private final ObjectMapper objectMapper;
    private final UserPrincipal principal;
    private final RouteTable.Match match;
    private final Map<String, List<String>> queryParameters;
    private final SessionManager sessionManager;

    private WebSession session;
    private byte[] content;
    private Map<String, List<String>> formParameters;

    public ApiContext(
            ApiRequest request, ObjectMapper objectMapper, UserPrincipal principal,
            RouteTable.Match match, Map<String, List<String>> queryParameters,
            WebSession session, SessionManager sessionManager) {
        this.request = request;
        this.objectMapper = objectMapper;
        this.principal = principal;
        this.match = match;
        this.queryParameters = queryParameters;
        this.session = session;
        this.sessionManager = sessionManager;
    }

    public ApiRequest request() {
        return request;
    }

    public ObjectMapper objectMapper() {
        return objectMapper;
    }

    public UserPrincipal principal() {
        return principal;
    }

    public long getUserId() {
        return principal != null ? principal.getUserId() : 0;
    }

    public UserPrincipal getUserPrincipal() {
        return principal;
    }

    /**
     * Returns a copy of the context with the authenticated principal set.
     */
    public ApiContext withPrincipal(UserPrincipal value) {
        return new ApiContext(request, objectMapper, value, match, queryParameters,
                session, sessionManager);
    }

    public String path() {
        return request.path();
    }

    public String pathParam(String name) {
        String value = match.pathParameters().get(name);
        if (value == null) {
            throw new IllegalArgumentException("Path parameter is not available: " + name);
        }
        return value;
    }

    /**
     * Reads a path parameter as a number. Values that cannot be converted are reported the way
     * the original API reported a parameter it could not convert.
     */
    public long pathLong(String name) {
        String value = pathParam(name);
        try {
            return Long.parseLong(value);
        } catch (NumberFormatException e) {
            throw new ApiException(404, e);
        }
    }

    public int pathInt(String name) {
        String value = pathParam(name);
        try {
            return Integer.parseInt(value);
        } catch (NumberFormatException e) {
            throw new ApiException(404, e);
        }
    }

    /**
     * Media type the response entity is written with, as negotiated for the request.
     */
    public String negotiatedType() {
        return match != null ? match.mediaType() : null;
    }

    public Route route() {
        return match != null ? match.route() : null;
    }

    public String queryParam(String name) {
        List<String> values = queryParameters.get(name);
        return values == null || values.isEmpty() ? null : values.get(0);
    }

    public List<String> queryParams(String name) {
        List<String> values = queryParameters.get(name);
        return values == null ? List.of() : values;
    }

    public List<Long> queryLongs(String name) {
        List<Long> values = new ArrayList<>();
        for (String value : queryParams(name)) {
            values.add(Long.parseLong(value));
        }
        return values;
    }

    public long queryLong(String name) {
        String value = queryParam(name);
        return value != null ? Long.parseLong(value) : 0;
    }

    public double queryDouble(String name) {
        String value = queryParam(name);
        return value != null ? Double.parseDouble(value) : 0;
    }

    /**
     * Returns the query string of the request as it was received.
     */
    public String queryText() {
        return request.query();
    }

    public int queryInt(String name) {
        String value = queryParam(name);
        return value != null ? Integer.parseInt(value) : 0;
    }

    public boolean queryBoolean(String name) {
        String value = queryParam(name);
        return value != null && Boolean.parseBoolean(value);
    }

    /**
     * Reads a query parameter as a date. Dates that cannot be parsed are reported the way the
     * original API reported a parameter it could not convert.
     */
    public Date queryDate(String name) {
        String value = queryParam(name);
        if (value == null) {
            return null;
        }
        try {
            return DateUtil.parseDate(value);
        } catch (DateTimeParseException e) {
            throw new ApiException(404, e);
        }
    }

    public String header(String name) {
        return request.header(name);
    }

    public Map<String, List<String>> cookies() {
        return parseCookies(header("Cookie"));
    }

    public String remoteAddress() {
        return request.remoteAddress();
    }

    public static Map<String, List<String>> parseCookies(String headerValue) {
        Map<String, List<String>> cookies = new LinkedHashMap<>();
        if (headerValue != null) {
            for (String cookie : headerValue.split(";")) {
                int equals = cookie.indexOf('=');
                if (equals > 0) {
                    cookies.computeIfAbsent(
                            cookie.substring(0, equals).trim(), key -> new ArrayList<>())
                            .add(cookie.substring(equals + 1).trim());
                }
            }
        }
        return cookies;
    }

    public WebSession session() {
        return session;
    }

    /**
     * Returns the session of the request, creating it when it does not exist. A newly created
     * session replaces the current one and is announced to the client with a cookie.
     */
    public WebSession createSession() {
        if (session != null) {
            sessionManager.invalidate(session);
        }
        session = sessionManager.createSession();
        return session;
    }

    public byte[] content() {
        if (content == null) {
            try (InputStream input = request.content()) {
                ByteArrayOutputStream output = new ByteArrayOutputStream();
                input.transferTo(output);
                content = output.toByteArray();
            } catch (IOException e) {
                throw new IllegalStateException(e);
            }
        }
        return content;
    }

    public String contentText() {
        return new String(content(), StandardCharsets.UTF_8);
    }

    /**
     * Returns the form parameters of the request entity. Fails the way the original API did
     * when the entity is not form encoded.
     */
    public Map<String, List<String>> formParameters() {
        if (formParameters == null) {
            String contentType = header("Content-Type");
            if (contentType == null || !contentType.startsWith("application/x-www-form-urlencoded")) {
                throw new IllegalStateException(
                        "The form parameter is utilized when the content type of the request "
                        + "entity is not application/x-www-form-urlencoded");
            }
            formParameters = parseFormParameters(contentText());
        }
        return formParameters;
    }

    public String formParam(String name) {
        List<String> values = formParameters().get(name);
        return values == null || values.isEmpty() ? null : values.get(0);
    }

    public long formLong(String name) {
        String value = formParam(name);
        return value != null ? Long.parseLong(value) : 0;
    }

    /**
     * Reads a form parameter as a date. Dates that cannot be parsed are reported the way the
     * original API reported a parameter it could not convert.
     */
    public Date formDate(String name) {
        String value = formParam(name);
        if (value == null) {
            return null;
        }
        try {
            return DateUtil.parseDate(value);
        } catch (DateTimeParseException e) {
            throw new ApiException(404, e);
        }
    }

    public static Map<String, List<String>> parseFormParameters(String body) {
        Map<String, List<String>> result = new LinkedHashMap<>();
        if (!body.isEmpty()) {
            for (String pair : body.split("&")) {
                if (pair.isEmpty()) {
                    continue;
                }
                int separator = pair.indexOf('=');
                String key = separator >= 0 ? pair.substring(0, separator) : pair;
                String value = separator >= 0 ? pair.substring(separator + 1) : "";
                result.computeIfAbsent(key, k -> new ArrayList<>()).add(decode(value));
            }
        }
        return result;
    }

    private static String decode(String value) {
        return URLDecoder.decode(value, StandardCharsets.UTF_8);
    }

    /**
     * Reads the request entity as the given type. Requests without a content type are
     * rejected the way the original API rejected them; reading failures are reported as
     * bad requests with the message of the underlying parsing failure.
     */
    public <T> T entity(Class<T> type) {
        if (header("Content-Type") == null) {
            throw new ApiException(415);
        }
        try {
            return objectMapper.readValue(content(), type);
        } catch (IOException e) {
            throw new EntityReaderException(e.getMessage(), e);
        }
    }

    public <T> T entity(TypeReference<T> type) {
        if (header("Content-Type") == null) {
            throw new ApiException(415);
        }
        try {
            return objectMapper.readValue(content(), type);
        } catch (IOException e) {
            throw new EntityReaderException(e.getMessage(), e);
        }
    }

    /**
     * Reads the request entity into a temporary file, the way the original API provided
     * uploaded content to resources. The caller is responsible for deleting the file.
     */
    public File entityFile() throws IOException {
        if (header("Content-Type") == null) {
            throw new ApiException(415);
        }
        File file = File.createTempFile("upload", null);
        try (var output = new FileOutputStream(file)) {
            output.write(content());
        }
        return file;
    }

    /**
     * Failure of reading the request entity. Reported to the client as plain text with the
     * message of the parsing failure.
     */
    public static class EntityReaderException extends RuntimeException {

        public EntityReaderException(String message, Throwable cause) {
            super(message, cause);
        }

    }

}
