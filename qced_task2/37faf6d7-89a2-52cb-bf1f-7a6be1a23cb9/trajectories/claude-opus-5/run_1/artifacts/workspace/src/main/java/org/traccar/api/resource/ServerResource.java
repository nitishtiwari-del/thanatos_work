/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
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
package org.traccar.api.resource;

import io.helidon.http.Status;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.database.OpenIdProvider;
import org.traccar.geocoder.Geocoder;
import org.traccar.helper.Log;
import org.traccar.helper.LogAction;
import org.traccar.helper.model.UserUtil;
import org.traccar.mail.MailManager;
import org.traccar.model.ObjectOperation;
import org.traccar.model.Server;
import org.traccar.model.User;
import org.traccar.session.cache.CacheManager;
import org.traccar.sms.SmsManager;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.annotation.Nullable;
import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.List;
import java.util.TimeZone;

@Singleton
public class ServerResource extends BaseResource {

    @Inject
    private Config config;

    @Inject
    private CacheManager cacheManager;

    @Inject
    private MailManager mailManager;

    @Inject
    @Nullable
    private SmsManager smsManager;

    @Inject
    @Nullable
    private OpenIdProvider openIdProvider;

    @Inject
    @Nullable
    private Geocoder geocoder;

    @Inject
    private LogAction actionLogger;

    @Override
    public String path() {
        return "server";
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("").permitAll().handler(this::get);
        routes.put("").handler(this::update);
        routes.get("geocode").handler(this::geocode);
        routes.get("timezones").handler(this::timezones);
        routes.post("file/{path}").consumes(ApiMediaTypes.ANY).handler(this::uploadFile);
        routes.get("gc").handler(this::gc);
        routes.get("cache").handler(this::cache);
        routes.post("reboot").handler(this::reboot);
    }

    private ApiResponse get(WebRequest request) throws StorageException {
        Server server = storage.getObject(Server.class, new Request(new Columns.All()));
        server.setEmailEnabled(mailManager.getEmailEnabled());
        server.setTextEnabled(smsManager != null);
        server.setGeocoderEnabled(geocoder != null);
        server.setOpenIdEnabled(openIdProvider != null);
        server.setOpenIdForce(openIdProvider != null && openIdProvider.getForce());
        User user = permissionsService.getUser(getUserId(request));
        if (user != null) {
            if (user.getAdministrator()) {
                server.setStorageSpace(Log.getStorageSpace());
            }
        } else {
            server.setNewServer(UserUtil.isEmpty(storage));
        }
        return ApiResponse.ok(server);
    }

    private ApiResponse update(WebRequest request) throws Exception {
        long userId = getUserId(request);
        Server server = readEntity(request, Server.class);
        permissionsService.checkAdmin(userId);
        storage.updateObject(server, new Request(
                new Columns.Exclude("id"),
                new Condition.Equals("id", server.getId())));
        cacheManager.invalidateObject(true, Server.class, server.getId(), ObjectOperation.UPDATE);
        actionLogger.edit(request, userId, server);
        return ApiResponse.ok(server);
    }

    private ApiResponse geocode(WebRequest request) {
        if (geocoder != null) {
            String address = geocoder.getAddress(
                    request.getQueryDouble("latitude"), request.getQueryDouble("longitude"), null);
            return address != null ? ApiResponse.ok(address) : ApiResponse.noContent();
        } else {
            throw new RuntimeException("Reverse geocoding is not enabled");
        }
    }

    private ApiResponse timezones(WebRequest request) {
        return ApiResponse.ok(List.of(TimeZone.getAvailableIDs()));
    }

    private ApiResponse uploadFile(WebRequest request) throws IOException, StorageException {
        permissionsService.checkAdmin(getUserId(request));
        String root = config.getString(Keys.WEB_OVERRIDE, config.getString(Keys.WEB_PATH));

        var rootPath = Paths.get(root).normalize();
        var outputPath = rootPath.resolve(request.getPathParameter("path")).normalize();
        if (!outputPath.startsWith(rootPath)) {
            return ApiResponse.status(Status.BAD_REQUEST_400.code());
        }

        var directoryPath = outputPath.getParent();
        if (directoryPath != null) {
            Files.createDirectories(directoryPath);
        }

        try (var input = request.getContent(); var output = new FileOutputStream(outputPath.toFile())) {
            input.transferTo(output);
        }
        return ApiResponse.ok();
    }

    private ApiResponse gc(WebRequest request) throws StorageException {
        permissionsService.checkAdmin(getUserId(request));
        System.gc();
        return ApiResponse.ok();
    }

    private ApiResponse cache(WebRequest request) throws StorageException {
        permissionsService.checkAdmin(getUserId(request));
        return ApiResponse.ok(cacheManager.toString());
    }

    private ApiResponse reboot(WebRequest request) throws StorageException {
        permissionsService.checkAdmin(getUserId(request));
        System.exit(130);
        return ApiResponse.noContent();
    }

}
