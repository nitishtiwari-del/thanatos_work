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
import org.traccar.api.ApiContext;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;
import org.traccar.api.security.PermissionsService;
import org.traccar.database.StatisticsManager;
import org.traccar.model.Device;
import org.traccar.storage.Storage;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;

import jakarta.inject.Inject;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.util.Date;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Serves the media files of devices. Requests are answered only for devices the user has access
 * to, and the content is isolated from the rest of the application.
 */
public class MediaHandler {

    private static final String SECURITY_POLICY = "sandbox";
    private static final DateTimeFormatter HTTP_DATE =
            DateTimeFormatter.ofPattern("EEE, dd MMM yyyy HH:mm:ss 'GMT'", Locale.ROOT);

    private final Storage storage;
    private final StatisticsManager statisticsManager;
    private final LoginService loginService;
    private final SessionManager sessionManager;
    private final Provider<PermissionsService> permissionsServiceProvider;
    private final Path mediaPath;

    @Inject
    public MediaHandler(
            Storage storage, StatisticsManager statisticsManager, LoginService loginService,
            SessionManager sessionManager, Provider<PermissionsService> permissionsServiceProvider,
            String mediaPath) {
        this.storage = storage;
        this.statisticsManager = statisticsManager;
        this.loginService = loginService;
        this.sessionManager = sessionManager;
        this.permissionsServiceProvider = permissionsServiceProvider;
        this.mediaPath = Path.of(mediaPath);
    }

    public void handle(ServerRequest request, ServerResponse response) throws IOException {
        response.header(HeaderNames.create("content-security-policy"), SECURITY_POLICY);
        LoginResult loginResult;
        try {
            Map<String, List<String>> cookies = ApiContext.parseCookies(
                    request.headers().first(HeaderNames.COOKIE).orElse(null));
            List<String> values = cookies.get(SessionManager.COOKIE_NAME);
            WebSession session = values == null || values.isEmpty() ? null
                    : sessionManager.getSession(values.get(0), false);
            loginResult = loginService.login(session,
                    request.headers().first(HeaderNames.ORIGIN).orElse(null),
                    request.headers().first(HeaderNames.HOST).orElse(null));
            if (loginResult == null || loginResult.getUser() == null) {
                ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                        WebRequests.accept(request), Status.UNAUTHORIZED_401);
                return;
            }
            long userId = loginResult.getUser().getId();
            statisticsManager.registerRequest(userId);

            String path = request.path().rawPath().substring("/api/media".length());
            if (path.startsWith("/")) {
                path = path.substring(1);
            }
            String deviceId = path.split("/")[0];
            Device device = storage.getObject(Device.class, new Request(
                    new Columns.All(), new Condition.Equals("uniqueId", deviceId)));
            if (device != null) {
                permissionsServiceProvider.get().checkPermission(Device.class, userId, device.getId());
                serveFile(request, response, path);
                return;
            }
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.FORBIDDEN_403);
        } catch (SecurityException | StorageException e) {
            response.status(Status.FORBIDDEN_403);
            WebRequests.send(request, response);
        }
    }

    private void serveFile(ServerRequest request, ServerResponse response, String path) throws IOException {
        Path file = mediaPath.resolve(path).normalize();
        if (!file.startsWith(mediaPath) || !Files.isRegularFile(file)) {
            ErrorPage.send(request, response, WebRequests.method(request), WebRequests.requestUrl(request),
                    WebRequests.accept(request), Status.NOT_FOUND_404);
            return;
        }
        boolean head = request.prologue().method().name().equals("HEAD");
        byte[] content = null;
        if (!head) {
            try (InputStream input = Files.newInputStream(file)) {
                content = input.readAllBytes();
            }
        }
        String lastModified = HTTP_DATE.format(ZonedDateTime.ofInstant(
                new Date(Files.getLastModifiedTime(file).toMillis()).toInstant(), ZoneOffset.UTC));
        response.header("Last-Modified", lastModified);
        String name = file.getFileName().toString();
        int extension = name.lastIndexOf('.');
        if (extension >= 0 && extension < name.length() - 1) {
            String mediaType = MimeTypes.getMediaType(name.substring(extension + 1));
            if (mediaType != null) {
                response.header("Content-Type", mediaType);
            }
        }
        response.header("Accept-Ranges", "bytes");
        if (head) {
            WebRequests.send(request, response);
            return;
        }
        String range = request.headers().first(HeaderNames.RANGE).orElse(null);
        if (range != null && range.startsWith("bytes=")) {
            String value = range.substring("bytes=".length());
            String[] parts = value.split("-", 2);
            try {
                int start = parts[0].isEmpty()
                        ? Math.max(0, content.length - Integer.parseInt(parts[1].trim()))
                        : Integer.parseInt(parts[0].trim());
                int end = parts.length > 1 && !parts[1].isEmpty()
                        ? Integer.parseInt(parts[1].trim()) : content.length - 1;
                if (start <= end && start < content.length) {
                    end = Math.min(end, content.length - 1);
                    byte[] partial = new byte[end - start + 1];
                    System.arraycopy(content, start, partial, 0, partial.length);
                    response.status(Status.PARTIAL_CONTENT_206);
                    response.header("Content-Range",
                            "bytes " + start + "-" + end + "/" + content.length);
                    WebRequests.send(request, response, partial);
                    return;
                }
            } catch (NumberFormatException e) {
                throw new IOException(e);
            }
        }
        WebRequests.send(request, response, content);
    }

}
