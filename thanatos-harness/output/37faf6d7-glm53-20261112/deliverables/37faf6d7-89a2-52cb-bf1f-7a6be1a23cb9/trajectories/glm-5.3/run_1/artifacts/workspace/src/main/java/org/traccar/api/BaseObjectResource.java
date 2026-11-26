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

import org.traccar.api.security.ServiceAccountUser;
import org.traccar.helper.LogAction;
import org.traccar.model.BaseModel;
import org.traccar.model.Group;
import org.traccar.model.ObjectOperation;
import org.traccar.model.Permission;
import org.traccar.model.User;
import org.traccar.session.ConnectionManager;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.Storage;
import org.traccar.storage.StorageException;
import org.traccar.storage.query.Columns;
import org.traccar.storage.query.Condition;
import org.traccar.storage.query.Request;

import jakarta.inject.Inject;
import java.util.Map;
import java.util.stream.Collectors;

public abstract class BaseObjectResource<T extends BaseModel> extends BaseResource {

    @Inject
    private CacheManager cacheManager;

    @Inject
    private ConnectionManager connectionManager;

    @Inject
    private LogAction actionLogger;

    protected final Class<T> baseClass;

    public BaseObjectResource(Class<T> baseClass) {
        this.baseClass = baseClass;
    }

    public ResourceResponse getSingle(ApiContext context) throws StorageException {
        long id = context.pathLong("id");
        permissionsService.checkPermission(baseClass, getUserId(context), id);
        T entity = storage.getObject(baseClass, new Request(
                new Columns.All(), new Condition.Equals("id", id)));
        if (entity != null) {
            return ResourceResponse.ok(entity);
        } else {
            return ResourceResponse.status(404);
        }
    }

    public ResourceResponse add(ApiContext context) throws Exception {
        T entity = context.entity(baseClass);
        permissionsService.checkEdit(getUserId(context), entity, true, false);

        if (entity instanceof Group group) {
            checkGroupHierarchy(group, true);
        }

        entity.setId(storage.addObject(entity, new Request(new Columns.Exclude("id"))));
        actionLogger.create(context.remoteAddress(), getUserId(context), entity);

        if (getUserId(context) != ServiceAccountUser.ID) {
            storage.addPermission(new Permission(User.class, getUserId(context), baseClass, entity.getId()));
            cacheManager.invalidatePermission(
                    true, User.class, getUserId(context), baseClass, entity.getId(), true);
            connectionManager.invalidatePermission(
                    true, User.class, getUserId(context), baseClass, entity.getId(), true);
            actionLogger.link(context.remoteAddress(), getUserId(context),
                    User.class, getUserId(context), baseClass, entity.getId());
        }

        return ResourceResponse.ok(entity);
    }

    public ResourceResponse update(ApiContext context) throws Exception {
        T entity = context.entity(baseClass);
        permissionsService.checkPermission(baseClass, getUserId(context), entity.getId());

        boolean skipReadonly = false;
        if (entity instanceof User after) {
            User before = storage.getObject(User.class, new Request(
                    new Columns.All(), new Condition.Equals("id", entity.getId())));
            permissionsService.checkUserUpdate(getUserId(context), before, after);
            skipReadonly = permissionsService.getUser(getUserId(context))
                    .compare(after, "notificationTokens", "termsAccepted");
        }

        permissionsService.checkEdit(getUserId(context), entity, false, skipReadonly);

        if (entity instanceof Group group) {
            checkGroupHierarchy(group, false);
        }

        storage.updateObject(entity, new Request(
                new Columns.Exclude("id"),
                new Condition.Equals("id", entity.getId())));
        if (entity instanceof User user) {
            if (user.getHashedPassword() != null) {
                storage.updateObject(entity, new Request(
                        new Columns.Include("hashedPassword", "salt"),
                        new Condition.Equals("id", entity.getId())));
            }
        }
        cacheManager.invalidateObject(true, entity.getClass(), entity.getId(), ObjectOperation.UPDATE);
        actionLogger.edit(context.remoteAddress(), getUserId(context), entity);

        return ResourceResponse.ok(entity);
    }

    public ResourceResponse remove(ApiContext context) throws Exception {
        long id = context.pathLong("id");
        permissionsService.checkPermission(baseClass, getUserId(context), id);

        storage.removeObject(baseClass, new Request(new Condition.Equals("id", id)));
        cacheManager.invalidateObject(true, baseClass, id, ObjectOperation.DELETE);
        connectionManager.invalidateObject(true, baseClass, id, ObjectOperation.DELETE);
        actionLogger.remove(context.remoteAddress(), getUserId(context), baseClass, id);

        return ResourceResponse.noContent();
    }

    void checkGroupHierarchy(Group group, boolean addition) throws StorageException {
        if (group.getGroupId() > 0) {
            Map<Long, Long> parents;
            try (var groups = storage.getObjectsStream(
                    Group.class, new Request(new Columns.Include("id", "groupId")))) {
                parents = groups.collect(Collectors.toMap(Group::getId, Group::getGroupId));
            }
            parents.put(addition ? 0L : group.getId(), group.getGroupId());
            for (long parentId : parents.values()) {
                int depth = 1;
                while (parentId > 0) {
                    if (++depth > Storage.MAX_GROUP_DEPTH) {
                        throw new IllegalArgumentException("Maximum group depth exceeded");
                    }
                    parentId = parents.getOrDefault(parentId, 0L);
                }
            }
        }
    }

}
