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

import io.helidon.common.media.type.MediaTypes;
import io.helidon.common.parameters.Parameters;
import io.helidon.common.uri.UriQuery;
import io.helidon.http.HeaderName;
import io.helidon.http.HeaderNames;
import io.helidon.http.Headers;
import io.helidon.http.Method;
import io.helidon.http.ServerRequestHeaders;
import io.helidon.http.Status;
import io.helidon.http.WritableHeaders;
import io.helidon.webserver.http.ServerRequest;
import org.traccar.api.ApiException;
import org.traccar.api.security.UserPrincipal;
import org.traccar.helper.DateUtil;

import java.io.IOException;
import java.io.InputStream;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.util.Date;
import java.util.List;
import java.util.Map;
import java.util.function.Function;

/**
 * Request view shared by the API dispatcher, authentication, the audit log and the in-process API invoker.
 */
public class WebRequest {

    private static final String COOKIE_NAME = "JSESSIONID";

    private final String method;
    private final String path;
    private final UriQuery query;
    private final Headers headers;
    private final InputStream content;
    private final String remoteAddress;
    private final WebSessionManager sessionManager;

    private Map<String, String> pathParameters = Map.of();
    private Parameters formParameters;
    private UserPrincipal principal;

    private WebSession session;
    private boolean sessionResolved;
    private boolean sessionCookieRequired;

    public WebRequest(ServerRequest request, WebSessionManager sessionManager) {
        this(request.prologue().method().text(), request.path().absolute().path(), request.query(),
                request.headers(), request.content().inputStream(),
                request.remotePeer().host(), sessionManager);
    }

    public WebRequest(
            String method, String path, UriQuery query, Headers headers, InputStream content,
            String remoteAddress, WebSessionManager sessionManager) {
        this.method = method;
        this.path = path;
        this.query = query;
        this.headers = headers;
        this.content = content;
        this.remoteAddress = remoteAddress;
        this.sessionManager = sessionManager;
    }

    public static WebRequest local(String path, UriQuery query, Map<String, String> headers) {
        WritableHeaders<?> writableHeaders = WritableHeaders.create();
        headers.forEach((name, value) -> writableHeaders.set(HeaderNames.create(name), value));
        return new WebRequest(
                Method.GET.text(), path, query, writableHeaders,
                InputStream.nullInputStream(), null, null);
    }

    public String getMethod() {
        return method;
    }

    public String getPath() {
        return path;
    }

    public UriQuery getQuery() {
        return query;
    }

    public Headers getHeaders() {
        return headers;
    }

    public String getRemoteAddress() {
        return remoteAddress;
    }

    public InputStream getContent() {
        return content;
    }

    public String getHeader(String name) {
        return getHeader(HeaderNames.create(name));
    }

    public String getHeader(HeaderName name) {
        return headers.first(name).orElse(null);
    }

    public List<String> getQueryParameters(String name) {
        return query.all(name, List::of);
    }

    public String getQueryParameter(String name) {
        List<String> values = getQueryParameters(name);
        return values.isEmpty() ? null : values.getFirst();
    }

    public Map<String, String> getPathParameters() {
        return pathParameters;
    }

    public void setPathParameters(Map<String, String> pathParameters) {
        this.pathParameters = pathParameters;
    }

    public String getPathParameter(String name) {
        return pathParameters.get(name);
    }

    /**
     * Form parameters of the request entity. Reading them requires a form encoded entity.
     */
    public Parameters getFormParameters() {
        if (formParameters == null) {
            if (!headers.contains(HeaderNames.CONTENT_TYPE)
                    || !headers.contentType().orElseThrow().test(MediaTypes.APPLICATION_FORM_URLENCODED)) {
                throw new IllegalStateException("The @FormParam is utilized when the content type of the request "
                        + "entity is not application/x-www-form-urlencoded");
            }
            try {
                formParameters = UriQuery.create(new String(content.readAllBytes(), StandardCharsets.UTF_8));
            } catch (IOException e) {
                throw new UncheckedIOException(e);
            }
        }
        return formParameters;
    }

    public String getFormParameter(String name) {
        return getFormParameters().first(name).orElse(null);
    }

    private static <T> T convert(String value, Function<String, T> converter) {
        try {
            return converter.apply(value);
        } catch (RuntimeException e) {
            throw new ApiException(Status.NOT_FOUND_404.code());
        }
    }

    public String getQueryString(String name) {
        String value = getQueryParameter(name);
        return value != null && !value.isEmpty() ? value : null;
    }

    public boolean getQueryBoolean(String name) {
        return Boolean.parseBoolean(getQueryParameter(name));
    }

    public long getQueryLong(String name) {
        String value = getQueryParameter(name);
        return value == null || value.isEmpty() ? 0 : convert(value, Long::parseLong);
    }

    public int getQueryInteger(String name) {
        String value = getQueryParameter(name);
        return value == null || value.isEmpty() ? 0 : convert(value, Integer::parseInt);
    }

    public double getQueryDouble(String name) {
        String value = getQueryParameter(name);
        return value == null || value.isEmpty() ? 0 : convert(value, Double::parseDouble);
    }

    public Date getQueryDate(String name) {
        String value = getQueryParameter(name);
        return value != null ? convert(value, DateUtil::parseDate) : null;
    }

    public List<Long> getQueryLongs(String name) {
        return getQueryParameters(name).stream().map(value -> convert(value, Long::parseLong)).toList();
    }

    public long getPathLong(String name) {
        return convert(getPathParameter(name), Long::parseLong);
    }

    public int getPathInteger(String name) {
        return convert(getPathParameter(name), Integer::parseInt);
    }

    public Date getFormDate(String name) {
        String value = getFormParameter(name);
        return value != null ? convert(value, DateUtil::parseDate) : null;
    }

    public Integer getFormInteger(String name) {
        String value = getFormParameter(name);
        return value != null && !value.isEmpty() ? convert(value, Integer::valueOf) : null;
    }

    public long getFormLong(String name) {
        String value = getFormParameter(name);
        return value == null || value.isEmpty() ? 0 : convert(value, Long::parseLong);
    }

    public UserPrincipal getPrincipal() {
        return principal;
    }

    public void setPrincipal(UserPrincipal principal) {
        this.principal = principal;
    }

    public long getUserId() {
        return principal != null ? principal.getUserId() : 0;
    }

    public WebSession getSession(boolean create) {
        if (!sessionResolved) {
            sessionResolved = true;
            if (sessionManager != null) {
                String id = headers.contains(HeaderNames.COOKIE)
                        ? ServerRequestHeaders.create(headers).cookies().first(COOKIE_NAME).orElse(null)
                        : null;
                if (id != null) {
                    session = sessionManager.find(id);
                }
            }
        }
        if (session == null && create && sessionManager != null) {
            session = sessionManager.create();
            sessionCookieRequired = true;
        }
        return session;
    }

    public void invalidateSession() {
        WebSession current = getSession(false);
        if (current != null) {
            sessionManager.remove(current.getId());
            session = null;
        }
    }

    /**
     * Drops the current session and starts a new one, so that a login never reuses an existing identifier.
     */
    public WebSession recreateSession() {
        WebSession current = getSession(false);
        if (current != null) {
            sessionManager.remove(current.getId());
        }
        session = sessionManager.create();
        sessionResolved = true;
        sessionCookieRequired = true;
        return session;
    }

    public void saveSession() {
        if (session != null && sessionManager != null) {
            sessionManager.save(session);
        }
    }

    public boolean isSessionCookieRequired() {
        return sessionCookieRequired;
    }

}
