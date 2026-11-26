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

import io.helidon.http.HeaderNames;
import io.helidon.webserver.http.Filter;
import io.helidon.webserver.http.FilterChain;
import io.helidon.webserver.http.RoutingRequest;
import io.helidon.webserver.http.RoutingResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.ApiContext;
import org.traccar.helper.SessionHelper;

import java.io.IOException;
import java.io.Writer;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardOpenOption;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Writes a line for every request, in the format the original server wrote them in. The original
 * reported the user of the session the request carried, so a request that carries a session of a
 * signed in user is reported with that user.
 */
public class WebRequestLog implements Filter {

    private static final Logger LOGGER = LoggerFactory.getLogger(WebRequestLog.class);

    private static final DateTimeFormatter DATE_FORMAT = DateTimeFormatter
            .ofPattern("dd/MMM/yyyy:HH:mm:ss Z", Locale.ENGLISH).withZone(ZoneOffset.UTC);

    private final Writer writer;
    private final SessionManager sessionManager;

    public WebRequestLog(Path path, SessionManager sessionManager) throws IOException {
        this.sessionManager = sessionManager;
        writer = Files.newBufferedWriter(path, StandardCharsets.UTF_8,
                StandardOpenOption.CREATE, StandardOpenOption.WRITE, StandardOpenOption.APPEND);
    }

    @Override
    public void filter(FilterChain chain, RoutingRequest request, RoutingResponse response) {
        long timestamp = System.currentTimeMillis();
        chain.proceed();
        log(request, response, timestamp);
    }

    private void log(RoutingRequest request, RoutingResponse response, long timestamp) {
        try {
            writer.write(String.format("%s - %s [%s] \"%s %s %s\" %d %s",
                    request.remotePeer().host(),
                    userId(request),
                    DATE_FORMAT.format(Instant.ofEpochMilli(timestamp)),
                    request.prologue().method().name(),
                    requestUri(request),
                    protocol(request),
                    response.status().code(),
                    contentBytes(request, response)));
            writer.write('\n');
            writer.flush();
        } catch (IOException e) {
            LOGGER.warn("Request log write failed", e);
        }
    }

    /**
     * Protocol of the request the way the original server named it, which carries the version
     * the request was sent with.
     */
    private String protocol(RoutingRequest request) {
        String protocol = request.prologue().protocol();
        return protocol + "/" + request.prologue().protocolVersion();
    }

    /**
     * Bytes the handlers of the request wrote, which the original server reported for every
     * response.
     */
    private long contentBytes(RoutingRequest request, RoutingResponse response) {
        Long counted = WebRequests.bytesSent(request);
        return counted == null ? 0 : counted;
    }

    /**
     * User of the session the request carries. The original server knew the sessions of its
     * container, which the sessions of the API are part of, so it reported the user of a
     * request that carries a session.
     */
    private String userId(RoutingRequest request) {
        Map<String, List<String>> cookies = ApiContext.parseCookies(
                request.headers().first(HeaderNames.COOKIE).orElse(null));
        List<String> values = cookies.get(SessionManager.COOKIE_NAME);
        WebSession session = values == null || values.isEmpty() ? null
                : sessionManager.getSession(values.get(0), false);
        if (session != null) {
            Object userId = session.getAttribute(SessionHelper.USER_ID_KEY);
            if (userId != null) {
                return String.valueOf(userId);
            }
        }
        return "-";
    }

    /**
     * Address of the request as it was sent, which the original reported in its log.
     */
    private String requestUri(RoutingRequest request) {
        String authority = request.headers().first(HeaderNames.HOST).orElse(null);
        if (authority == null) {
            authority = request.localPeer().host() + ":" + request.localPeer().port();
        }
        String path = request.path().rawPath();
        String query = request.prologue().hasQuery() ? request.prologue().query().rawValue() : null;
        return "http://" + authority + path + (query != null && !query.isEmpty() ? "?" + query : "");
    }

}
