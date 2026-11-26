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
import org.traccar.api.BaseObjectResource;
import org.traccar.api.ResourceResponse;
import org.traccar.database.MediaManager;
import org.traccar.helper.LogAction;
import org.traccar.model.Device;
import org.traccar.model.DeviceAccumulators;
import org.traccar.model.LinkedDevice;
import org.traccar.model.Position;
import org.traccar.model.User;
import org.traccar.session.ConnectionManager;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Order;
import org.traccar.storage.query.Request;

import jakarta.inject.Inject;
import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.nio.file.Files;
import java.util.Date;
import java.util.LinkedList;
import java.util.List;
import java.util.stream.Stream;

public class DeviceResource extends BaseObjectResource<Device> {

    private static final int DEFAULT_BUFFER_SIZE = 8192;
    private static final int IMAGE_SIZE_LIMIT = 500000;

    @Inject
    private CacheManager cacheManager;

    @Inject
    private ConnectionManager connectionManager;

    @Inject
    private MediaManager mediaManager;

    @Inject
    private LogAction actionLogger;

    public DeviceResource() {
        super(Device.class);
    }

    public Stream<Device> get(ApiContext context) throws StorageException {
        boolean all = context.queryBoolean("all");
        long userId = context.queryLong("userId");
        List<String> uniqueIds = context.queryParams("uniqueId");
        List<Long> deviceIds = context.queryLongs("id");
        long linkedFromDeviceId = context.queryLong("deviceId");
        boolean excludeAttributes = context.queryBoolean("excludeAttributes");
        int limit = context.queryInt("limit");
        int offset = context.queryInt("offset");
        String keyword = context.queryParam("keyword");

        Columns columns = excludeAttributes ? new Columns.Exclude("attributes") : new Columns.All();

        if (!uniqueIds.isEmpty() || !deviceIds.isEmpty()) {

            List<Device> result = new LinkedList<>();
            for (String uniqueId : uniqueIds) {
                result.addAll(storage.getObjects(Device.class, new Request(
                        columns,
                        new Condition.And(
                                new Condition.Equals("uniqueId", uniqueId),
                                new Condition.Permission(User.class, getUserId(context), Device.class)))));
            }
            for (Long deviceId : deviceIds) {
                result.addAll(storage.getObjects(Device.class, new Request(
                        columns,
                        new Condition.And(
                                new Condition.Equals("id", deviceId),
                                new Condition.Permission(User.class, getUserId(context), Device.class)))));
            }
            return result.stream();

        } else {

            var conditions = new LinkedList<Condition>();

            if (all) {
                if (permissionsService.notAdmin(getUserId(context))) {
                    conditions.add(new Condition.Permission(User.class, getUserId(context), baseClass));
                }
            } else {
                if (userId == 0) {
                    conditions.add(new Condition.Permission(User.class, getUserId(context), baseClass));
                } else {
                    permissionsService.checkUser(getUserId(context), userId);
                    conditions.add(new Condition.Permission(User.class, userId, baseClass).excludeGroups());
                }
            }

            if (linkedFromDeviceId > 0) {
                permissionsService.checkPermission(Device.class, getUserId(context), linkedFromDeviceId);
                conditions.add(new Condition.Permission(
                        Device.class, linkedFromDeviceId, LinkedDevice.class).excludeGroups());
            }

            if (keyword != null && !keyword.isEmpty()) {
                conditions.add(new Condition.Contains(
                        List.of("name", "uniqueId", "phone", "model", "contact"), keyword));
            }

            return storage.getObjectsStream(baseClass, new Request(
                    columns, Condition.merge(conditions), new Order("name", false, limit, offset)));

        }
    }

    public ResourceResponse updateAccumulators(ApiContext context) throws Exception {
        DeviceAccumulators entity = context.entity(DeviceAccumulators.class);
        permissionsService.checkPermission(Device.class, getUserId(context), entity.getDeviceId());
        permissionsService.checkEdit(getUserId(context), Device.class, false, false);

        Position position = storage.getObject(Position.class, new Request(
                new Columns.All(), new Condition.LatestPositions(entity.getDeviceId())));
        if (position != null) {
            if (entity.getTotalDistance() != null) {
                position.getAttributes().put(Position.KEY_TOTAL_DISTANCE, entity.getTotalDistance());
            }
            if (entity.getHours() != null) {
                position.getAttributes().put(Position.KEY_HOURS, entity.getHours());
            }
            position.setServerTime(new Date());
            position.setId(storage.addObject(position, new Request(new Columns.Exclude("id"))));

            Device device = new Device();
            device.setId(position.getDeviceId());
            device.setPositionId(position.getId());
            storage.updateObject(device, new Request(
                    new Columns.Include("positionId"),
                    new Condition.Equals("id", device.getId())));

            var key = new Object();
            try {
                cacheManager.addDevice(position.getDeviceId(), key);
                cacheManager.updatePosition(position);
                connectionManager.updatePosition(true, position);
            } finally {
                cacheManager.removeDevice(position.getDeviceId(), key);
            }
        } else {
            throw new IllegalArgumentException();
        }

        actionLogger.resetAccumulators(context.remoteAddress(), getUserId(context), entity.getDeviceId());
        return ResourceResponse.noContent();
    }

    private String imageExtension(String type) {
        return switch (type) {
            case "image/jpeg" -> "jpg";
            case "image/png" -> "png";
            case "image/gif" -> "gif";
            case "image/webp" -> "webp";
            default -> throw new IllegalArgumentException("Unsupported image type");
        };
    }

    public ResourceResponse uploadImage(ApiContext context) throws StorageException, IOException {
        long deviceId = context.pathLong("id");
        File file = context.entityFile();
        String type = context.header("Content-Type");
        try {
            permissionsService.checkEdit(getUserId(context), Device.class, false, false);

            Device device = storage.getObject(Device.class, new Request(
                    new Columns.All(),
                    new Condition.And(
                            new Condition.Equals("id", deviceId),
                            new Condition.Permission(User.class, getUserId(context), Device.class))));
            if (device != null) {
                String name = "device";
                String extension = imageExtension(type);
                try (var input = new FileInputStream(file);
                        var output = mediaManager.createFileStream(device.getUniqueId(), name, extension)) {

                    long transferred = 0;
                    byte[] buffer = new byte[DEFAULT_BUFFER_SIZE];
                    int read;
                    while ((read = input.read(buffer, 0, buffer.length)) >= 0) {
                        output.write(buffer, 0, read);
                        transferred += read;
                        if (transferred > IMAGE_SIZE_LIMIT) {
                            throw new IllegalArgumentException("Image size limit exceeded");
                        }
                    }
                }
                return ResourceResponse.ok(name + "." + extension);
            }
            return ResourceResponse.status(404);
        } finally {
            Files.deleteIfExists(file.toPath());
        }
    }

}
