/*
 * Copyright 2018 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2018 Andrey Kunitsyn (andrey@traccar.org)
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

import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.ExtendedObjectResource;
import org.traccar.handler.ComputedAttributesProvider;
import org.traccar.model.Attribute;
import org.traccar.model.Device;
import org.traccar.model.Position;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.util.List;

@Singleton
public class AttributeResource extends ExtendedObjectResource<Attribute> {

    @Inject
    private CacheManager cacheManager;

    @Inject
    private ComputedAttributesProvider computedAttributesProvider;

    public AttributeResource() {
        super(Attribute.class, "description", List.of("description"));
    }

    @Override
    public String path() {
        return "attributes/computed";
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.post("test").handler(this::test);
    }

    private ApiResponse test(WebRequest request) throws Exception {
        long userId = getUserId(request);
        long deviceId = request.getQueryLong("deviceId");
        Attribute entity = readEntity(request, Attribute.class);
        permissionsService.checkAdmin(userId);
        permissionsService.checkPermission(Device.class, userId, deviceId);

        Position position = storage.getObject(Position.class, new Request(
                new Columns.All(),
                new Condition.LatestPositions(deviceId)));

        var key = new Object();
        try {
            cacheManager.addDevice(position.getDeviceId(), key);
            Object result = computedAttributesProvider.compute(entity, position);
            if (result != null) {
                return switch (entity.getType()) {
                    case "number", "boolean" -> ApiResponse.ok(result);
                    default -> ApiResponse.ok(result.toString());
                };
            } else {
                return ApiResponse.noContent();
            }
        } finally {
            cacheManager.removeDevice(position.getDeviceId(), key);
        }
    }

    @Override
    protected ApiResponse add(WebRequest request) throws Exception {
        permissionsService.checkAdmin(getUserId(request));
        return super.add(request);
    }

    @Override
    protected ApiResponse update(WebRequest request) throws Exception {
        permissionsService.checkAdmin(getUserId(request));
        return super.update(request);
    }

    @Override
    protected ApiResponse remove(WebRequest request) throws Exception {
        permissionsService.checkAdmin(getUserId(request));
        return super.remove(request);
    }

}
