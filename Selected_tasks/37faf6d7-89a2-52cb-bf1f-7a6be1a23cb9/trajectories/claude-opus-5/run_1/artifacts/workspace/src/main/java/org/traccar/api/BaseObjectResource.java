/*
 * Copyright 2017 - 2026 Anton Tananaev (anton@traccar.org)
 * Copyright 2017 - 2018 Andrey Kunitsyn (andrey@traccar.org)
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

import io.helidon.http.Status;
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
import org.traccar.web.WebRequest;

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

    @Override
    public void routes(ApiRoutes routes) {
        routes.get("{id}").handler(this::getSingle);
        createRoute(routes).handler(this::add);
        routes.put("{id}").handler(this::update);
        routes.delete("{id}").handler(this::remove);
    }

    /**
     * Route that creates an object, so that a resource can open it up.
     */
    protected ApiRoutes.Builder createRoute(ApiRoutes routes) {
        return routes.post("");
    }

    protected ApiResponse getSingle(WebRequest request) throws StorageException {
        long id = request.getPathLong("id");
        permissionsService.checkPermission(baseClass, getUserId(request), id);
        T entity = storage.getObject(baseClass, new Request(
                new Columns.All(), new Condition.Equals("id", id)));
        if (entity != null) {
            return ApiResponse.ok(entity);
        } else {
            return ApiResponse.status(Status.NOT_FOUND_404.code());
        }
    }

    protected ApiResponse add(WebRequest request) throws Exception {
        return add(request, readEntity(request, baseClass));
    }

    protected ApiResponse add(WebRequest request, T entity) throws Exception {
        long userId = getUserId(request);
        permissionsService.checkEdit(userId, entity, true, false);

        if (entity instanceof Group group) {
            checkGroupHierarchy(group, true);
        }

        entity.setId(storage.addObject(entity, new Request(new Columns.Exclude("id"))));
        actionLogger.create(request, userId, entity);

        if (userId != ServiceAccountUser.ID) {
            storage.addPermission(new Permission(User.class, userId, baseClass, entity.getId()));
            cacheManager.invalidatePermission(true, User.class, userId, baseClass, entity.getId(), true);
            connectionManager.invalidatePermission(true, User.class, userId, baseClass, entity.getId(), true);
            actionLogger.link(request, userId, User.class, userId, baseClass, entity.getId());
        }

        return ApiResponse.ok(entity);
    }

    protected ApiResponse update(WebRequest request) throws Exception {
        return update(request, readEntity(request, baseClass));
    }

    protected ApiResponse update(WebRequest request, T entity) throws Exception {
        long userId = getUserId(request);
        permissionsService.checkPermission(baseClass, userId, entity.getId());

        boolean skipReadonly = false;
        if (entity instanceof User after) {
            User before = storage.getObject(User.class, new Request(
                    new Columns.All(), new Condition.Equals("id", entity.getId())));
            permissionsService.checkUserUpdate(userId, before, after);
            skipReadonly = permissionsService.getUser(userId)
                    .compare(after, "notificationTokens", "termsAccepted");
        }

        permissionsService.checkEdit(userId, entity, false, skipReadonly);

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
        actionLogger.edit(request, userId, entity);

        return ApiResponse.ok(entity);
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

    protected ApiResponse remove(WebRequest request) throws Exception {
        return remove(request, request.getPathLong("id"));
    }

    protected ApiResponse remove(WebRequest request, long id) throws Exception {
        long userId = getUserId(request);
        permissionsService.checkPermission(baseClass, userId, id);
        permissionsService.checkEdit(userId, baseClass, false, false);

        storage.removeObject(baseClass, new Request(new Condition.Equals("id", id)));
        cacheManager.invalidateObject(true, baseClass, id, ObjectOperation.DELETE);

        actionLogger.remove(request, userId, baseClass, id);

        return ApiResponse.noContent();
    }

}
