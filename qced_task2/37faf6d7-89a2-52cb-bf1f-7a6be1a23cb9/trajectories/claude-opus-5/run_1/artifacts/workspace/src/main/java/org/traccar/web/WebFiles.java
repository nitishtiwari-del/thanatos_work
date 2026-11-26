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
import io.helidon.http.HeaderNames;
import io.helidon.http.Method;
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.Path;
import java.time.Instant;
import java.time.temporal.ChronoField;
import java.util.List;

/**
 * Serves files of a directory. It answers a redirect for a directory without a trailing slash, the welcome file of a
 * directory that has one, and otherwise the file itself with caching and range support.
 */
public class WebFiles {

    private static final String WELCOME_FILE = "index.html";
    private static final int BUFFER_SIZE = 8192;

    private final Path base;
    private final String cacheControl;
    private final OverrideTextFormatter textFormatter;

    public WebFiles(Path base, String cacheControl, OverrideTextFormatter textFormatter) {
        this.base = base;
        this.cacheControl = cacheControl;
        this.textFormatter = textFormatter;
    }

    /**
     * Resolves a request path inside the directory, or null when it escapes it.
     */
    private Path resolve(String path) {
        Path resolved = base.resolve(path.startsWith("/") ? path.substring(1) : path).normalize();
        return resolved.startsWith(base) ? resolved : null;
    }

    public boolean isFile(String path) {
        Path file = resolve(path);
        return file != null && Files.isRegularFile(file, LinkOption.NOFOLLOW_LINKS);
    }

    public void serve(ServerRequest request, ServerResponse response, String path) {
        Path file = resolve(path);
        if (file == null || !Files.exists(file)) {
            WebErrorPage.send(request, response, Status.NOT_FOUND_404.code());
            return;
        }
        if (Files.isDirectory(file)) {
            if (!path.endsWith("/")) {
                response.status(Status.FOUND_302);
                response.header(HeaderNames.LOCATION, request.path().absolute().path() + "/");
                response.send();
                return;
            }
            Path welcome = file.resolve(WELCOME_FILE);
            if (!Files.isRegularFile(welcome)) {
                WebErrorPage.send(request, response, Status.FORBIDDEN_403.code());
                return;
            }
            file = welcome;
        }

        Method method = request.prologue().method();
        if (!method.equals(Method.GET) && !method.equals(Method.HEAD)) {
            WebErrorPage.send(request, response, Status.METHOD_NOT_ALLOWED_405.code());
            return;
        }

        try {
            sendFile(request, response, file, method.equals(Method.GET));
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    private void sendFile(
            ServerRequest request, ServerResponse response, Path file, boolean body) throws IOException {

        Instant modified = Files.getLastModifiedTime(file).toInstant().with(ChronoField.NANO_OF_SECOND, 0);

        var since = request.headers().ifModifiedSince();
        if (since.isPresent() && !modified.isAfter(since.get().toInstant())) {
            response.header(HeaderNames.ACCEPT_RANGES, "bytes");
            response.status(Status.NOT_MODIFIED_304);
            response.send();
            return;
        }

        response.headers().lastModified(modified);
        var contentType = MediaTypes.detectType(file.getFileName().toString());
        contentType.ifPresent(type -> response.header(HeaderNames.CONTENT_TYPE, type.text()));
        response.header(HeaderNames.ACCEPT_RANGES, "bytes");
        if (cacheControl != null) {
            response.header(HeaderNames.CACHE_CONTROL, cacheControl);
        }

        byte[] content = body && textFormatter != null
                ? textFormatter.format(contentType.orElse(null), file)
                : null;
        long length = content != null ? content.length : Files.size(file);

        long first = 0;
        long count = length;
        List<String> ranges = request.headers().all(HeaderNames.RANGE, List::of);
        if (!ranges.isEmpty()) {
            long[] range = parseRange(ranges.getFirst(), length);
            if (range == null) {
                response.headers().clear();
                response.header(HeaderNames.CONTENT_RANGE, "bytes */" + length);
                response.header(HeaderNames.CACHE_CONTROL, "must-revalidate,no-cache,no-store");
                response.header(HeaderNames.CONTENT_TYPE, "text/html;charset=iso-8859-1");
                response.status(Status.create(416, "Range Not Satisfiable"));
                response.send();
                return;
            }
            first = range[0];
            count = range[1] - range[0] + 1;
            response.status(Status.PARTIAL_CONTENT_206);
            response.header(HeaderNames.CONTENT_RANGE, "bytes " + range[0] + "-" + range[1] + "/" + length);
        }

        if (!body) {
            response.contentLength(count);
            response.send();
        } else if (content != null) {
            response.send(content, (int) first, (int) count);
        } else {
            response.contentLength(count);
            try (InputStream input = Files.newInputStream(file); OutputStream output = response.outputStream()) {
                input.skipNBytes(first);
                copy(input, output, count);
            }
        }
    }

    private static void copy(InputStream input, OutputStream output, long count) throws IOException {
        byte[] buffer = new byte[BUFFER_SIZE];
        long remaining = count;
        while (remaining > 0) {
            int read = input.read(buffer, 0, (int) Math.min(buffer.length, remaining));
            if (read < 0) {
                break;
            }
            output.write(buffer, 0, read);
            remaining -= read;
        }
    }

    /**
     * Parses a single byte range, returning null when it cannot be satisfied.
     */
    private static long[] parseRange(String value, long length) {
        if (!value.startsWith("bytes=") || value.contains(",")) {
            return null;
        }
        String[] parts = value.substring("bytes=".length()).split("-", 2);
        try {
            long first;
            long last;
            if (parts[0].isEmpty()) {
                long suffix = Long.parseLong(parts[1]);
                first = Math.max(0, length - suffix);
                last = length - 1;
            } else {
                first = Long.parseLong(parts[0]);
                last = parts.length > 1 && !parts[1].isEmpty() ? Long.parseLong(parts[1]) : length - 1;
            }
            last = Math.min(last, length - 1);
            return first > last ? null : new long[] {first, last};
        } catch (NumberFormatException e) {
            return null;
        }
    }

}
