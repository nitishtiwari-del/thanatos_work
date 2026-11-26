/*
 * Copyright 2023 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.webserver.http.Filter;
import io.helidon.webserver.http.FilterChain;
import io.helidon.webserver.http.RoutingRequest;
import io.helidon.webserver.http.RoutingResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.helper.SessionHelper;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.io.Writer;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardOpenOption;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.util.Locale;

/**
 * Writes one line per request in the common log format.
 */
public class WebRequestLog implements Filter, AutoCloseable {

    private static final Logger LOGGER = LoggerFactory.getLogger(WebRequestLog.class);

    private static final String DATE_PLACEHOLDER = "yyyy_mm_dd";

    private static final DateTimeFormatter TIMESTAMP_FORMAT = DateTimeFormatter
            .ofPattern("dd/MMM/yyyy:HH:mm:ss ZZZ", Locale.getDefault());

    private static final DateTimeFormatter FILE_DATE_FORMAT = DateTimeFormatter
            .ofPattern("yyyy_MM_dd", Locale.ROOT);

    private final Writer writer;

    public WebRequestLog(String path) throws IOException {
        Path file = Path.of(path.replace(
                DATE_PLACEHOLDER, FILE_DATE_FORMAT.format(ZonedDateTime.now(ZoneOffset.UTC))));
        Path directory = file.getParent();
        if (directory != null) {
            Files.createDirectories(directory);
        }
        writer = Files.newBufferedWriter(
                file, StandardCharsets.UTF_8, StandardOpenOption.CREATE, StandardOpenOption.APPEND);
        LOGGER.info("Opened {}", file);
    }

    @Override
    public void filter(FilterChain chain, RoutingRequest request, RoutingResponse response) {
        ZonedDateTime timestamp = ZonedDateTime.now(ZoneOffset.UTC);
        try {
            chain.proceed();
        } finally {
            log(request, response, timestamp);
        }
    }

    private void log(RoutingRequest request, RoutingResponse response, ZonedDateTime timestamp) {
        Long userId = request.context().get(WebSession.class)
                .map(session -> (Long) session.getAttribute(SessionHelper.USER_ID_KEY))
                .orElse(null);
        String line = String.format("%s - %s [%s] \"%s %s %s\" %d %d%n",
                request.remotePeer().host(),
                userId != null ? String.valueOf(userId) : "-",
                TIMESTAMP_FORMAT.format(timestamp),
                request.prologue().method().text(),
                request.requestedUri().toUri(),
                request.prologue().rawProtocol(),
                response.status().code(),
                response.headers().contentLength().orElseGet(response::bytesWritten));
        try {
            synchronized (writer) {
                writer.write(line);
                writer.flush();
            }
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    @Override
    public void close() throws IOException {
        writer.close();
    }

}
