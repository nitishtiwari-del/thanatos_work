/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2016 - 2018 Andrey Kunitsyn (andrey@traccar.org)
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

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseObjectResource;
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
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.util.Date;
import java.util.LinkedList;
import java.util.List;

@Singleton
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

    @Override
    public String path() {
        return "devices";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("").handler(this::get);
        routes.put("{id}/accumulators").handler(this::updateAccumulators);
        routes.post("{id}/image").consumes(ApiMediaTypes.IMAGE).handler(this::uploadImage);
    }

    private ApiResponse get(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        boolean all = request.getQueryBoolean("all");
        long filterUserId = request.getQueryLong("userId");
        List<String> uniqueIds = request.getQueryParameters("uniqueId");
        List<Long> deviceIds = request.getQueryLongs("id");
        long linkedFromDeviceId = request.getQueryLong("deviceId");
        boolean excludeAttributes = request.getQueryBoolean("excludeAttributes");
        int limit = request.getQueryInteger("limit");
        int offset = request.getQueryInteger("offset");
        String keyword = request.getQueryString("keyword");

        Columns columns = excludeAttributes ? new Columns.Exclude("attributes") : new Columns.All();

        if (!uniqueIds.isEmpty() || !deviceIds.isEmpty()) {

            List<Device> result = new LinkedList<>();
            for (String uniqueId : uniqueIds) {
                result.addAll(storage.getObjects(Device.class, new Request(
                        columns,
                        new Condition.And(
                                new Condition.Equals("uniqueId", uniqueId),
                                new Condition.Permission(User.class, userId, Device.class)))));
            }
            for (Long deviceId : deviceIds) {
                result.addAll(storage.getObjects(Device.class, new Request(
                        columns,
                        new Condition.And(
                                new Condition.Equals("id", deviceId),
                                new Condition.Permission(User.class, userId, Device.class)))));
            }
            return ApiResponse.ok(result.stream());

        } else {

            var conditions = new LinkedList<Condition>();

            if (all) {
                if (permissionsService.notAdmin(userId)) {
                    conditions.add(new Condition.Permission(User.class, userId, baseClass));
                }
            } else {
                if (filterUserId == 0) {
                    conditions.add(new Condition.Permission(User.class, userId, baseClass));
                } else {
                    permissionsService.checkUser(userId, filterUserId);
                    conditions.add(new Condition.Permission(User.class, filterUserId, baseClass).excludeGroups());
                }
            }

            if (linkedFromDeviceId > 0) {
                permissionsService.checkPermission(Device.class, userId, linkedFromDeviceId);
                conditions.add(new Condition.Permission(
                        Device.class, linkedFromDeviceId, LinkedDevice.class).excludeGroups());
            }

            if (keyword != null) {
                conditions.add(new Condition.Contains(
                        List.of("name", "uniqueId", "phone", "model", "contact"), keyword));
            }

            return ApiResponse.ok(storage.getObjectsStream(baseClass, new Request(
                    columns, Condition.merge(conditions), new Order("name", false, limit, offset))));

        }
    }

    private ApiResponse updateAccumulators(WebRequest request) throws Exception {
        long userId = getUserId(request);
        DeviceAccumulators entity = readEntity(request, DeviceAccumulators.class);
        permissionsService.checkPermission(Device.class, userId, entity.getDeviceId());
        permissionsService.checkEdit(userId, Device.class, false, false);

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

        actionLogger.resetAccumulators(request, userId, entity.getDeviceId());
        return ApiResponse.noContent();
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

    private ApiResponse uploadImage(WebRequest request) throws StorageException, IOException {
        long userId = getUserId(request);
        long deviceId = request.getPathLong("id");
        String type = request.getHeader(HeaderNames.CONTENT_TYPE);

        permissionsService.checkEdit(userId, Device.class, false, false);

        Device device = storage.getObject(Device.class, new Request(
                new Columns.All(),
                new Condition.And(
                        new Condition.Equals("id", deviceId),
                        new Condition.Permission(User.class, userId, Device.class))));
        if (device != null) {
            String name = "device";
            String extension = imageExtension(type);
            try (var input = request.getContent();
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
            return ApiResponse.ok(name + "." + extension);
        }
        return ApiResponse.status(Status.NOT_FOUND_404.code());
    }

}
