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
import org.traccar.api.ExtendedObjectResource;
import org.traccar.api.ResourceResponse;
import org.traccar.handler.ComputedAttributesProvider;
import org.traccar.model.Attribute;
import org.traccar.model.Device;
import org.traccar.model.Position;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;

import jakarta.inject.Inject;
import java.util.List;

public class AttributeResource extends ExtendedObjectResource<Attribute> {

    @Inject
    private CacheManager cacheManager;

    @Inject
    private ComputedAttributesProvider computedAttributesProvider;

    public AttributeResource() {
        super(Attribute.class, "description", List.of("description"));
    }

    public ResourceResponse test(ApiContext context) throws Exception {
        long deviceId = context.queryLong("deviceId");
        Attribute entity = context.entity(Attribute.class);
        permissionsService.checkAdmin(getUserId(context));
        permissionsService.checkPermission(Device.class, getUserId(context), deviceId);

        Position position = storage.getObject(Position.class, new Request(
                new Columns.All(),
                new Condition.LatestPositions(deviceId)));

        var key = new Object();
        try {
            cacheManager.addDevice(position.getDeviceId(), key);
            Object result = computedAttributesProvider.compute(entity, position);
            if (result != null) {
                return switch (entity.getType()) {
                    case "number", "boolean" -> ResourceResponse.ok(result);
                    default -> ResourceResponse.ok(result.toString());
                };
            } else {
                return ResourceResponse.noContent();
            }
        } finally {
            cacheManager.removeDevice(position.getDeviceId(), key);
        }
    }

    @Override
    public ResourceResponse add(ApiContext context) throws Exception {
        permissionsService.checkAdmin(getUserId(context));
        return super.add(context);
    }

    @Override
    public ResourceResponse update(ApiContext context) throws Exception {
        permissionsService.checkAdmin(getUserId(context));
        return super.update(context);
    }

    @Override
    public ResourceResponse remove(ApiContext context) throws Exception {
        permissionsService.checkAdmin(getUserId(context));
        return super.remove(context);
    }

}
