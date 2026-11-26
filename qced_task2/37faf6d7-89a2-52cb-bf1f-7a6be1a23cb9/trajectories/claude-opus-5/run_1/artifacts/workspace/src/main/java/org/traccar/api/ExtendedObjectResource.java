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
package org.traccar.api;

import org.traccar.model.BaseModel;
import org.traccar.model.Device;
import org.traccar.model.Group;
import org.traccar.model.User;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Order;
import org.traccar.storage.query.Request;
import org.traccar.web.WebRequest;

import java.util.LinkedList;
import java.util.List;
import java.util.stream.Stream;

public abstract class ExtendedObjectResource<T extends BaseModel> extends BaseObjectResource<T> {

    private final String sortField;
    private final List<String> searchColumns;

    public ExtendedObjectResource(Class<T> baseClass, String sortField, List<String> searchColumns) {
        super(baseClass);
        this.sortField = sortField;
        this.searchColumns = searchColumns;
    }

    @Override
    public void routes(ApiRoutes routes) {
        super.routes(routes);
        routes.get("").handler(this::get);
    }

    protected ApiResponse get(WebRequest request) throws StorageException {
        long userId = getUserId(request);
        boolean all = request.getQueryBoolean("all");
        long filterUserId = request.getQueryLong("userId");
        long groupId = request.getQueryLong("groupId");
        long deviceId = request.getQueryLong("deviceId");
        boolean excludeAttributes = request.getQueryBoolean("excludeAttributes");
        int limit = request.getQueryInteger("limit");
        int offset = request.getQueryInteger("offset");
        String keyword = request.getQueryString("keyword");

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

        if (groupId > 0) {
            permissionsService.checkPermission(Group.class, userId, groupId);
            conditions.add(new Condition.Permission(Group.class, groupId, baseClass).excludeGroups());
        }
        if (deviceId > 0) {
            permissionsService.checkPermission(Device.class, userId, deviceId);
            conditions.add(new Condition.Permission(Device.class, deviceId, baseClass).excludeGroups());
        }

        if (keyword != null) {
            conditions.add(new Condition.Contains(searchColumns, keyword));
        }

        Columns columns = excludeAttributes ? new Columns.Exclude("attributes") : new Columns.All();
        Order order = new Order(sortField != null ? sortField : "id", false, limit, offset);
        Stream<T> result = storage.getObjectsStream(
                baseClass, new Request(columns, Condition.merge(conditions), order));
        return ApiResponse.ok(result);
    }

}
