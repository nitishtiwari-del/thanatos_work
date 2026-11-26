/*
 * Copyright 2022 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.http.Status;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import io.netty.handler.codec.http.HttpHeaderNames;
import org.traccar.api.security.LoginResult;
import org.traccar.api.security.LoginService;
import org.traccar.api.security.PermissionsService;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.database.StatisticsManager;
import org.traccar.model.Device;
import org.traccar.storage.Storage;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebErrorPage;
import org.traccar.web.WebFiles;
import org.traccar.web.WebRequest;
import org.traccar.web.WebServer;
import org.traccar.web.WebSessionManager;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.nio.file.Path;

/**
 * Serves device media after checking that the session may access the device the files belong to.
 */
@Singleton
public class MediaFilter implements Handler {

    private final Storage storage;
    private final StatisticsManager statisticsManager;
    private final LoginService loginService;
    private final WebSessionManager sessionManager;
    private final PermissionsService permissionsService;
    private final WebFiles files;

    @Inject
    public MediaFilter(
            Config config, Storage storage, StatisticsManager statisticsManager, LoginService loginService,
            WebSessionManager sessionManager, PermissionsService permissionsService) {
        this.storage = storage;
        this.statisticsManager = statisticsManager;
        this.loginService = loginService;
        this.sessionManager = sessionManager;
        this.permissionsService = permissionsService;
        files = new WebFiles(Path.of(config.getString(Keys.MEDIA_PATH)), null, null);
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        response.header(HttpHeaderNames.CONTENT_SECURITY_POLICY.toString(), "sandbox");
        try {
            LoginResult loginResult = loginService.login(new WebRequest(request, sessionManager));
            if (loginResult == null || loginResult.getUser() == null) {
                WebErrorPage.send(request, response, Status.UNAUTHORIZED_401.code());
                return;
            }
            long userId = loginResult.getUser().getId();
            statisticsManager.registerRequest(userId);

            String path = WebServer.relativePath(request);
            String[] parts = path.split("/");
            if (parts.length >= 2) {
                Device device = storage.getObject(Device.class, new Request(
                        new Columns.All(), new Condition.Equals("uniqueId", parts[1])));
                if (device != null) {
                    permissionsService.checkPermission(Device.class, userId, device.getId());
                    files.serve(request, response, path);
                    return;
                }
            }

            WebErrorPage.send(request, response, Status.FORBIDDEN_403.code());
        } catch (SecurityException | StorageException e) {
            response.status(Status.FORBIDDEN_403);
            response.send();
        }
    }

}
