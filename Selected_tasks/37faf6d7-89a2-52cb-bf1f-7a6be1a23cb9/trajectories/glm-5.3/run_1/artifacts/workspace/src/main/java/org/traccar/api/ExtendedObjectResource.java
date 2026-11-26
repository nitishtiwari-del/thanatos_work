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

import java.util.LinkedList;
import java.util.List;
import java.util.stream.Stream;

public class ExtendedObjectResource<T extends BaseModel> extends BaseObjectResource<T> {

    private final String sortField;
    private final List<String> searchColumns;

    public ExtendedObjectResource(Class<T> baseClass, String sortField, List<String> searchColumns) {
        super(baseClass);
        this.sortField = sortField;
        this.searchColumns = searchColumns;
    }

    public Stream<T> get(ApiContext context) throws StorageException {
        boolean all = context.queryBoolean("all");
        long userId = context.queryLong("userId");
        long groupId = context.queryLong("groupId");
        long deviceId = context.queryLong("deviceId");
        boolean excludeAttributes = context.queryBoolean("excludeAttributes");
        int limit = context.queryInt("limit");
        int offset = context.queryInt("offset");
        String keyword = context.queryParam("keyword");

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

        if (groupId > 0) {
            permissionsService.checkPermission(Group.class, getUserId(context), groupId);
            conditions.add(new Condition.Permission(Group.class, groupId, baseClass).excludeGroups());
        }
        if (deviceId > 0) {
            permissionsService.checkPermission(Device.class, getUserId(context), deviceId);
            conditions.add(new Condition.Permission(Device.class, deviceId, baseClass).excludeGroups());
        }

        if (keyword != null && !keyword.isEmpty()) {
            conditions.add(new Condition.Contains(searchColumns, keyword));
        }

        Columns columns = excludeAttributes ? new Columns.Exclude("attributes") : new Columns.All();
        Order order = new Order(sortField != null ? sortField : "id", false, limit, offset);
        return storage.getObjectsStream(baseClass, new Request(columns, Condition.merge(conditions), order));
    }

}
