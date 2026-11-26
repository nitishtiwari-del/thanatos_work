/*
 * Copyright 2017 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2017 Andrey Kunitsyn (andrey@traccar.org)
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
import org.traccar.api.ApiException;
import org.traccar.api.ApiResponse;
import org.traccar.api.ApiRoutes;
import org.traccar.api.BaseResource;
import org.traccar.model.Device;
import org.traccar.model.Event;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import jakarta.inject.Singleton;

@Singleton
public class EventResource extends BaseResource {

    @Override
    public String path() {
        return "events";
    }

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("{id}").handler(this::get);
    }

    private ApiResponse get(WebRequest request) throws StorageException {
        Event event = storage.getObject(Event.class, new Request(
                new Columns.All(), new Condition.Equals("id", request.getPathLong("id"))));
        if (event == null) {
            throw new ApiException(Status.NOT_FOUND_404.code());
        }
        permissionsService.checkPermission(Device.class, getUserId(request), event.getDeviceId());
        return ApiResponse.ok(event);
    }

}
