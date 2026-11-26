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

import com.google.inject.Provider;
import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.traccar.api.security.PermissionsService;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.model.Server;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import java.io.IOException;
import java.io.InputStream;
import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.util.Date;
import java.util.Locale;

/**
 * Serves the web application. Files of the override directory take precedence over the
 * application directory, application routes are answered with the index page, and text content
 * is completed with the settings of the server.
 */
public class StaticContentHandler {

    private static final String WELCOME_FILE = "index.html";
    private static final String OVERRIDE_PREFIX = "/override";
    private static final DateTimeFormatter HTTP_DATE =
            DateTimeFormatter.ofPattern("EEE, dd MMM yyyy HH:mm:ss 'GMT'", Locale.ROOT);

    private final Path basePath;
    private final Path overridePath;
    private final String cacheControl;
    private final Provider<PermissionsService> permissionsServiceProvider;

    @Inject
    public StaticContentHandler(
            Config config, Provider<PermissionsService> permissionsServiceProvider) throws IOException {
        this.basePath = Path.of(config.getString(Keys.WEB_PATH)).toRealPath();
        this.overridePath = Path.of(config.getString(Keys.WEB_OVERRIDE)).toRealPath();
        this.cacheControl = config.getString(Keys.WEB_CACHE_CONTROL);
        this.permissionsServiceProvider = permissionsServiceProvider;
    }

    public void handle(ServerRequest request, ServerResponse response) throws IOException {
        switch (request.prologue().method().name()) {
            case "GET", "HEAD" -> serve(request, response, decode(request.path().rawPath()));
            case "POST" -> ErrorPage.send(request, response, "POST", WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.METHOD_NOT_ALLOWED_405,
                    "HTTP method POST is not supported by this URL");
            case "OPTIONS" -> {
                response.status(Status.OK_200);
                response.header("Allow", "GET, HEAD, OPTIONS");
                WebRequests.send(request, response);
            }
            case "PUT", "DELETE", "TRACE" -> {
                response.status(Status.METHOD_NOT_ALLOWED_405);
                response.header("Cache-Control", "must-revalidate,no-cache,no-store");
                WebRequests.send(request, response);
            }
            default -> {
                response.status(Status.NOT_IMPLEMENTED_501);
                response.header("Cache-Control", "must-revalidate,no-cache,no-store");
                WebRequests.send(request, response);
            }
        }
    }

    /**
     * Resolves the request to a file of the application or the override directory. Files of the
     * override directory are addressed through the override path, and requests the override
     * directory does not answer with a file of its own are answered by the application directory.
     */
    private void serve(ServerRequest request, ServerResponse response, String path) throws IOException {
        if (path.equals(OVERRIDE_PREFIX) || path.startsWith(OVERRIDE_PREFIX + "/")) {
            String relative = path.substring(OVERRIDE_PREFIX.length());
            if (!relative.startsWith("/") && !relative.isEmpty()) {
                relative = "/" + relative;
            }
            serveDirectory(request, response, overridePath, relative, path);
            return;
        }
        Path overrideCandidate = resolve(overridePath, path);
        if (overrideCandidate != null && Files.isRegularFile(overrideCandidate)) {
            if (path.endsWith("/")) {
                redirect(request, response, OVERRIDE_PREFIX + stripSlash(path) + "/");
                return;
            }
            serveFile(request, response, overrideCandidate, overridePath, OVERRIDE_PREFIX + path);
            return;
        }
        String accept = WebRequests.accept(request);
        String last = path.endsWith("/") ? "" : path.substring(path.lastIndexOf('/') + 1);
        boolean appRoute = path.endsWith("/") || !last.contains(".");
        if (accept != null && accept.contains("text/html") && appRoute) {
            serveFile(request, response, resolve(basePath, "/" + WELCOME_FILE), basePath,
                    "/" + WELCOME_FILE);
            return;
        }
        serveDirectory(request, response, basePath, path, path);
    }

    /**
     * Serves the path of a directory, redirecting to the canonical path of directories and
     * answering directories that may not be listed with the index page.
     */
    private void serveDirectory(
            ServerRequest request, ServerResponse response, Path root, String path, String fullPath)
            throws IOException {
        Path file = resolve(root, path);
        if (file != null && Files.isDirectory(file)) {
            if (!path.endsWith("/")) {
                redirect(request, response, fullPath + "/");
                return;
            }
            Path welcome = resolve(file, WELCOME_FILE);
            if (welcome != null && Files.isRegularFile(welcome)) {
                serveFile(request, response, welcome, root, stripSlash(path) + "/" + WELCOME_FILE);
                return;
            }
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.FORBIDDEN_403);
            return;
        }
        if (file != null && Files.isRegularFile(file) && !path.endsWith("/")) {
            serveFile(request, response, file, root, fullPath);
            return;
        }
        ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                WebRequests.accept(request), Status.NOT_FOUND_404);
    }

    /**
     * Serves a single file: the media type by extension, modification time, ranges and the text
     * settings of the server.
     */
    private void serveFile(
            ServerRequest request, ServerResponse response, Path file, Path root, String path)
            throws IOException {
        boolean head = request.prologue().method().name().equals("HEAD");
        if (file == null || !Files.isRegularFile(file)) {
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.NOT_FOUND_404);
            return;
        }
        byte[] content;
        try (InputStream input = Files.newInputStream(file)) {
            content = input.readAllBytes();
        }
        String mediaType = mediaType(file.getFileName().toString());
        String lastModified = HTTP_DATE.format(
                ZonedDateTime.ofInstant(
                        new Date(Files.getLastModifiedTime(file).toMillis()).toInstant(), ZoneOffset.UTC));
        response.header("Last-Modified", lastModified);
        if (mediaType != null) {
            response.header("Content-Type", mediaType);
        }
        response.header("Accept-Ranges", "bytes");
        if (cacheControl != null) {
            response.header("Cache-Control", cacheControl);
        }
        String ifModifiedSince = request.headers().first(HeaderNames.IF_MODIFIED_SINCE).orElse(null);
        if (ifModifiedSince != null && ifModifiedSince.equals(lastModified)) {
            response.status(Status.NOT_MODIFIED_304);
            WebRequests.send(request, response);
            return;
        }
        String range = request.headers().first(HeaderNames.RANGE).orElse(null);
        if (!head && range != null && range.startsWith("bytes=") && applyRange(request, response, content, range)) {
            return;
        }
        if (!head && (mediaType != null && mediaType.equals("text/html")
                || path.endsWith("manifest.webmanifest"))) {
            content = applyText(content);
        }
        if (head) {
            WebRequests.send(request, response);
        } else {
            WebRequests.send(request, response, content);
        }
    }

    private boolean applyRange(
            ServerRequest request, ServerResponse response, byte[] content, String header) {
        String value = header.substring("bytes=".length());
        String[] parts = value.split("-", 2);
        try {
            int start;
            int end;
            if (parts[0].isEmpty()) {
                int length = Integer.parseInt(parts[1].trim());
                start = Math.max(0, content.length - length);
                end = content.length - 1;
            } else {
                start = Integer.parseInt(parts[0].trim());
                end = parts.length > 1 && !parts[1].isEmpty()
                        ? Integer.parseInt(parts[1].trim()) : content.length - 1;
            }
            if (start <= end && start < content.length) {
                end = Math.min(end, content.length - 1);
                byte[] range = new byte[end - start + 1];
                System.arraycopy(content, start, range, 0, range.length);
                response.status(Status.PARTIAL_CONTENT_206);
                response.header("Content-Range", "bytes " + start + "-" + end + "/" + content.length);
                WebRequests.send(request, response, range);
                return true;
            }
        } catch (NumberFormatException e) {
            return false;
        }
        return false;
    }

    /**
     * Replaces the placeholders of the web application with the settings of the server.
     */
    private byte[] applyText(byte[] content) {
        Server server;
        try {
            server = permissionsServiceProvider.get().getServer();
        } catch (StorageException e) {
            throw new RuntimeException(e);
        }
        String title = server.getString("title", "Traccar");
        String description = server.getString("description", "Traccar GPS Tracking System");
        String colorPrimary = server.getString("colorPrimary", "#1a237e");
        return new String(content, StandardCharsets.UTF_8)
                .replace("${title}", title)
                .replace("${description}", description)
                .replace("${colorPrimary}", colorPrimary)
                .getBytes(StandardCharsets.UTF_8);
    }

    /**
     * Resolves the path within the directory, keeping the request inside it. Trailing slashes are
     * insignificant for the lookup, mirroring the original resolution of override files.
     */
    private Path resolve(Path root, String path) {
        String relative = path.startsWith("/") ? path.substring(1) : path;
        while (relative.endsWith("/") && relative.length() > 1) {
            relative = relative.substring(0, relative.length() - 1);
        }
        if (relative.isEmpty()) {
            return root;
        }
        if (relative.contains("..") || relative.startsWith("/")) {
            return null;
        }
        Path candidate = root.resolve(relative).normalize();
        return candidate.startsWith(root) ? candidate : null;
    }

    private String stripSlash(String path) {
        while (path.endsWith("/") && path.length() > 1) {
            path = path.substring(0, path.length() - 1);
        }
        return path;
    }

    private void redirect(ServerRequest request, ServerResponse response, String location) {
        response.status(Status.FOUND_302);
        response.header("Location", location);
        WebRequests.send(request, response);
    }

    private String mediaType(String name) {
        int extension = name.lastIndexOf('.');
        if (extension < 0 || extension == name.length() - 1) {
            return null;
        }
        return MimeTypes.getMediaType(name.substring(extension + 1));
    }

    /**
     * Decodes the encoded path of the request.
     */
    private String decode(String path) {
        return URLDecoder.decode(path, StandardCharsets.UTF_8);
    }

}
