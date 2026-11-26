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

import com.fasterxml.jackson.core.type.TypeReference;
import org.traccar.api.ApiContext;
import org.traccar.api.ApiException;
import org.traccar.api.BaseResource;
import org.traccar.api.ResourceResponse;
import org.traccar.helper.LogAction;
import org.traccar.model.BaseModel;
import org.traccar.model.Permission;
import org.traccar.model.UserRestrictions;
import org.traccar.session.cache.CacheManager;
import org.traccar.storage.StorageException;

import jakarta.inject.Inject;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Set;

public class PermissionsResource extends BaseResource {

    @Inject
    private CacheManager cacheManager;

    @Inject
    private LogAction actionLogger;

    private void checkPermission(Permission permission, ApiContext context) throws StorageException {
        if (permissionsService.notAdmin(getUserId(context))) {
            permissionsService.checkPermission(
                    permission.getOwnerClass(), getUserId(context), permission.getOwnerId());
        }
        permissionsService.checkPermission(
                permission.getPropertyClass(), getUserId(context), permission.getPropertyId());
    }

    private void checkPermissionTypes(List<LinkedHashMap<String, Long>> entities) {
        Set<String> keys = null;
        for (LinkedHashMap<String, Long> entity: entities) {
            if (keys != null & !entity.keySet().equals(keys)) {
                throw new ApiException(400);
            }
            keys = entity.keySet();
        }
    }

    public List<Permission> get(ApiContext context) throws StorageException {
        permissionsService.checkAdmin(getUserId(context));
        String[] parameters = context.queryText().split("&");
        String[] owner = parameters[0].split("=");
        String[] property = parameters[1].split("=");
        Class<? extends BaseModel> ownerClass = Permission.getKeyClass(owner[0]);
        long ownerId = Long.parseLong(owner[1]);
        Class<? extends BaseModel> propertyClass = Permission.getKeyClass(property[0]);
        long propertyId = Long.parseLong(property[1]);
        return storage.getPermissions(ownerClass, ownerId, propertyClass, propertyId);
    }

    public ResourceResponse addBulk(ApiContext context) throws Exception {
        List<LinkedHashMap<String, Long>> entities = context.entity(
                new TypeReference<List<LinkedHashMap<String, Long>>>() {});
        return addPermission(context, entities);
    }

    private ResourceResponse addPermission(ApiContext context, List<LinkedHashMap<String, Long>> entities)
            throws Exception {
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getReadonly);
        checkPermissionTypes(entities);
        for (LinkedHashMap<String, Long> entity: entities) {
            Permission permission = new Permission(entity);
            checkPermission(permission, context);
            storage.addPermission(permission);
            cacheManager.invalidatePermission(
                    true,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId(),
                    true);
            actionLogger.link(context.remoteAddress(), getUserId(context),
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId());
        }
        return ResourceResponse.noContent();
    }

    public ResourceResponse add(ApiContext context) throws Exception {
        LinkedHashMap<String, Long> entity = context.entity(
                new TypeReference<LinkedHashMap<String, Long>>() {});
        return addPermission(context, Collections.singletonList(entity));
    }

    public ResourceResponse removeBulk(ApiContext context) throws Exception {
        List<LinkedHashMap<String, Long>> entities = context.entity(
                new TypeReference<List<LinkedHashMap<String, Long>>>() {});
        return removePermission(context, entities);
    }

    private ResourceResponse removePermission(ApiContext context, List<LinkedHashMap<String, Long>> entities)
            throws Exception {
        permissionsService.checkRestriction(getUserId(context), UserRestrictions::getReadonly);
        checkPermissionTypes(entities);
        for (LinkedHashMap<String, Long> entity: entities) {
            Permission permission = new Permission(entity);
            checkPermission(permission, context);
            storage.removePermission(permission);
            cacheManager.invalidatePermission(
                    true,
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId(),
                    false);
            actionLogger.unlink(context.remoteAddress(), getUserId(context),
                    permission.getOwnerClass(), permission.getOwnerId(),
                    permission.getPropertyClass(), permission.getPropertyId());
        }
        return ResourceResponse.noContent();
    }

    public ResourceResponse remove(ApiContext context) throws Exception {
        LinkedHashMap<String, Long> entity = context.entity(
                new TypeReference<LinkedHashMap<String, Long>>() {});
        return removePermission(context, Collections.singletonList(entity));
    }

}
