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
package org.traccar.api.resource;

import org.traccar.api.ApiContext;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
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

import jakarta.annotation.Nullable;
import jakarta.inject.Inject;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.Collection;
import java.util.List;
import java.util.TimeZone;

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

    public Server get(ApiContext context) throws StorageException {
        Server server = storage.getObject(Server.class, new Request(new Columns.All()));
        server.setEmailEnabled(mailManager.getEmailEnabled());
        server.setTextEnabled(smsManager != null);
        server.setGeocoderEnabled(geocoder != null);
        server.setOpenIdEnabled(openIdProvider != null);
        server.setOpenIdForce(openIdProvider != null && openIdProvider.getForce());
        User user = permissionsService.getUser(getUserId(context));
        if (user != null) {
            if (user.getAdministrator()) {
                server.setStorageSpace(Log.getStorageSpace());
            }
        } else {
            server.setNewServer(UserUtil.isEmpty(storage));
        }
        return server;
    }

    public ResourceResponse update(ApiContext context) throws Exception {
        Server server = context.entity(Server.class);
        permissionsService.checkAdmin(getUserId(context));
        storage.updateObject(server, new Request(
                new Columns.Exclude("id"),
                new Condition.Equals("id", server.getId())));
        cacheManager.invalidateObject(true, Server.class, server.getId(), ObjectOperation.UPDATE);
        actionLogger.edit(context.remoteAddress(), getUserId(context), server);
        return ResourceResponse.ok(server);
    }

    public String geocode(ApiContext context) {
        double latitude = context.queryDouble("latitude");
        double longitude = context.queryDouble("longitude");
        if (geocoder != null) {
            return geocoder.getAddress(latitude, longitude, null);
        } else {
            throw new RuntimeException("Reverse geocoding is not enabled");
        }
    }

    public Collection<String> timezones(ApiContext context) {
        return List.of(TimeZone.getAvailableIDs());
    }

    public ResourceResponse uploadFile(ApiContext context) throws IOException, StorageException {
        String path = context.pathParam("path");
        File inputFile = context.entityFile();
        try {
            permissionsService.checkAdmin(getUserId(context));
            String root = config.getString(Keys.WEB_OVERRIDE, config.getString(Keys.WEB_PATH));

            var rootPath = Paths.get(root).normalize();
            var outputPath = rootPath.resolve(path).normalize();
            if (!outputPath.startsWith(rootPath)) {
                return ResourceResponse.status(400);
            }

            var directoryPath = outputPath.getParent();
            if (directoryPath != null) {
                Files.createDirectories(directoryPath);
            }

            try (var input = new FileInputStream(inputFile);
                    var output = new FileOutputStream(outputPath.toFile())) {
                input.transferTo(output);
            }
            return ResourceResponse.ok();
        } finally {
            Files.deleteIfExists(inputFile.toPath());
        }
    }

    public ResourceResponse gc(ApiContext context) throws StorageException {
        permissionsService.checkAdmin(getUserId(context));
        System.gc();
        return ResourceResponse.ok();
    }

    public String cache(ApiContext context) throws StorageException {
        permissionsService.checkAdmin(getUserId(context));
        return cacheManager.toString();
    }

    public void reboot(ApiContext context) throws StorageException {
        permissionsService.checkAdmin(getUserId(context));
        System.exit(130);
    }

}
